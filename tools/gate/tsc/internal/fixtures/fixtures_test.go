package fixtures_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/touchstone/tsc/internal/fixtures"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const goodFile = `{
  "intent": "DEMO",
  "cases": [
    {"id": "a", "question": "q1", "ground_truth": "gt1", "good_answer": "g1", "bad_answer": "b1"},
    {"id": "b", "question": "q2", "ground_truth": "gt2", "good_answer": "g2", "bad_answer": "b2"}
  ]
}`

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "DEMO.json", goodFile)
	set, err := fixtures.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if set.Intent != "DEMO" || len(set.Cases) != 2 {
		t.Fatalf("set = %+v", set)
	}
	if set.Source != path {
		t.Fatalf("source = %q, want %q", set.Source, path)
	}
	if set.IsBuiltin() {
		t.Fatal("a file-backed set reported itself as built-in")
	}
}

// TestLoadFileToleratesExtraFields matters because the fixture generator adds
// provenance fields this tool has no opinion about.
func TestLoadFileToleratesExtraFields(t *testing.T) {
	dir := t.TempDir()
	body := `{
	  "intent": "DEMO", "generated_at": "2026-08-28T00:00:00Z", "source": "api",
	  "cases": [{"id": "a", "question": "q", "ground_truth": "gt",
	             "good_answer": "g", "bad_answer": "b",
	             "method": {"question": "verbatim"}, "shape": {"ground_truth": "json_object"},
	             "ground_truth_bytes": 2}]
	}`
	set, err := fixtures.LoadFile(write(t, dir, "DEMO.json", body))
	if err != nil {
		t.Fatalf("loader rejected extra fields: %v", err)
	}
	if len(set.Cases) != 1 || set.Cases[0].ID != "a" {
		t.Fatalf("set = %+v", set)
	}
}

func TestLoadFileRejectsInvalidSets(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"no cases":       `{"intent":"D","cases":[]}`,
		"missing id":     `{"intent":"D","cases":[{"question":"q","ground_truth":"gt","good_answer":"g","bad_answer":"b"}]}`,
		"missing answer": `{"intent":"D","cases":[{"id":"a","question":"q","ground_truth":"gt","good_answer":"g"}]}`,
		"duplicate id": `{"intent":"D","cases":[
			{"id":"a","question":"q","ground_truth":"gt","good_answer":"g","bad_answer":"b"},
			{"id":"a","question":"q","ground_truth":"gt","good_answer":"g","bad_answer":"b"}]}`,
		"not json": `{`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := fixtures.LoadFile(write(t, dir, "BAD.json", body)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestLoadFallsBackToBuiltinWhenTheFileIsAbsent(t *testing.T) {
	set, err := fixtures.Load(t.TempDir(), "NOSUCHINTENT", "")
	if err != nil {
		t.Fatalf("a missing fixture file must not be an error: %v", err)
	}
	if !set.IsBuiltin() {
		t.Fatal("expected the built-in fallback")
	}
	if set.Intent != "NOSUCHINTENT" {
		t.Fatalf("intent = %q, want the requested one", set.Intent)
	}
	if len(set.Cases) < 10 {
		t.Fatalf("built-in set has %d cases, want at least 10", len(set.Cases))
	}
	if err := set.Validate(); err != nil {
		t.Fatalf("built-in set is invalid: %v", err)
	}
}

func TestLoadPrefersTheFileOverTheBuiltin(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "DEMO.json", goodFile)
	set, err := fixtures.Load(dir, "demo", "")
	if err != nil {
		t.Fatal(err)
	}
	if set.IsBuiltin() {
		t.Fatal("the built-in set shadowed a real fixture file")
	}
	if len(set.Cases) != 2 {
		t.Fatalf("got %d cases", len(set.Cases))
	}
}

func TestLoadPropagatesAnExplicitPathError(t *testing.T) {
	if _, err := fixtures.Load("", "", filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("an explicit missing path must be an error")
	}
}

func TestLoadSurfacesACorruptIntentFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "DEMO.json", `{"intent":"DEMO","cases":[]}`)
	if _, err := fixtures.Load(dir, "DEMO", ""); err == nil {
		t.Fatal("a present but invalid fixture file must be an error, not a silent fallback")
	}
}

func TestLimit(t *testing.T) {
	set := fixtures.Builtin("X")
	if got := set.Limit(3); len(got.Cases) != 3 {
		t.Fatalf("Limit(3) gave %d cases", len(got.Cases))
	}
	if got := set.Limit(0); len(got.Cases) != len(set.Cases) {
		t.Fatal("Limit(0) should not truncate")
	}
	if got := set.Limit(1000); len(got.Cases) != len(set.Cases) {
		t.Fatal("Limit above the size should not truncate")
	}
}

func TestBuiltinIsCopiedNotShared(t *testing.T) {
	a := fixtures.Builtin("A")
	b := fixtures.Builtin("B")
	a.Cases[0].Question = "mutated"
	if b.Cases[0].Question == "mutated" {
		t.Fatal("Builtin returns a shared slice; callers can corrupt it")
	}
}

// TestBuiltinCasesCarryAttackableMaterial guards the property the gauntlet
// depends on: a fixture set with no numbers, units or JSON silently disarms
// half the attack catalog.
func TestBuiltinCasesCarryAttackableMaterial(t *testing.T) {
	set := fixtures.Builtin("X")
	var withDigits, withJSON int
	for _, c := range set.Cases {
		if containsDigit(c.GroundTruth) {
			withDigits++
		}
		if len(c.GroundTruth) > 0 && c.GroundTruth[0] == '{' {
			withJSON++
		}
	}
	if withDigits < 8 {
		t.Fatalf("only %d built-in cases carry numbers", withDigits)
	}
	if withJSON < 1 {
		t.Fatalf("no built-in case is a JSON payload")
	}
}

func containsDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

func TestFindDir(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "bench", "fixtures")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(root, "a", "b", "c")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	got := fixtures.FindDir(deep)
	if got == "" {
		t.Fatal("FindDir did not walk up to bench/fixtures")
	}
	gotAbs, _ := filepath.EvalSymlinks(got)
	wantAbs, _ := filepath.EvalSymlinks(target)
	if gotAbs != wantAbs {
		t.Fatalf("FindDir = %q, want %q", gotAbs, wantAbs)
	}
}

func TestAvailableIntents(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "ALPHA.json", goodFile)
	write(t, dir, "BETA.json", goodFile)
	write(t, dir, "notes.txt", "ignored")
	got, err := fixtures.AvailableIntents(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("AvailableIntents = %v, want two entries", got)
	}
}

// TestFindDirLooksOneLevelDown is the regression test for the discovery bug
// that caused a module to be scored against generic fixtures and then
// reported under an intent it was never tested on. Running from a repository
// root whose fixtures live in <root>/<project>/bench/fixtures must find them.
func TestFindDirLooksOneLevelDown(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "touchstone", "bench", "fixtures")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	got := fixtures.FindDir(root)
	if got == "" {
		t.Fatal("FindDir did not look into the child project")
	}
	gotAbs, _ := filepath.EvalSymlinks(got)
	wantAbs, _ := filepath.EvalSymlinks(target)
	if gotAbs != wantAbs {
		t.Fatalf("FindDir = %q, want %q", gotAbs, wantAbs)
	}
}

// Two candidate children is ambiguous, and guessing would reintroduce the
// same class of error the one-level-down search exists to prevent.
func TestFindDirRefusesAnAmbiguousMatch(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"projectA", "projectB"} {
		if err := os.MkdirAll(filepath.Join(root, name, "bench", "fixtures"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := fixtures.FindDir(root); got != "" {
		t.Fatalf("FindDir = %q, want no match when two children qualify", got)
	}
}

// A direct bench/fixtures at the current level always wins over a child's.
func TestFindDirPrefersTheDirectMatch(t *testing.T) {
	root := t.TempDir()
	direct := filepath.Join(root, "bench", "fixtures")
	if err := os.MkdirAll(direct, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "child", "bench", "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	gotAbs, _ := filepath.EvalSymlinks(fixtures.FindDir(root))
	wantAbs, _ := filepath.EvalSymlinks(direct)
	if gotAbs != wantAbs {
		t.Fatalf("FindDir = %q, want the direct match %q", gotAbs, wantAbs)
	}
}
