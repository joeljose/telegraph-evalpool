package corpus_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/touchstone/tsc/internal/corpus"
)

const manifestBody = `{
  "summary": {"total_entries": 3},
  "entries": [
    {"registration_id": 636, "intent": "WEATHER_FORECAST", "author": "0xa", "is_champion": true,
     "activation_status": "active", "size": 23989222, "path": "wasm\\636.wasm", "status": "ok",
     "eval": {"candidate_margin": 0.5302, "champion_margin": 0.4561, "candidate_wins": 15,
              "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
              "score_stddev": 0.379, "historical_rows_evaluated": 0}},
    {"registration_id": 7, "intent": "WEATHER_FORECAST", "author": "0xb", "is_champion": false,
     "activation_status": "rejected", "size": 16292, "path": "wasm\\7.wasm", "status": "ok",
     "eval": {"candidate_margin": 0.4058, "champion_margin": 0.7275, "candidate_wins": 15,
              "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
              "score_stddev": 0.2634, "historical_rows_evaluated": 0}},
    {"registration_id": 5, "intent": "CHAT_COMPLETION", "author": "0xc", "is_champion": false,
     "activation_status": "rejected", "path": "wasm\\18.wasm", "status": "duplicate", "eval": null}
  ]
}`

func write(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(path, []byte(manifestBody), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAndLookup(t *testing.T) {
	man, err := corpus.Load(write(t, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if len(man.Entries) != 3 {
		t.Fatalf("got %d entries", len(man.Entries))
	}

	// The manifest stores Windows-style paths; lookup must be by base name.
	e, ok := man.ByFile("636.wasm")
	if !ok || e.Intent != "WEATHER_FORECAST" || !e.IsChampion {
		t.Fatalf("ByFile(636.wasm) = %+v, %v", e, ok)
	}
	if _, ok := man.ByFile("nope.wasm"); ok {
		t.Fatal("ByFile matched a file that is not in the manifest")
	}

	champ, ok := man.Champion("weather_forecast")
	if !ok || champ.RegistrationID != 636 {
		t.Fatalf("Champion = %+v, %v", champ, ok)
	}
	if champ.Eval == nil || champ.Eval.CandidateMargin != 0.5302 {
		t.Fatalf("champion eval = %+v", champ.Eval)
	}
	if _, ok := man.Champion("CHAT_COMPLETION"); ok {
		t.Fatal("Champion returned a result for an intent with no champion")
	}

	intents := man.Intents()
	if len(intents) != 2 {
		t.Fatalf("Intents = %v", intents)
	}
}

func TestFileNameFallsBackToTheRegistrationID(t *testing.T) {
	e := corpus.Entry{RegistrationID: 42, Path: ""}
	if got := e.FileName(); got != "42.wasm" {
		t.Fatalf("FileName = %q, want 42.wasm", got)
	}
	e = corpus.Entry{RegistrationID: 42, Path: `wasm\636.wasm`}
	if got := e.FileName(); got != "636.wasm" {
		t.Fatalf("FileName = %q, want 636.wasm", got)
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	write(t, root)
	wasmDir := filepath.Join(root, "wasm")
	if err := os.MkdirAll(wasmDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := corpus.Discover(wasmDir); got == "" {
		t.Fatal("Discover did not find the manifest one level up")
	}
	if got := corpus.Discover(t.TempDir()); got != "" {
		t.Fatalf("Discover = %q, want empty", got)
	}
}

func TestNilManifestIsUsable(t *testing.T) {
	var man *corpus.Manifest
	if _, ok := man.ByFile("x.wasm"); ok {
		t.Fatal("nil manifest returned an entry")
	}
	if _, ok := man.Champion("X"); ok {
		t.Fatal("nil manifest returned a champion")
	}
	if man.Intents() != nil {
		t.Fatal("nil manifest returned intents")
	}
}

func TestLoadRejectsGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := corpus.Load(path); err == nil {
		t.Fatal("expected a parse error")
	}
	if _, err := corpus.Load(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("expected a read error")
	}
}
