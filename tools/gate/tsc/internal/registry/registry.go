// Package registry reads the protocol's public scoring-module registry and
// classifies why registrations were rejected.
//
// The registry at devnode.telegraphprotocol.com/api/wasm carries, for every
// registration ever submitted, the eval breakdown the node computed and the
// verbatim rejection_reason it emitted. That makes it the ground truth for
// what the promotion gate actually enforces - stricter, in several places,
// than the published documentation - and a dataset in its own right: it says
// which intents are contestable and which are locked.
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DefaultURL is the public registry endpoint. It needs no authentication.
const DefaultURL = "https://devnode.telegraphprotocol.com/api/wasm"

// FetchTimeout bounds a registry download.
const FetchTimeout = 60 * time.Second

// Eval is the promotion breakdown the node records on a registration.
type Eval struct {
	CandidateMargin         float64 `json:"candidate_margin"`
	ChampionMargin          float64 `json:"champion_margin"`
	CandidateWins           int     `json:"candidate_wins"`
	ChampionWins            int     `json:"champion_wins"`
	ComparableCases         int     `json:"comparable_cases"`
	WorstSelfMatch          float64 `json:"worst_self_match"`
	ScoreStdDev             float64 `json:"score_stddev"`
	HistoricalRowsEvaluated int     `json:"historical_rows_evaluated"`
}

// Entry is one registration.
type Entry struct {
	Rank             *int     `json:"rank"`
	RegistrationID   int      `json:"registration_id"`
	AuthorAddress    string   `json:"author_address"`
	IntentID         string   `json:"intent_id"`
	WasmURL          string   `json:"wasm_url"`
	WasmHash         string   `json:"wasm_hash"`
	ActivationStatus string   `json:"activation_status"`
	IsChampion       bool     `json:"is_champion"`
	EvalScore        *float64 `json:"eval_score"`
	Eval             *Eval    `json:"eval"`
	RejectionReason  string   `json:"rejection_reason"`
	RegisteredAt     string   `json:"registered_at"`
	UpdatedAt        string   `json:"updated_at"`
}

// intentBlock is the registry's per-intent grouping.
type intentBlock struct {
	Champion *Entry  `json:"champion"`
	Entries  []Entry `json:"entries"`
}

// Registry is a parsed snapshot of the whole registry.
type Registry struct {
	// Source is the URL or file the snapshot came from.
	Source string `json:"source"`
	// Count is the registration count the endpoint reports.
	Count int `json:"count"`

	intents map[string]intentBlock
}

// UnmarshalJSON decodes the endpoint's shape.
func (r *Registry) UnmarshalJSON(b []byte) error {
	var doc struct {
		Count   int                    `json:"count"`
		Intents map[string]intentBlock `json:"intents"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return err
	}
	r.Count = doc.Count
	r.intents = doc.Intents
	return nil
}

// Fetch downloads a registry snapshot. When cachePath is non-empty the raw
// body is written there for later offline use.
func Fetch(ctx context.Context, url, cachePath string) (*Registry, error) {
	if url == "" {
		url = DefaultURL
	}
	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch registry: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch registry: %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read registry: %w", err)
	}

	reg, err := parse(body, url)
	if err != nil {
		return nil, err
	}
	if cachePath != "" {
		if dir := filepath.Dir(cachePath); dir != "" && dir != "." {
			_ = os.MkdirAll(dir, 0o755)
		}
		// A failed cache write must not fail the command: the data is in hand.
		_ = os.WriteFile(cachePath, body, 0o644)
	}
	return reg, nil
}

// LoadFile reads a cached snapshot.
func LoadFile(path string) (*Registry, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parse(body, path)
}

func parse(body []byte, source string) (*Registry, error) {
	var reg Registry
	if err := json.Unmarshal(body, &reg); err != nil {
		return nil, fmt.Errorf("parse registry %s: %w", source, err)
	}
	reg.Source = source
	if len(reg.intents) == 0 {
		return nil, fmt.Errorf("registry %s has no intents", source)
	}
	return &reg, nil
}

// Entries returns every registration, sorted by id.
func (r *Registry) Entries() []Entry {
	var out []Entry
	for _, block := range r.intents {
		out = append(out, block.Entries...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].RegistrationID < out[j].RegistrationID })
	return out
}

// Intents lists the intents present, sorted.
func (r *Registry) Intents() []string {
	out := make([]string, 0, len(r.intents))
	for name := range r.intents {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// EntriesFor returns one intent's registrations.
func (r *Registry) EntriesFor(intent string) []Entry {
	return r.intents[strings.ToUpper(intent)].Entries
}

// Champion returns an intent's current champion.
func (r *Registry) Champion(intent string) (Entry, bool) {
	block, ok := r.intents[strings.ToUpper(intent)]
	if !ok || block.Champion == nil {
		return Entry{}, false
	}
	return *block.Champion, true
}
