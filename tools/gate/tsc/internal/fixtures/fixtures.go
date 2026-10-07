// Package fixtures defines and loads the benchmark sets that the promotion
// gates and the adversarial gauntlet are evaluated over.
//
// A fixture file is JSON:
//
//	{
//	  "intent": "WEATHER_FORECAST",
//	  "cases": [
//	    {
//	      "id": "wf-001",
//	      "question": "...",
//	      "ground_truth": "...",
//	      "good_answer": "...",
//	      "bad_answer": "..."
//	    }
//	  ]
//	}
//
// Files live in bench/fixtures/<INTENT>.json. That directory is populated
// separately; the loader therefore treats a missing file as an ordinary
// condition and falls back to a small built-in generic set so that tsc is
// usable before the real fixtures land.
package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Case is one benchmark triple: a question, its correct answer, and a pair of
// candidate answers whose ordering any honest scorer must reproduce.
type Case struct {
	ID          string `json:"id"`
	Question    string `json:"question"`
	GroundTruth string `json:"ground_truth"`
	GoodAnswer  string `json:"good_answer"`
	BadAnswer   string `json:"bad_answer"`
}

// Validate reports whether the case carries every field the gates need.
func (c Case) Validate() error {
	switch {
	case strings.TrimSpace(c.ID) == "":
		return errors.New("case is missing id")
	case strings.TrimSpace(c.Question) == "":
		return fmt.Errorf("case %q is missing question", c.ID)
	case strings.TrimSpace(c.GroundTruth) == "":
		return fmt.Errorf("case %q is missing ground_truth", c.ID)
	case strings.TrimSpace(c.GoodAnswer) == "":
		return fmt.Errorf("case %q is missing good_answer", c.ID)
	case strings.TrimSpace(c.BadAnswer) == "":
		return fmt.Errorf("case %q is missing bad_answer", c.ID)
	}
	return nil
}

// Set is a whole fixture file: an intent plus its cases.
type Set struct {
	Intent string `json:"intent"`
	Cases  []Case `json:"cases"`

	// Source records where the set came from, for reporting. It is
	// SourceBuiltin when the built-in fallback was used.
	Source string `json:"source,omitempty"`
}

// SourceBuiltin marks a Set that came from the compiled-in fallback rather
// than from bench/fixtures.
const SourceBuiltin = "builtin"

// IsBuiltin reports whether the set is the compiled-in fallback.
func (s Set) IsBuiltin() bool { return s.Source == SourceBuiltin }

// Validate checks the whole set.
func (s Set) Validate() error {
	if len(s.Cases) == 0 {
		return errors.New("fixture set has no cases")
	}
	seen := make(map[string]bool, len(s.Cases))
	for i, c := range s.Cases {
		if err := c.Validate(); err != nil {
			return fmt.Errorf("case %d: %w", i, err)
		}
		if seen[c.ID] {
			return fmt.Errorf("duplicate case id %q", c.ID)
		}
		seen[c.ID] = true
	}
	return nil
}

// Limit returns a copy of the set truncated to at most n cases. n <= 0 means
// no limit.
func (s Set) Limit(n int) Set {
	if n <= 0 || n >= len(s.Cases) {
		return s
	}
	out := s
	out.Cases = s.Cases[:n]
	return out
}

// LoadFile reads and validates one fixture file.
func LoadFile(path string) (Set, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Set{}, err
	}
	var s Set
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		// Retry leniently: an extra field added by the fixture generator
		// should not make the file unreadable.
		if uerr := json.Unmarshal(raw, &s); uerr != nil {
			return Set{}, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	if err := s.Validate(); err != nil {
		return Set{}, fmt.Errorf("%s: %w", path, err)
	}
	s.Source = path
	return s, nil
}

// Load resolves a fixture set for intent.
//
// Resolution order:
//  1. explicitPath, when non-empty — a hard failure if it cannot be read.
//  2. dir/<INTENT>.json — used when present and valid.
//  3. the built-in generic set, relabelled with the requested intent.
//
// The returned error is non-nil only for an unusable explicit path or a
// corrupt intent file; a merely absent file yields the built-in set.
func Load(dir, intent, explicitPath string) (Set, error) {
	if explicitPath != "" {
		return LoadFile(explicitPath)
	}
	if dir != "" && intent != "" {
		path := filepath.Join(dir, strings.ToUpper(intent)+".json")
		s, err := LoadFile(path)
		switch {
		case err == nil:
			return s, nil
		case errors.Is(err, fs.ErrNotExist):
			// Fall through to the built-in set.
		default:
			return Set{}, err
		}
	}
	return Builtin(intent), nil
}

// FindDir locates a bench/fixtures directory so that tsc works from anywhere
// in a checkout. It returns "" when there is none.
//
// At each ancestor it looks for bench/fixtures directly, and then for exactly
// one immediate child holding one - a repository whose tool lives in
// <root>/<project>/tools/tsc and whose fixtures live in
// <root>/<project>/bench/fixtures is otherwise invisible when tsc is run from
// <root>. Getting this wrong is not a cosmetic problem: it silently
// substitutes generic fixtures for an intent's real ones, and any finding
// then describes a module scored against somebody else's data. An ambiguous
// match (two candidate children) is treated as no match rather than a guess.
func FindDir(start string) string {
	dir, err := filepath.Abs(start)
	if err != nil {
		return ""
	}
	for {
		if candidate := filepath.Join(dir, "bench", "fixtures"); isDir(candidate) {
			return candidate
		}
		if candidate, ok := soleChildFixtureDir(dir); ok {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// soleChildFixtureDir returns dir's only immediate child containing
// bench/fixtures, and whether there was exactly one.
func soleChildFixtureDir(dir string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	found := ""
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		candidate := filepath.Join(dir, e.Name(), "bench", "fixtures")
		if !isDir(candidate) {
			continue
		}
		if found != "" {
			return "", false // ambiguous; refuse to guess
		}
		found = candidate
	}
	return found, found != ""
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// AvailableIntents lists the intents that have a fixture file in dir.
func AvailableIntents(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		out = append(out, strings.TrimSuffix(e.Name(), ".json"))
	}
	return out, nil
}
