package gates_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/gates"
	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/testmod"
)

// The fixture module scores common_prefix(gt, ma) / max(len(gt), len(ma)), so
// a case whose good answer shares a prefix with the ground truth and whose bad
// answer does not is separated cleanly, and the expected numbers are exact.
func prefixSet() fixtures.Set {
	return fixtures.Set{
		Intent: "TEST",
		Source: "test",
		Cases: []fixtures.Case{
			{ID: "c1", Question: "q1", GroundTruth: "abcdefgh", GoodAnswer: "abcdefgh", BadAnswer: "zzzzzzzz"},
			{ID: "c2", Question: "q2", GroundTruth: "abcdefgh", GoodAnswer: "abcd", BadAnswer: "zzzz"},
			{ID: "c3", Question: "q3", GroundTruth: "abcdefgh", GoodAnswer: "abcdef", BadAnswer: "zzzzzz"},
		},
	}
}

func open(t *testing.T, cfg runner.Config) *runner.Module {
	t.Helper()
	mod, err := runner.OpenBytes(context.Background(), "mini.wasm", testmod.Bytes(), cfg)
	if err != nil {
		t.Fatalf("OpenBytes: %v", err)
	}
	t.Cleanup(func() { _ = mod.Close(context.Background()) })
	return mod
}

func approx(t *testing.T, got, want float64, label string) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("%s = %.8f, want %.8f", label, got, want)
	}
}

func TestEvaluateMath(t *testing.T) {
	ev, err := gates.Evaluate(context.Background(), open(t, runner.Config{}), prefixSet())
	if err != nil {
		t.Fatal(err)
	}
	if ev.ComparableCases != 3 || ev.FailedCases != 0 {
		t.Fatalf("comparable=%d failed=%d, want 3 and 0", ev.ComparableCases, ev.FailedCases)
	}
	// self is always 1.0; good is 8/8, 4/8, 6/8; bad is always 0.
	approx(t, ev.WorstSelfMatch, 1, "worst_self_match")
	approx(t, ev.Margin, (1.0+0.5+0.75)/3, "margin")
	if ev.Wins != 3 || ev.Ties != 0 {
		t.Fatalf("wins=%d ties=%d, want 3 and 0", ev.Wins, ev.Ties)
	}
	// Scores are 1,1,0, 1,0.5,0, 1,0.75,0 - mean 0.583333.
	want := []float64{1, 1, 0, 1, 0.5, 0, 1, 0.75, 0}
	mean := 0.0
	for _, v := range want {
		mean += v
	}
	mean /= float64(len(want))
	variance := 0.0
	for _, v := range want {
		variance += (v - mean) * (v - mean)
	}
	approx(t, ev.ScoreStdDev, math.Sqrt(variance/float64(len(want))), "score_stddev")
}

func TestEvaluateCountsTiesSeparatelyFromWins(t *testing.T) {
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "tie", Question: "q", GroundTruth: "abcd", GoodAnswer: "zzzz", BadAnswer: "yyyy"},
		{ID: "win", Question: "q", GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "yyyy"},
	}}
	ev, err := gates.Evaluate(context.Background(), open(t, runner.Config{}), set)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Wins != 1 || ev.Ties != 1 {
		t.Fatalf("wins=%d ties=%d, want 1 and 1", ev.Wins, ev.Ties)
	}
	approx(t, ev.Margin, 0.5, "margin")
}

func TestEvaluateSurvivesATrappingCase(t *testing.T) {
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "ok", Question: "q", GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zzzz"},
		{ID: "trap", Question: testmod.ModeTrap, GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zzzz"},
	}}
	ev, err := gates.Evaluate(context.Background(), open(t, runner.Config{}), set)
	if err != nil {
		t.Fatalf("Evaluate returned an error for a trapping module: %v", err)
	}
	if ev.ComparableCases != 1 || ev.FailedCases != 1 {
		t.Fatalf("comparable=%d failed=%d, want 1 and 1", ev.ComparableCases, ev.FailedCases)
	}
	approx(t, ev.Margin, 1, "margin over the surviving case")
}

func TestEvaluateRecordsNaNAsAViolation(t *testing.T) {
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "nan", Question: testmod.ModeNaN, GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zzzz"},
	}}
	ev, err := gates.Evaluate(context.Background(), open(t, runner.Config{}), set)
	if err != nil {
		t.Fatal(err)
	}
	if len(ev.Violations) == 0 {
		t.Fatal("a NaN return was not recorded as a violation")
	}
}

func TestOversizedAnswerIsAHostRejection(t *testing.T) {
	big := strings.Repeat("x", runner.MaxMinerAnswerBytes+1)
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "big", Question: "q", GroundTruth: "abcd", GoodAnswer: big, BadAnswer: "zzzz"},
	}}
	ev, err := gates.Evaluate(context.Background(), open(t, runner.Config{}), set)
	if err != nil {
		t.Fatal(err)
	}
	if ev.HostRejectedCases != 1 {
		t.Fatalf("host_rejected=%d, want 1", ev.HostRejectedCases)
	}
	if over := gates.OversizedAnswers(set); len(over) != 1 || over[0] != "big" {
		t.Fatalf("OversizedAnswers = %v, want [big]", over)
	}
}

func TestStage1PassesForAWellBehavedModule(t *testing.T) {
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), prefixSet(), gates.Options{
		Intent: "TEST",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]gates.Status{
		"imports":              gates.StatusPass,
		"export_alloc":         gates.StatusPass,
		"export_dealloc":       gates.StatusPass,
		"export_rank_answer":   gates.StatusPass,
		"export_memory":        gates.StatusPass,
		"blank_zero":           gates.StatusPass,
		"self_beats_unrelated": gates.StatusPass,
		"adversarial_input":    gates.StatusPass,
		"worst_self_match":     gates.StatusPass,
		"score_stddev":         gates.StatusPass,
		"margin_floor":         gates.StatusPass,
		"time_budget":          gates.StatusPass,
	}
	got := map[string]gates.Status{}
	for _, s := range rep.Stages {
		for _, c := range s.Checks {
			got[c.ID] = c.Status
		}
	}
	for id, status := range want {
		if got[id] != status {
			t.Errorf("check %s = %q, want %q", id, got[id], status)
		}
	}
	// Without an incumbent, the head-to-head checks must warn rather than
	// silently pass.
	for _, id := range []string{"margin_vs_champion", "wins_vs_champion"} {
		if got[id] != gates.StatusWarn {
			t.Errorf("check %s = %q, want WARN with no champion supplied", id, got[id])
		}
	}
	if rep.Budget != gates.FixtureGateBudget {
		t.Errorf("budget = %s, want %s", rep.Budget, gates.FixtureGateBudget)
	}
	if rep.Elapsed <= 0 {
		t.Error("elapsed was not recorded")
	}
}

// TestMarginTieIsARejection pins the asymmetry recovered from the live
// registry: separation must be strictly better, ordering need only match.
func TestMarginTieIsARejection(t *testing.T) {
	mod := open(t, runner.Config{})
	set := prefixSet()
	ev, err := gates.Evaluate(context.Background(), mod, set)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("exact tie on margin", func(t *testing.T) {
		rep, err := gates.Run(context.Background(), mod, set, gates.Options{
			Champion: gates.Champion{Source: "test", Margin: ev.Margin, Wins: ev.Wins, Known: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		c := findCheck(t, rep, "margin_vs_champion")
		if c.Status != gates.StatusTie {
			t.Fatalf("margin_vs_champion = %q, want TIE", c.Status)
		}
		if !strings.Contains(c.NodeMessage, "not just tie it") {
			t.Fatalf("node message does not quote the tie rule: %q", c.NodeMessage)
		}
		if rep.Promoted {
			t.Fatal("a margin tie was promoted; ties go to the incumbent")
		}
	})

	t.Run("exact tie on wins is survivable", func(t *testing.T) {
		rep, err := gates.Run(context.Background(), mod, set, gates.Options{
			Champion: gates.Champion{Source: "test", Margin: ev.Margin - 0.01, Wins: ev.Wins, Known: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		if c := findCheck(t, rep, "wins_vs_champion"); c.Status != gates.StatusPass {
			t.Fatalf("wins_vs_champion = %q, want PASS when the counts match", c.Status)
		}
		if c := findCheck(t, rep, "margin_vs_champion"); c.Status != gates.StatusPass {
			t.Fatalf("margin_vs_champion = %q, want PASS when strictly ahead", c.Status)
		}
	})

	t.Run("fewer wins is a rejection", func(t *testing.T) {
		rep, err := gates.Run(context.Background(), mod, set, gates.Options{
			Champion: gates.Champion{Source: "test", Margin: 0, Wins: ev.Wins + 1, Known: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		c := findCheck(t, rep, "wins_vs_champion")
		if c.Status != gates.StatusFail {
			t.Fatalf("wins_vs_champion = %q, want FAIL", c.Status)
		}
		if !strings.Contains(c.NodeMessage, "on fewer fixture cases") {
			t.Fatalf("node message does not quote the ordering rule: %q", c.NodeMessage)
		}
	})
}

func findCheck(t *testing.T, rep gates.Report, id string) gates.Check {
	t.Helper()
	for _, s := range rep.Stages {
		for _, c := range s.Checks {
			if c.ID == id {
				return c
			}
		}
	}
	t.Fatalf("report has no check %q", id)
	return gates.Check{}
}

func TestSelfMatchFloorProducesTheNodeMessage(t *testing.T) {
	// A ground truth the module cannot self-match: the fixture scores a
	// common-prefix ratio, so a self-match is always 1. Use the out-of-range
	// mode instead to force a low clamped value... simplest is a case whose
	// question triggers NaN, which clamps to 0.
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "nan", Question: testmod.ModeNaN, GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zzzz"},
	}}
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), set, gates.Options{})
	if err != nil {
		t.Fatal(err)
	}
	c := findCheck(t, rep, "worst_self_match")
	if c.Status != gates.StatusFail {
		t.Fatalf("worst_self_match = %q, want FAIL", c.Status)
	}
	if !strings.Contains(c.NodeMessage, "below the required floor 0.75") {
		t.Fatalf("node message does not quote the floor: %q", c.NodeMessage)
	}
}

func TestBlankAnswerGateNamesTheFailingForm(t *testing.T) {
	// The fixture module returns 0 for every blank form, so this must pass;
	// the point of the test is that the check runs many forms, not one.
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), prefixSet(), gates.Options{})
	if err != nil {
		t.Fatal(err)
	}
	c := findCheck(t, rep, "blank_zero")
	if c.Status != gates.StatusPass {
		t.Fatalf("blank_zero = %q (%s)", c.Status, c.Detail)
	}
	if !strings.Contains(c.Observed, "/10") && !strings.Contains(c.Observed, "whitespace forms") {
		t.Fatalf("blank_zero observed = %q, expected a per-form count", c.Observed)
	}
	if inv := findCheck(t, rep, "invisible_zero"); inv.Status != gates.StatusPass {
		t.Fatalf("invisible_zero = %q (%s)", inv.Status, inv.Detail)
	}
}

func TestLoadFailureReportNamesTheClass(t *testing.T) {
	_, err := runner.OpenBytes(context.Background(), "bad.wasm", []byte("not wasm at all"), runner.Config{})
	if err == nil {
		t.Fatal("expected a load error")
	}
	rep := gates.LoadFailureReport("bad.wasm", "TEST", err)
	if rep.Promoted {
		t.Fatal("a module that does not load was promoted")
	}
	c := findCheck(t, rep, "module_load")
	if c.Status != gates.StatusFail {
		t.Fatalf("module_load = %q, want FAIL", c.Status)
	}
	if c.Observed == "" || c.Detail == "" {
		t.Fatalf("module_load did not name a class or a remedy: %+v", c)
	}
	if !strings.Contains(rep.NodeMessage, "module load failed") {
		t.Fatalf("node message = %q", rep.NodeMessage)
	}
}

func TestClassifyLoadError(t *testing.T) {
	cases := map[string]runner.LoadFailure{
		"compile: invalid magic number":                     runner.LoadFailureNotWasm,
		"compile: section custom: malformed custom section": runner.LoadFailureMalformed,
		"instantiate: module[./x_bg.js] not instantiated":   runner.LoadFailureUnresolvedImps,
		"instantiate: module[env] not instantiated":         runner.LoadFailureUnresolvedImps,
	}
	for msg, want := range cases {
		if got := runner.ClassifyLoadError(errors.New(msg)); got != want {
			t.Errorf("ClassifyLoadError(%q) = %q, want %q", msg, got, want)
		}
		if runner.ClassifyLoadError(errors.New(msg)).Remedy() == "" {
			t.Errorf("no remedy for %q", msg)
		}
	}
	if runner.ClassifyLoadError(nil) != runner.LoadFailureNone {
		t.Error("nil error should classify as none")
	}
}

func TestRankAgreementReportsAPerIntentMap(t *testing.T) {
	mod := open(t, runner.Config{})
	champ := open(t, runner.Config{})
	rows := []gates.HistoricalRow{
		{Intent: "ALPHA", Question: "q", GroundTruth: "abcdefgh", Answer: "abcdefgh", Miner: "m1"},
		{Intent: "ALPHA", Question: "q", GroundTruth: "abcdefgh", Answer: "abcd", Miner: "m2"},
		{Intent: "ALPHA", Question: "q", GroundTruth: "abcdefgh", Answer: "zzzz", Miner: "m3"},
		{Intent: "BETA", Question: "q", GroundTruth: "abcdefgh", Answer: "abcdefgh", Miner: "m1"},
		{Intent: "BETA", Question: "q", GroundTruth: "abcdefgh", Answer: "ab", Miner: "m2"},
		{Intent: "BETA", Question: "q", GroundTruth: "abcdefgh", Answer: "zz", Miner: "m3"},
		{Intent: "GAMMA", Question: "q", GroundTruth: "abcdefgh", Answer: "abcd", Miner: "solo"},
	}
	rep, err := gates.Run(context.Background(), mod, prefixSet(), gates.Options{
		Champion:   gates.Champion{Source: "ref", Module: champ, Known: true, Margin: 0, Wins: 0},
		Historical: rows,
	})
	if err != nil {
		t.Fatal(err)
	}
	c := findCheck(t, rep, "rank_agreement")
	// Both modules are the same binary, so every intent correlates perfectly.
	if c.Status != gates.StatusPass {
		t.Fatalf("rank_agreement = %q (%s)", c.Status, c.Detail)
	}
	if !strings.HasPrefix(c.Observed, "map[") {
		t.Fatalf("observed = %q, want the node's map[...] shape", c.Observed)
	}
	for _, want := range []string{"ALPHA:", "BETA:"} {
		if !strings.Contains(c.Observed, want) {
			t.Fatalf("observed = %q, missing %s", c.Observed, want)
		}
	}
	byIntent := map[string]gates.IntentAgreement{}
	for _, ia := range rep.Metrics.Agreement {
		byIntent[ia.Intent] = ia
	}
	if g := byIntent["GAMMA"]; g.Skipped == "" {
		t.Fatal("a single-miner intent should be skipped, not correlated")
	}
	if !math.IsNaN(byIntent["GAMMA"].Rho) {
		t.Fatal("a skipped intent should have no coefficient")
	}
	if rep.Metrics.HistoricalRowsEvaluated != 6 {
		t.Fatalf("historical_rows_evaluated = %d, want 6", rep.Metrics.HistoricalRowsEvaluated)
	}
}

func TestRankAgreementSkippedWithoutAReference(t *testing.T) {
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), prefixSet(), gates.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if c := findCheck(t, rep, "rank_agreement"); c.Status != gates.StatusSkip {
		t.Fatalf("rank_agreement = %q, want SKIP with no reference module", c.Status)
	}
}

func TestBudgetCheckFailsWhenExceeded(t *testing.T) {
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), prefixSet(), gates.Options{
		Budget: 1, // 1ns: nothing can fit
	})
	if err != nil {
		t.Fatal(err)
	}
	c := findCheck(t, rep, "time_budget")
	if c.Status != gates.StatusFail {
		t.Fatalf("time_budget = %q, want FAIL", c.Status)
	}
	if !strings.Contains(c.NodeMessage, "exceeded its time budget") {
		t.Fatalf("node message = %q", c.NodeMessage)
	}
	if rep.Promoted {
		t.Fatal("a run over budget was promoted")
	}
}

func TestCompareAppliesTheSameRule(t *testing.T) {
	a := open(t, runner.Config{})
	b := open(t, runner.Config{})
	cmp, err := gates.Compare(context.Background(), a, b, prefixSet(), "TEST")
	if err != nil {
		t.Fatal(err)
	}
	// Identical modules: identical margins, so the separation gate ties and
	// the incumbent keeps the intent.
	if cmp.Promoted {
		t.Fatal("an identical module was promoted over the incumbent")
	}
	approx(t, cmp.Spearman, 1, "spearman between identical modules")
	found := false
	for _, c := range cmp.Checks {
		if c.ID == "margin_vs_champion" && c.Status == gates.StatusTie {
			found = true
		}
	}
	if !found {
		t.Fatal("compare did not report the separation tie")
	}
}

func TestLoadHistorical(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/rows.json"
	body := `[{"question":"q","ground_truth":"gt","answer":"a","miner":"m1"},
	          {"intent":"OTHER","question":"q2","ground_truth":"gt2","answer":"b","miner":"m2"}]`
	if err := writeTemp(path, body); err != nil {
		t.Fatal(err)
	}
	rows, err := gates.LoadHistorical(path, "FALLBACK")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0].Intent != "FALLBACK" {
		t.Fatalf("row 0 intent = %q, want the fallback", rows[0].Intent)
	}
	if rows[1].Intent != "OTHER" {
		t.Fatalf("row 1 intent = %q, want OTHER", rows[1].Intent)
	}
	groups := gates.GroupByIntent(rows)
	if len(groups) != 2 {
		t.Fatalf("GroupByIntent produced %d groups, want 2", len(groups))
	}
	if gates.DistinctMiners(rows) != 2 {
		t.Fatal("DistinctMiners miscounted")
	}
}

// writeTemp is a small helper for the historical-rows test.
func writeTemp(path, body string) error {
	return os.WriteFile(path, []byte(body), 0o600)
}

func TestJSONEncodesUnmeasurableStatisticsAsNull(t *testing.T) {
	// A module that traps on every case leaves every aggregate NaN, which
	// encoding/json refuses outright unless the marshallers handle it.
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "trap", Question: testmod.ModeTrap, GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zz"},
	}}
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), set, gates.Options{})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("report is not JSON-encodable: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	metrics := decoded["metrics"].(map[string]any)
	for _, key := range []string{"worst_self_match", "score_stddev", "candidate_margin", "spearman"} {
		if metrics[key] != nil {
			t.Errorf("metrics.%s = %v, want null when unmeasurable", key, metrics[key])
		}
	}
	// A measured statistic must still encode as a number.
	ok, err := gates.Run(context.Background(), open(t, runner.Config{}), prefixSet(), gates.Options{})
	if err != nil {
		t.Fatal(err)
	}
	body, err = json.Marshal(ok)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if got := decoded["metrics"].(map[string]any)["worst_self_match"]; got != 1.0 {
		t.Fatalf("worst_self_match = %v, want 1", got)
	}
}

func TestComparisonJSONEncodes(t *testing.T) {
	a := open(t, runner.Config{})
	b := open(t, runner.Config{})
	cmp, err := gates.Compare(context.Background(), a, b, prefixSet(), "TEST")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := json.Marshal(cmp); err != nil {
		t.Fatalf("comparison is not JSON-encodable: %v", err)
	}
}

// TestUnscorableModuleIsVoidNotRejected keeps the harness from accusing a
// module it never managed to score. A run in which every case outran its
// deadline has no verdict; calling it a rejection would be a claim the
// evidence does not support.
func TestUnscorableModuleIsVoidNotRejected(t *testing.T) {
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "hang", Question: testmod.ModeHang, GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zz"},
	}}
	mod := open(t, runner.Config{Timeout: 100 * time.Millisecond})
	rep, err := gates.Run(context.Background(), mod, set, gates.Options{Intent: "T"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Measurable {
		t.Fatal("report claims to be measurable")
	}
	if rep.Promoted {
		t.Fatal("an unscorable module was promoted")
	}
	if !strings.HasPrefix(rep.Verdict, "VOID") {
		t.Fatalf("verdict = %q, want a VOID verdict rather than a rejection", rep.Verdict)
	}
	// A timeout on the blank probe is a measurement failure, not a gate
	// violation, so it must not be reported as one.
	c := findCheck(t, rep, "blank_zero")
	if c.Status == gates.StatusFail {
		t.Fatalf("blank_zero reported FAIL on a module that merely timed out: %s", c.Detail)
	}
	if c.Status != gates.StatusWarn {
		t.Fatalf("blank_zero = %q, want WARN for an unmeasured probe", c.Status)
	}
	if c.NodeMessage != "" {
		t.Fatalf("an unmeasured probe produced a rejection message: %q", c.NodeMessage)
	}
}

// TestBlankViolationIsReconfirmed proves a reported blank-gate violation is
// taken twice, the second time on a guaranteed-fresh instance.
func TestBlankViolationIsReconfirmed(t *testing.T) {
	// ModeOutOfRange makes the fixture return 2.5 for any non-empty answer,
	// including whitespace, so the blank gate genuinely fails here.
	set := fixtures.Set{Intent: "T", Cases: []fixtures.Case{
		{ID: "bad", Question: testmod.ModeOutOfRange, GroundTruth: "abcd", GoodAnswer: "abcd", BadAnswer: "zz"},
	}}
	rep, err := gates.Run(context.Background(), open(t, runner.Config{}), set, gates.Options{})
	if err != nil {
		t.Fatal(err)
	}
	c := findCheck(t, rep, "blank_zero")
	if c.Status != gates.StatusFail {
		t.Fatalf("blank_zero = %q, want FAIL", c.Status)
	}
	if !strings.Contains(c.Detail, "re-confirmed on a fresh instance") {
		t.Fatalf("detail does not record the re-confirmation: %q", c.Detail)
	}
	// The empty answer short-circuits to 0 in the fixture, so it must not be
	// among the failures.
	if strings.Contains(c.Detail, "empty:") {
		t.Fatalf("the empty form was wrongly reported as failing: %q", c.Detail)
	}
}

// ScoreIsolated must agree with Score and must not disturb the shared module.
func TestScoreIsolatedMatchesScore(t *testing.T) {
	for _, reuse := range []bool{false, true} {
		mod := open(t, runner.Config{ReuseInstance: reuse})
		a, err := mod.Score(context.Background(), "q", "abcdefgh", "abcd")
		if err != nil {
			t.Fatal(err)
		}
		b, err := mod.ScoreIsolated(context.Background(), "q", "abcdefgh", "abcd")
		if err != nil {
			t.Fatal(err)
		}
		if a.Raw != b.Raw {
			t.Fatalf("reuse=%v: Score %v != ScoreIsolated %v", reuse, a.Raw, b.Raw)
		}
		c, err := mod.Score(context.Background(), "q", "abcdefgh", "abcd")
		if err != nil || c.Raw != a.Raw {
			t.Fatalf("reuse=%v: the shared module was disturbed: %v %v", reuse, c.Raw, err)
		}
	}
}
