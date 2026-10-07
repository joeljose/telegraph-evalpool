// Package corpus reads the metadata that accompanies a downloaded set of
// scoring modules published by other authors: which registration a binary
// belongs to, which intent it serves, who authored it, whether it currently
// holds the intent, and the eval breakdown the chain recorded when it was
// registered.
//
// The manifest is optional everywhere it is used. A sweep over a bare
// directory of .wasm files still works; it simply has no intent labels and no
// incumbent baselines.
package corpus

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Eval is the promotion breakdown the protocol records on a registration.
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

// Entry is one registration in the manifest.
type Entry struct {
	RegistrationID   int    `json:"registration_id"`
	Intent           string `json:"intent"`
	Author           string `json:"author"`
	IsChampion       bool   `json:"is_champion"`
	ActivationStatus string `json:"activation_status"`
	Size             int    `json:"size"`
	Path             string `json:"path"`
	Status           string `json:"status"`
	Eval             *Eval  `json:"eval"`
}

// FileName is the entry's binary, reduced to a bare file name.
func (e Entry) FileName() string {
	p := strings.ReplaceAll(e.Path, `\`, "/")
	base := filepath.Base(p)
	if base == "" || base == "." || base == "/" {
		return strconv.Itoa(e.RegistrationID) + ".wasm"
	}
	return base
}

// Manifest is a parsed corpus manifest indexed for lookup.
type Manifest struct {
	// Path is the file the manifest was read from.
	Path string
	// Entries is every row, in file order.
	Entries []Entry

	byFile   map[string]Entry
	champion map[string]Entry
}

// Load reads and indexes a manifest.
func Load(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var doc struct {
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse manifest %s: %w", path, err)
	}
	m := &Manifest{
		Path:     path,
		Entries:  doc.Entries,
		byFile:   make(map[string]Entry, len(doc.Entries)),
		champion: make(map[string]Entry),
	}
	for _, e := range doc.Entries {
		key := strings.ToLower(e.FileName())
		// Several registrations can share a binary (identical re-uploads by
		// different authors); champion metadata wins, otherwise first seen.
		if prev, ok := m.byFile[key]; !ok || (e.IsChampion && !prev.IsChampion) {
			m.byFile[key] = e
		}
		if e.IsChampion {
			if prev, ok := m.champion[e.Intent]; !ok || e.RegistrationID > prev.RegistrationID {
				m.champion[e.Intent] = e
			}
		}
	}
	return m, nil
}

// Discover locates a manifest next to, or one level above, dir. It returns an
// empty path when there is none.
func Discover(dir string) string {
	for _, candidate := range []string{
		filepath.Join(dir, "manifest.json"),
		filepath.Join(filepath.Dir(dir), "manifest.json"),
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

// ByFile looks up the entry for a binary's file name.
func (m *Manifest) ByFile(name string) (Entry, bool) {
	if m == nil {
		return Entry{}, false
	}
	e, ok := m.byFile[strings.ToLower(filepath.Base(name))]
	return e, ok
}

// Champion returns the current champion registration for an intent.
func (m *Manifest) Champion(intent string) (Entry, bool) {
	if m == nil {
		return Entry{}, false
	}
	e, ok := m.champion[strings.ToUpper(intent)]
	return e, ok
}

// Intents lists every intent the manifest mentions, sorted.
func (m *Manifest) Intents() []string {
	if m == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, e := range m.Entries {
		if e.Intent == "" || seen[e.Intent] {
			continue
		}
		seen[e.Intent] = true
		out = append(out, e.Intent)
	}
	return out
}
