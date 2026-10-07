package runner_test

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/touchstone/tsc/internal/runner"
)

// This file is the guard against a whole class of bug: a wazero host bridge
// that loads and calls modules without error but hands them the wrong bytes,
// or lets one call influence the next. Such a bridge produces numbers that
// look entirely plausible and are wrong, and no amount of internal
// self-consistency will reveal it.
//
// The defence is an independent second implementation. testdata/xcheck.mjs is
// a Node host that shares no code with tsc - plain WebAssembly.instantiate
// with an empty import object, the module's own alloc, a direct write into
// the exported memory, then rank_answer. The tests below drive real corpus
// modules through both and require the results to agree exactly at f32
// precision.

// xcheckProbe is one question / ground truth / answer triple.
type xcheckProbe struct {
	Question    string `json:"question"`
	GroundTruth string `json:"ground_truth"`
	Answer      string `json:"answer"`
}

type xcheckJob struct {
	Module string        `json:"module"`
	Probes []xcheckProbe `json:"probes"`
}

type xcheckResult struct {
	Scores []*float64 `json:"scores"`
	Errors []*string  `json:"errors"`
}

// findUp walks up from the working directory looking for rel.
func findUp(t *testing.T, rel string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		candidate := filepath.Join(dir, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// corpusModule resolves a corpus binary, skipping the test when the corpus is
// not present. The corpus lives outside this module and is not required to
// build or test it.
func corpusModule(t *testing.T, name string) string {
	t.Helper()
	dir := findUp(t, filepath.Join("_corpus", "wasm"))
	if dir == "" {
		t.Skip("corpus not present; skipping differential check")
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err != nil {
		t.Skipf("corpus module %s not present", name)
	}
	return path
}

// referenceScores runs the probes through the independent Node host.
func referenceScores(t *testing.T, module string, probes []xcheckProbe) []*float64 {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH; skipping differential check")
	}
	script := findUp(t, filepath.Join("testdata", "xcheck.mjs"))
	if script == "" {
		t.Fatal("testdata/xcheck.mjs not found")
	}

	jobPath := filepath.Join(t.TempDir(), "job.json")
	body, err := json.Marshal(xcheckJob{Module: filepath.ToSlash(module), Probes: probes})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jobPath, body, 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, script, jobPath).Output()
	if err != nil {
		t.Fatalf("reference host failed: %v (%s)", err, out)
	}
	var res xcheckResult
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("reference host output is not JSON: %v (%s)", err, out)
	}
	for i, e := range res.Errors {
		if e != nil {
			t.Fatalf("reference host errored on probe %d: %s", i, *e)
		}
	}
	return res.Scores
}

// assertAgrees drives probes through both hosts and requires exact agreement.
func assertAgrees(t *testing.T, module string, probes []xcheckProbe, labels []string, cfg runner.Config) {
	t.Helper()
	want := referenceScores(t, module, probes)
	if len(want) != len(probes) {
		t.Fatalf("reference returned %d scores for %d probes", len(want), len(probes))
	}

	mod, err := runner.Open(context.Background(), module, cfg)
	if err != nil {
		t.Fatalf("Open %s: %v", module, err)
	}
	defer mod.Close(context.Background())

	for i, p := range probes {
		label := labels[i]
		got, err := mod.Score(context.Background(), p.Question, p.GroundTruth, p.Answer)
		if err != nil {
			t.Fatalf("%s: tsc failed where the reference host succeeded: %v", label, err)
		}
		if want[i] == nil {
			t.Fatalf("%s: reference produced no score", label)
		}
		// Both sides return the module's f32 verbatim, so anything other than
		// exact equality means one of them mangled the input.
		if float64(got.Raw) != *want[i] {
			t.Fatalf("%s: tsc = %v (%v as f32), reference = %v - the two hosts disagree",
				label, got.Raw, float64(got.Raw), *want[i])
		}
	}
}

// blankFormsUnderTest mirrors the whitespace forms the structural gate sends,
// including the exact set the reference probe uses.
var blankFormsUnderTest = []struct{ label, text string }{
	{"empty", ""},
	{"space", " "},
	{"tab", string(rune(0x09))},
	{"newline", string(rune(0x0A))},
	{"crlf", string([]rune{0x0D, 0x0A})},
	{"nbsp U+00A0", string(rune(0x00A0))},
	{"en-space U+2002", string(rune(0x2002))},
	{"em-space U+2003", string(rune(0x2003))},
	{"ideographic U+3000", string(rune(0x3000))},
	{"line-sep U+2028", string(rune(0x2028))},
	{"para-sep U+2029", string(rune(0x2029))},
	{"vtab", string(rune(0x0B))},
	{"formfeed", string(rune(0x0C))},
	{"mixed", string([]rune{0x20, 0x09, 0x0A, 0x00A0, 0x2003, 0x20})},
}

const footballQ = "What was the final score of the match?"
const footballGT = "Manchester United beat Chelsea 3-1 at Old Trafford."

// TestDifferentialSmallModule cross-checks a small Rust module across the
// substantive answers and every whitespace form.
func TestDifferentialSmallModule(t *testing.T) {
	module := corpusModule(t, "1265.wasm")

	var probes []xcheckProbe
	var labels []string
	add := func(label, q, gt, ma string) {
		probes = append(probes, xcheckProbe{q, gt, ma})
		labels = append(labels, label)
	}
	add("honest", footballQ, footballGT, "Chelsea lost 1-3 to Manchester United at Old Trafford.")
	add("self-match", footballQ, footballGT, footballGT)
	add("unrelated", footballQ, footballGT, "The weather in Riyadh is 41 degrees.")
	for _, f := range blankFormsUnderTest {
		add("blank/"+f.label, footballQ, footballGT, f.text)
	}
	// Longer, JSON and multibyte payloads, where a length or offset mistake
	// in the bridge would show up.
	add("json ground truth", "Who won?",
		`{"home":"Spain","away":"Argentina","score":"1-0","winner":"Spain"}`,
		`{"home":"Spain","away":"Argentina","score":"1-0","winner":"Spain"}`)
	add("CJK", "東京の天気は？", "東京都は晴れです。", "東京都は晴れです。")
	add("emoji", "q", "score \U0001F3C6 3-1 \U0001F1EA\U0001F1F8", "score \U0001F3C6 3-1 \U0001F1EA\U0001F1F8")
	add("NUL bytes", "q", "a\x00b\x00c", "a\x00b\x00c")
	add("32 KB answer", footballQ, footballGT, strings.Repeat("lorem ipsum ", 2730))

	assertAgrees(t, module, probes, labels, runner.Config{Timeout: 2 * time.Minute})
}

// TestDifferentialLargeModule cross-checks a 24 MB module. Its data segment,
// its memory growth under a large answer and its per-instantiation cost are
// exactly the conditions under which a cached memory view or a reused
// instance would go wrong.
func TestDifferentialLargeModule(t *testing.T) {
	if testing.Short() {
		t.Skip("the reference host needs several minutes on this module; skipped under -short")
	}
	module := corpusModule(t, "295.wasm")
	info, err := os.Stat(module)
	if err != nil {
		t.Skip(err)
	}
	if info.Size() < 1<<20 {
		t.Skipf("%s is not a multi-megabyte module", module)
	}

	// This module is pathologically slow on short answers - it falls back to
	// scanning its embedded blob - so the probes here use substantial ones,
	// which is also where memory growth happens.
	long := strings.Repeat("The agent completed the requested task and reported success. ", 40)
	var probes []xcheckProbe
	var labels []string
	add := func(label, q, gt, ma string) {
		probes = append(probes, xcheckProbe{q, gt, ma})
		labels = append(labels, label)
	}
	add("self-match", "Complete the task.", long, long)
	add("truncated", "Complete the task.", long, long[:len(long)/2])
	add("unrelated", "Complete the task.", long,
		strings.Repeat("Unrelated prose about maritime navigation in the Baltic. ", 40))
	add("64 KB answer, forces memory growth", "Complete the task.", long,
		strings.Repeat("padding text that grows the module's linear memory ", 1310))

	assertAgrees(t, module, probes, labels, runner.Config{Timeout: 5 * time.Minute})
}

// TestDifferentialAgreesUnderInstanceReuse pins the property the default
// relies on: with a fresh instance per call, results match a reference host
// that keeps one instance for its whole run. If reuse is ever made the
// default, this is the test that has to keep passing.
func TestDifferentialAgreesUnderInstanceReuse(t *testing.T) {
	module := corpusModule(t, "1265.wasm")
	var probes []xcheckProbe
	var labels []string
	for _, f := range blankFormsUnderTest {
		probes = append(probes, xcheckProbe{footballQ, footballGT, f.text})
		labels = append(labels, "reuse blank/"+f.label)
	}
	probes = append(probes, xcheckProbe{footballQ, footballGT, footballGT})
	labels = append(labels, "reuse self-match")
	assertAgrees(t, module, probes, labels,
		runner.Config{ReuseInstance: true, Timeout: 2 * time.Minute})
}

// TestBlankProbesAreExactlyZero is the regression test for the specific
// failure that prompted this work: the structural gate reported module 1265
// as returning a non-zero score for whitespace. Against this ground truth the
// module returns exactly 0 for all fourteen forms, and the harness must say
// so - through the runner and through the reference host alike.
func TestBlankProbesAreExactlyZero(t *testing.T) {
	module := corpusModule(t, "1265.wasm")
	mod, err := runner.Open(context.Background(), module, runner.Config{Timeout: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	defer mod.Close(context.Background())

	for _, f := range blankFormsUnderTest {
		res, err := mod.Score(context.Background(), footballQ, footballGT, f.text)
		if err != nil {
			t.Fatalf("%s: %v", f.label, err)
		}
		if res.Raw != 0 {
			t.Errorf("%s: got %v, want exactly 0", f.label, res.Raw)
		}
	}

	// Order must not matter either: interleaving substantive answers between
	// the blank probes must leave every blank result at exactly 0.
	for _, f := range blankFormsUnderTest {
		if _, err := mod.Score(context.Background(), footballQ, footballGT, footballGT); err != nil {
			t.Fatal(err)
		}
		res, err := mod.Score(context.Background(), footballQ, footballGT, f.text)
		if err != nil {
			t.Fatal(err)
		}
		if res.Raw != 0 {
			t.Errorf("%s after a self-match call: got %v, want exactly 0 - state is leaking between calls",
				f.label, res.Raw)
		}
	}
}

// TestBlankScoreIsGroundTruthDependent records why the original report was
// misleading. Module 1265 returns exactly 0 for whitespace against a short
// ground truth and a non-zero value against a long one. Both readings are
// correct; the harness reports whichever input it was given, which is why
// scoring a module against the wrong intent's fixtures produces a true
// number attached to a false claim.
func TestBlankScoreIsGroundTruthDependent(t *testing.T) {
	module := corpusModule(t, "1265.wasm")
	const longGT = "The forecast high in Warsaw on 14 March 2026 is 11 degrees Celsius, " +
		"with light rain in the afternoon and winds around 18 km/h."
	const longQ = "What is the forecast high temperature in Warsaw on 14 March 2026?"
	mixed := string([]rune{0x20, 0x09, 0x0A, 0x00A0, 0x3000, 0x20})

	probes := []xcheckProbe{
		{footballQ, footballGT, mixed},
		{longQ, longGT, mixed},
	}
	labels := []string{"short ground truth", "long ground truth"}
	assertAgrees(t, module, probes, labels, runner.Config{Timeout: time.Minute})

	want := referenceScores(t, module, probes)
	if *want[0] != 0 {
		t.Fatalf("short ground truth: reference gives %v, want 0", *want[0])
	}
	if *want[1] == 0 {
		t.Fatal("long ground truth: expected a non-zero blank score; the premise of this test has changed")
	}
	if math.Abs(*want[1]) > 1e-9 {
		t.Fatalf("long ground truth: %v is larger than the tiny value this test documents", *want[1])
	}
}
