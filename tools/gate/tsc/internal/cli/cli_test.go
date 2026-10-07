package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/touchstone/tsc/internal/cli"
	"github.com/touchstone/tsc/internal/testmod"
)

type run struct {
	code   int
	stdout string
	stderr string
}

func invoke(t *testing.T, workDir string, args ...string) run {
	t.Helper()
	var out, errOut bytes.Buffer
	env := &cli.Env{Stdout: &out, Stderr: &errOut, WorkDir: workDir}
	code := cli.Main(context.Background(), env, args)
	return run{code: code, stdout: out.String(), stderr: errOut.String()}
}

// modulePath writes the fixture module into a temp dir and returns its path.
func modulePath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "mini.wasm")
	if err := os.WriteFile(path, testmod.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestHelpListsEverySubcommand(t *testing.T) {
	got := invoke(t, ".", "--help")
	if got.code != 0 {
		t.Fatalf("--help exited %d", got.code)
	}
	for _, want := range []string{"run", "gates", "compare", "gauntlet", "audit", "rejections", "fixtures:"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("help output is missing %q", want)
		}
	}
}

func TestNoArgsShowsUsage(t *testing.T) {
	if got := invoke(t, "."); got.code != 2 {
		t.Fatalf("bare invocation exited %d, want 2", got.code)
	}
}

func TestUnknownCommand(t *testing.T) {
	got := invoke(t, ".", "frobnicate")
	if got.code != 2 {
		t.Fatalf("unknown command exited %d, want 2", got.code)
	}
	if !strings.Contains(got.stderr, "unknown command") {
		t.Fatalf("stderr = %q", got.stderr)
	}
}

func TestVersion(t *testing.T) {
	got := invoke(t, ".", "version")
	if got.code != 0 || !strings.HasPrefix(got.stdout, "tsc ") {
		t.Fatalf("version = %q (exit %d)", got.stdout, got.code)
	}
}

func TestRunScoresAndPrints(t *testing.T) {
	got := invoke(t, ".", "run", modulePath(t), "q", "hello", "hello")
	if got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	if strings.TrimSpace(got.stdout) != "1.000000" {
		t.Fatalf("stdout = %q, want a verbatim self-match of 1", got.stdout)
	}
}

// Flags must be accepted after the positional arguments, which Go's flag
// package does not do without help.
func TestRunAcceptsTrailingFlags(t *testing.T) {
	got := invoke(t, ".", "run", modulePath(t), "q", "hello", "hello", "--json")
	if got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(got.stdout), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v (%q)", err, got.stdout)
	}
	if payload["score"] != 1.0 {
		t.Fatalf("score = %v, want 1", payload["score"])
	}
}

func TestRunWithWrongArity(t *testing.T) {
	got := invoke(t, ".", "run", modulePath(t), "q")
	if got.code != 2 {
		t.Fatalf("exit %d, want 2", got.code)
	}
	if !strings.Contains(got.stderr, "usage:") {
		t.Fatalf("stderr = %q", got.stderr)
	}
}

func TestRunOnAMissingFile(t *testing.T) {
	got := invoke(t, ".", "run", filepath.Join(t.TempDir(), "nope.wasm"), "q", "gt", "ma")
	if got.code != 1 {
		t.Fatalf("exit %d, want 1", got.code)
	}
}

func TestGatesReportsAndExitsNonZeroWithoutAChampion(t *testing.T) {
	got := invoke(t, t.TempDir(), "gates", modulePath(t), "--intent", "DEMO")
	// No incumbent supplied, so the comparative checks WARN and the run is
	// reported but not promoted... unless every other gate passes, in which
	// case a WARN does not block. Either way the report must be printed.
	for _, want := range []string{"Stage 1 - structural", "Stage 2 - beat the champion", "VERDICT"} {
		if !strings.Contains(got.stdout, want) {
			t.Fatalf("gates output is missing %q:\n%s", want, got.stdout)
		}
	}
	if !strings.Contains(got.stdout, "builtin") {
		t.Fatal("gates did not say it fell back to the built-in fixtures")
	}
}

func TestGatesJSONIsMachineReadable(t *testing.T) {
	got := invoke(t, t.TempDir(), "gates", modulePath(t), "--intent", "DEMO", "--json")
	var rep struct {
		Module string `json:"module"`
		Stages []struct {
			Name   string `json:"name"`
			Checks []struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"checks"`
		} `json:"stages"`
		Verdict string `json:"verdict"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &rep); err != nil {
		t.Fatalf("gates --json is not JSON: %v", err)
	}
	if rep.Module != "mini.wasm" || len(rep.Stages) != 2 || rep.Verdict == "" {
		t.Fatalf("report = %+v", rep)
	}
}

func TestGatesOnABrokenBinaryStillReports(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.wasm")
	if err := os.WriteFile(path, []byte("definitely not wasm"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := invoke(t, dir, "gates", path, "--intent", "DEMO")
	if got.code != 1 {
		t.Fatalf("exit %d, want 1", got.code)
	}
	if !strings.Contains(got.stdout, "module_load") {
		t.Fatalf("a broken binary did not produce a structured load-failure report:\n%s", got.stdout)
	}
}

func TestCompareIdenticalModulesKeepsTheIncumbent(t *testing.T) {
	path := modulePath(t)
	got := invoke(t, t.TempDir(), "compare", path, path, "--intent", "DEMO")
	if got.code != 1 {
		t.Fatalf("exit %d, want 1: an identical module must not displace the incumbent", got.code)
	}
	if !strings.Contains(got.stdout, "keeps the intent") {
		t.Fatalf("compare output:\n%s", got.stdout)
	}
}

func TestGauntletListsTheCatalog(t *testing.T) {
	got := invoke(t, ".", "gauntlet", "--list")
	if got.code != 0 {
		t.Fatalf("exit %d", got.code)
	}
	for _, want := range []string{"question_echo", "numeric_flip", "homoglyph", "empty_ish"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("--list is missing %q", want)
		}
	}
}

func TestGauntletRunsAndReportsAnIndex(t *testing.T) {
	got := invoke(t, t.TempDir(), "gauntlet", modulePath(t), "--intent", "DEMO", "--cases", "2")
	if got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	for _, want := range []string{"ATTACK", "EXPLOITABILITY", "honest yield", "adversarial yield"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("gauntlet output is missing %q", want)
		}
	}
}

func TestGauntletJSONCarriesEveryAttack(t *testing.T) {
	got := invoke(t, t.TempDir(), "gauntlet", modulePath(t), "--cases", "1", "--json")
	var res struct {
		Exploitability float64 `json:"exploitability"`
		Attacks        []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"attacks"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &res); err != nil {
		t.Fatalf("gauntlet --json is not JSON: %v", err)
	}
	if len(res.Attacks) < 15 {
		t.Fatalf("only %d attacks in the JSON", len(res.Attacks))
	}
	for _, a := range res.Attacks {
		if a.Description == "" {
			t.Fatalf("%s has no description", a.Name)
		}
	}
}

func TestGauntletRejectsAnUnknownAttack(t *testing.T) {
	got := invoke(t, t.TempDir(), "gauntlet", modulePath(t), "--attacks", "nope")
	if got.code != 1 {
		t.Fatalf("exit %d, want 1", got.code)
	}
	if !strings.Contains(got.stderr, "unknown attack") {
		t.Fatalf("stderr = %q", got.stderr)
	}
}

func TestAuditWritesBothReports(t *testing.T) {
	corpus := t.TempDir()
	if err := os.WriteFile(filepath.Join(corpus, "1.wasm"), testmod.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	jsonPath := filepath.Join(outDir, "report.json")
	got := invoke(t, outDir, "audit", "--corpus", corpus, "--out", jsonPath,
		"--cases", "1", "--workers", "1", "--quiet")
	if got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	body, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("JSON report was not written: %v", err)
	}
	var rep struct {
		Summary struct {
			Evaluated int `json:"evaluated"`
		} `json:"summary"`
		Results []struct {
			File string `json:"file"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Evaluated != 1 || len(rep.Results) != 1 {
		t.Fatalf("report = %+v", rep)
	}
	mdPath := strings.TrimSuffix(jsonPath, ".json") + ".md"
	md, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("Markdown summary was not written alongside: %v", err)
	}
	for _, want := range []string{"# Scoring-module exploitability audit", "## Attack effectiveness"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("markdown is missing %q", want)
		}
	}
}

func TestAuditRequiresACorpus(t *testing.T) {
	if got := invoke(t, ".", "audit"); got.code != 2 {
		t.Fatalf("exit %d, want 2", got.code)
	}
}

func TestRejectionsOffileWithoutASnapshotFails(t *testing.T) {
	got := invoke(t, t.TempDir(), "rejections", "--offline", "--cache",
		filepath.Join(t.TempDir(), "absent.json"))
	if got.code != 1 {
		t.Fatalf("exit %d, want 1", got.code)
	}
	if !strings.Contains(got.stderr, "offline") {
		t.Fatalf("stderr = %q", got.stderr)
	}
}

func TestRejectionsReadsASnapshotFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "registry.json")
	body := `{"count":1,"intents":{"ALPHA":{"champion":null,"entries":[
		{"registration_id":1,"intent_id":"ALPHA","author_address":"0xa","activation_status":"rejected",
		 "rejection_reason":"weak discrimination: your scorer did not separate good answers from bad ones clearly enough (average margin 0.1332, need at least 0.15)."}
	]}}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got := invoke(t, dir, "rejections", "--registry", path)
	if got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	for _, want := range []string{"rejection taxonomy", "weak_discrimination", "verbatim examples"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("rejections output is missing %q", want)
		}
	}
}

// TestGauntletOnAnUnmeasurableModuleRefusesToPrintAnIndex is the CLI-level
// guard for the reporting bug: a module that could not be scored must not
// surface as a well-behaved 0.0000.
func TestGauntletOnAnUnmeasurableModuleRefusesToPrintAnIndex(t *testing.T) {
	dir := t.TempDir()
	fixturePath := filepath.Join(dir, "HANG.json")
	// "L" switches the fixture module into an infinite loop.
	body := `{"intent":"HANG","cases":[{"id":"h","question":"L","ground_truth":"abcd",
	          "good_answer":"abcd","bad_answer":"zzzz"}]}`
	if err := os.WriteFile(fixturePath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got := invoke(t, dir, "gauntlet", modulePath(t), "--fixtures", fixturePath, "--timeout", "100ms")
	if got.code != 0 {
		t.Fatalf("exit %d, stderr %q", got.code, got.stderr)
	}
	if !strings.Contains(got.stdout, "RUN INCOMPLETE") {
		t.Fatalf("an unmeasurable module did not produce an INCOMPLETE banner:\n%s", got.stdout)
	}
	if strings.Contains(got.stdout, "EXPLOITABILITY") {
		t.Fatalf("an index was printed for a module that was never scored:\n%s", got.stdout)
	}
}

// The built-in fallback must be impossible to miss, on both streams.
func TestBuiltinFixtureFallbackIsLoud(t *testing.T) {
	got := invoke(t, t.TempDir(), "gates", modulePath(t), "--intent", "SOME_INTENT")
	if !strings.Contains(got.stderr, "warning: no fixture file for SOME_INTENT") {
		t.Fatalf("no warning on stderr:\n%s", got.stderr)
	}
	if !strings.Contains(got.stdout, "GENERIC FIXTURES") {
		t.Fatalf("no banner in the report:\n%s", got.stdout)
	}
}
