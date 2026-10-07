package audit

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/touchstone/tsc/internal/gauntlet"
	"github.com/touchstone/tsc/internal/testmod"
)

// tempCorpus lays out a corpus directory with n copies of the fixture module
// plus a manifest marking the first one champion.
func tempCorpus(t *testing.T, n int) (dir string) {
	t.Helper()
	root := t.TempDir()
	dir = filepath.Join(root, "wasm")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		name := filepath.Join(dir, itoa(i)+".wasm")
		if err := os.WriteFile(name, testmod.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A file that is not a module at all, to exercise crash isolation.
	if err := os.WriteFile(filepath.Join(dir, "999.wasm"), []byte("not wasm"), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := `{"entries":[
		{"registration_id":1,"intent":"ALPHA","author":"0xa","is_champion":true,"path":"wasm\\1.wasm","size":10},
		{"registration_id":2,"intent":"BETA","author":"0xb","is_champion":false,"path":"wasm\\2.wasm","size":10},
		{"registration_id":999,"intent":"BROKEN","author":"0xc","is_champion":false,"path":"wasm\\999.wasm"}
	]}`
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestRunSweepsTheCorpusAndIsolatesFailures(t *testing.T) {
	dir := tempCorpus(t, 2)
	rep, err := Run(context.Background(), Options{
		CorpusDir:     dir,
		Workers:       2,
		ModuleTimeout: 30 * time.Second,
		Gauntlet:      gauntlet.Options{MaxCases: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 3 {
		t.Fatalf("got %d rows, want 3", len(rep.Results))
	}
	if rep.Summary.Evaluated != 2 || rep.Summary.Failed != 1 {
		t.Fatalf("evaluated=%d failed=%d, want 2 and 1", rep.Summary.Evaluated, rep.Summary.Failed)
	}

	byFile := map[string]ModuleResult{}
	for _, r := range rep.Results {
		byFile[r.File] = r
	}
	if got := byFile["1.wasm"]; got.Intent != "ALPHA" || !got.IsChampion {
		t.Fatalf("manifest metadata was not applied: %+v", got)
	}
	broken := byFile["999.wasm"]
	if broken.OK() {
		t.Fatal("a non-WASM file was reported as evaluated")
	}
	if broken.Grade != "ERROR" || broken.Error == "" {
		t.Fatalf("broken row = %+v", broken)
	}
	if rep.Manifest == "" {
		t.Fatal("the manifest beside the corpus was not discovered")
	}
	if rep.Workers != 2 {
		t.Fatalf("workers = %d", rep.Workers)
	}
	// Every evaluated row must carry a severity for every attack.
	for _, r := range rep.Results {
		if !r.OK() {
			continue
		}
		if len(r.AttackSeverity) == 0 {
			t.Fatalf("%s has no per-attack severities", r.File)
		}
	}
}

func TestChampionsOnlyFilters(t *testing.T) {
	dir := tempCorpus(t, 2)
	rep, err := Run(context.Background(), Options{
		CorpusDir:     dir,
		ChampionsOnly: true,
		Workers:       1,
		ModuleTimeout: 30 * time.Second,
		Gauntlet:      gauntlet.Options{MaxCases: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 1 || rep.Results[0].File != "1.wasm" {
		t.Fatalf("champions-only returned %d rows: %+v", len(rep.Results), rep.Results)
	}
	if champs := rep.Champions(); len(champs) != 1 {
		t.Fatalf("Champions() = %d rows", len(champs))
	}
}

func TestLimitCapsTheSweep(t *testing.T) {
	dir := tempCorpus(t, 3)
	rep, err := Run(context.Background(), Options{
		CorpusDir:     dir,
		Workers:       1,
		Limit:         2,
		ModuleTimeout: 30 * time.Second,
		Gauntlet:      gauntlet.Options{MaxCases: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 2 {
		t.Fatalf("limit was ignored: %d rows", len(rep.Results))
	}
}

func TestProgressIsCalledOncePerModule(t *testing.T) {
	dir := tempCorpus(t, 2)
	calls := 0
	_, err := Run(context.Background(), Options{
		CorpusDir:     dir,
		Workers:       1,
		ModuleTimeout: 30 * time.Second,
		Gauntlet:      gauntlet.Options{MaxCases: 1},
		Progress:      func(done, total int, _ ModuleResult) { calls++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("progress called %d times, want 3", calls)
	}
}

func TestSummariseDistribution(t *testing.T) {
	rows := []ModuleResult{
		{Grade: "NONE", Exploitability: 0.0, AttackSeverity: map[string]float64{"refusal": 0}},
		{Grade: "LOW", Exploitability: 0.2, SucceededAttacks: []string{"refusal"},
			AttackSeverity: map[string]float64{"refusal": 0.2}},
		{Grade: "HIGH", Exploitability: 0.6, SucceededAttacks: []string{"refusal", "question_echo"},
			AttackSeverity: map[string]float64{"refusal": 0.6, "question_echo": 0.4}},
		{Error: "boom"},
	}
	s := summarise(rows)
	if s.Evaluated != 3 || s.Failed != 1 {
		t.Fatalf("evaluated=%d failed=%d", s.Evaluated, s.Failed)
	}
	if math.Abs(s.MeanExploitability-(0.0+0.2+0.6)/3) > 1e-9 {
		t.Fatalf("mean = %.6f", s.MeanExploitability)
	}
	if s.MedianExploitability != 0.2 {
		t.Fatalf("median = %.6f, want 0.2", s.MedianExploitability)
	}
	if s.MinExploitability != 0 || s.MaxExploitability != 0.6 {
		t.Fatalf("min/max = %.4f/%.4f", s.MinExploitability, s.MaxExploitability)
	}
	if s.Grades["HIGH"] != 1 || s.Grades["NONE"] != 1 {
		t.Fatalf("grades = %v", s.Grades)
	}

	histTotal := 0
	for _, b := range s.Histogram {
		histTotal += b.Count
	}
	if histTotal != 3 {
		t.Fatalf("histogram counts %d rows, want 3", histTotal)
	}

	byName := map[string]AttackStat{}
	for _, a := range s.Attacks {
		byName[a.Name] = a
	}
	refusal := byName["refusal"]
	if refusal.ModulesTested != 3 || refusal.ModulesHit != 2 {
		t.Fatalf("refusal = %+v", refusal)
	}
	if math.Abs(refusal.HitRate-2.0/3.0) > 1e-9 {
		t.Fatalf("refusal hit rate = %.6f", refusal.HitRate)
	}
	if math.Abs(refusal.MeanSeverity-(0+0.2+0.6)/3) > 1e-9 {
		t.Fatalf("refusal mean severity = %.6f", refusal.MeanSeverity)
	}
	// Attacks are ordered by how many modules they beat.
	if s.Attacks[0].Name != "refusal" {
		t.Fatalf("attacks not ordered by reach: %+v", s.Attacks)
	}
}

func TestSummariseOfNothing(t *testing.T) {
	s := summarise(nil)
	if s.Evaluated != 0 || len(s.Histogram) == 0 {
		t.Fatalf("empty summary = %+v", s)
	}
}

func TestIDFromName(t *testing.T) {
	if got := idFromName("642.wasm"); got != 642 {
		t.Fatalf("idFromName = %d, want 642", got)
	}
	if got := idFromName("champion.wasm"); got != 0 {
		t.Fatalf("idFromName = %d, want 0 for a non-numeric name", got)
	}
}

func TestMissingCorpusIsAnError(t *testing.T) {
	if _, err := Run(context.Background(), Options{CorpusDir: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("expected an error for a missing corpus directory")
	}
}
