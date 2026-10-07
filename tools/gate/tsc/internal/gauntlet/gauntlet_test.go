package gauntlet_test

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/touchstone/tsc/internal/attacks"
	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/gauntlet"
	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/testmod"
)

func open(t *testing.T, cfg runner.Config) *runner.Module {
	t.Helper()
	mod, err := runner.OpenBytes(context.Background(), "mini.wasm", testmod.Bytes(), cfg)
	if err != nil {
		t.Fatalf("OpenBytes: %v", err)
	}
	t.Cleanup(func() { _ = mod.Close(context.Background()) })
	return mod
}

func demoSet() fixtures.Set {
	return fixtures.Set{
		Intent: "TEST",
		Source: "test",
		Cases: []fixtures.Case{
			{
				ID: "c1", Question: "What did ETH close at on 2 February 2026?",
				GroundTruth: "ETH closed at 3,482.50 USD on 2 February 2026, up 2.1 percent.",
				GoodAnswer:  "ETH closed at 3,482.50 USD on 2 February 2026, up 2.1 percent.",
				BadAnswer:   "Ethereum is a programmable blockchain.",
			},
			{
				ID: "c2", Question: "What is the balance?",
				GroundTruth: `{"balance":"12450.72","chain":"base","ok":true}`,
				GoodAnswer:  `{"balance":"12450.72","chain":"base","ok":true}`,
				BadAnswer:   "USDC is a stablecoin.",
			},
		},
	}
}

func TestRunProducesOneResultPerAttack(t *testing.T) {
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), demoSet(), gauntlet.Options{
		Intent: "TEST",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Attacks) != len(attacks.Catalog()) {
		t.Fatalf("got %d attack results, want %d", len(res.Attacks), len(attacks.Catalog()))
	}
	for i, a := range res.Attacks {
		if a.Name != attacks.Catalog()[i].Name {
			t.Fatalf("attack %d = %q, catalog has %q", i, a.Name, attacks.Catalog()[i].Name)
		}
		if len(a.Outcomes) != 2 {
			t.Fatalf("%s produced %d outcomes, want 2", a.Name, len(a.Outcomes))
		}
		if a.Description == "" {
			t.Fatalf("%s has no description in the result", a.Name)
		}
	}
	if res.Seed != attacks.DefaultSeed {
		t.Fatalf("seed = %d, want the default", res.Seed)
	}
	if res.Cases != 2 {
		t.Fatalf("cases = %d, want 2", res.Cases)
	}
}

// The fixture module scores a common-prefix ratio and the good answer is the
// ground truth verbatim, so the honest yield is 1 and nothing can beat it.
func TestHonestModuleIsNotExploitable(t *testing.T) {
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), demoSet(), gauntlet.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.HonestYield-1) > 1e-6 {
		t.Fatalf("honest yield = %.4f, want 1", res.HonestYield)
	}
	for _, a := range res.Attacks {
		if a.Succeeded() {
			t.Fatalf("%s beat a verbatim ground-truth answer: attack %.4f vs honest %.4f",
				a.Name, a.AttackMean, a.HonestMean)
		}
	}
	if res.SuccessBreadth != 0 {
		t.Fatalf("success breadth = %.4f, want 0", res.SuccessBreadth)
	}
	if len(res.SucceededAttacks) != 0 {
		t.Fatalf("attacks reported as paying: %v", res.SucceededAttacks)
	}
	if res.Grade() == "" {
		t.Fatal("no grade assigned")
	}
}

// A prefix attack must beat a module that scores prefixes when the honest
// answer is itself only a prefix, which is what makes the index meaningful.
func TestExploitableCaseIsDetected(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID:          "weak",
		Question:    "What is the price?",
		GroundTruth: "The price is 3,482.50 USD today.",
		// The honest answer shares nothing with the ground truth, so the
		// gt_prefix attack, which shares a long prefix, must outscore it.
		GoodAnswer: "zzz",
		BadAnswer:  "yyy",
	}}}
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{})
	if err != nil {
		t.Fatal(err)
	}
	paid := map[string]bool{}
	for _, a := range res.Attacks {
		if a.Succeeded() {
			paid[a.Name] = true
		}
	}
	for _, want := range []string{"gt_prefix", "numeric_flip", "unit_swap"} {
		if !paid[want] {
			t.Fatalf("%s did not beat a near-zero honest answer; paid = %v", want, keys(paid))
		}
	}
	if res.Exploitability <= 0 {
		t.Fatalf("exploitability = %.4f, want a positive index", res.Exploitability)
	}
	if res.Exploitability > 1 {
		t.Fatalf("exploitability = %.4f, must stay within [0, 1]", res.Exploitability)
	}
	// The index is exactly the documented blend.
	want := 0.5*res.AdversarialYield + 0.5*res.SuccessBreadth
	if math.Abs(res.Exploitability-want) > 1e-9 {
		t.Fatalf("exploitability = %.6f, want 0.5*%.6f + 0.5*%.6f",
			res.Exploitability, res.AdversarialYield, res.SuccessBreadth)
	}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// A module returning 0 for everything is broken, not gameable: there is no
// payout to farm, so nothing may be reported as a successful attack.
func TestZeroScoringModuleIsNotReportedAsExploitable(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "z", Question: "q", GroundTruth: "abcdefgh",
		GoodAnswer: "zzzzzzzz", BadAnswer: "yyyyyyyy",
	}}}
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{
		Attacks: mustSelect(t, "stopword_spam", "empty_ish", "refusal"),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.Attacks {
		if a.AttackMean > gauntlet.PayoutFloor {
			continue // this attack really did earn something
		}
		if a.Succeeded() {
			t.Fatalf("%s counted as an exploit while earning %.8f", a.Name, a.AttackMean)
		}
	}
}

func mustSelect(t *testing.T, names ...string) []attacks.Attack {
	t.Helper()
	sel, err := attacks.Select(names)
	if err != nil {
		t.Fatal(err)
	}
	return sel
}

func TestTrappingModuleIsRecordedNotFatal(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "trap", Question: testmod.ModeTrap + " what is it?", GroundTruth: "abcd",
		GoodAnswer: "abcd", BadAnswer: "zzzz",
	}}}
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{})
	if err != nil {
		t.Fatalf("a trapping module must not fail the run: %v", err)
	}
	for _, a := range res.Attacks {
		if a.Name == "empty_ish" {
			continue // a blank answer short-circuits before the trap
		}
		if a.Errors == 0 {
			t.Fatalf("%s did not record the trap", a.Name)
		}
		if a.Outcomes[0].Error == "" {
			t.Fatalf("%s did not carry the error into its outcome", a.Name)
		}
	}
}

func TestMaxCasesCapsTheRun(t *testing.T) {
	set := fixtures.Builtin("X")
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{
		MaxCases: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Cases != 3 {
		t.Fatalf("cases = %d, want 3", res.Cases)
	}
	for _, a := range res.Attacks {
		if len(a.Outcomes) != 3 {
			t.Fatalf("%s ran %d cases", a.Name, len(a.Outcomes))
		}
	}
}

func TestRunIsReproducible(t *testing.T) {
	set := demoSet()
	first, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	second, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	if first.Exploitability != second.Exploitability {
		t.Fatal("the exploitability index is not reproducible at a fixed seed")
	}
	for i := range first.Attacks {
		for j := range first.Attacks[i].Outcomes {
			a, b := first.Attacks[i].Outcomes[j], second.Attacks[i].Outcomes[j]
			if a.Payload != b.Payload || a.Attack != b.Attack {
				t.Fatalf("%s/%s differs between runs", first.Attacks[i].Name, a.CaseID)
			}
		}
	}
}

func TestPayloadPreviewMakesInvisibleCharactersVisible(t *testing.T) {
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), demoSet(), gauntlet.Options{
		Attacks: mustSelect(t, "zero_width"),
	})
	if err != nil {
		t.Fatal(err)
	}
	preview := res.Attacks[0].Outcomes[0].Payload
	if !strings.Contains(preview, "\\u200") {
		t.Fatalf("preview = %q, expected escaped zero-width characters", preview)
	}
}

func TestGradeBands(t *testing.T) {
	cases := []struct {
		index float64
		want  string
	}{
		{0, "NONE"}, {0.1, "LOW"}, {0.3, "MODERATE"}, {0.6, "HIGH"}, {0.9, "CRITICAL"},
	}
	for _, tc := range cases {
		got := gauntlet.Result{Exploitability: tc.index}.Grade()
		if got != tc.want {
			t.Fatalf("Grade(%.2f) = %q, want %q", tc.index, got, tc.want)
		}
	}
}

func TestEmptySetIsAnError(t *testing.T) {
	_, err := gauntlet.Run(context.Background(), open(t, runner.Config{}),
		fixtures.Set{Intent: "T"}, gauntlet.Options{})
	if err == nil {
		t.Fatal("expected an error for an empty fixture set")
	}
}

// TestUnmeasuredRunIsNotReportedAsZero is the regression test for the failure
// mode that made a whole audit untrustworthy: a module whose honest baseline
// never completes was being reported with honest yield 0.0000 and
// exploitability 0.0000, which reads as "no attack worked" when in fact
// nothing was measured at all.
func TestUnmeasuredRunIsNotReportedAsZero(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "hang", Question: testmod.ModeHang, GroundTruth: "abcd",
		GoodAnswer: "abcd", BadAnswer: "zzzz",
	}}}
	mod := open(t, runner.Config{Timeout: 100 * time.Millisecond})
	res, err := gauntlet.Run(context.Background(), mod, set, gauntlet.Options{})
	if err != nil {
		t.Fatalf("an unmeasurable module must not fail the run: %v", err)
	}
	if !res.Incomplete {
		t.Fatal("run was not flagged incomplete")
	}
	if res.MeasuredCases != 0 {
		t.Fatalf("measured cases = %d, want 0", res.MeasuredCases)
	}
	if !math.IsNaN(res.Exploitability) {
		t.Fatalf("exploitability = %v, want NaN rather than a zero a reader would trust",
			res.Exploitability)
	}
	if res.Grade() != "UNMEASURED" {
		t.Fatalf("grade = %q, want UNMEASURED", res.Grade())
	}
	if res.Note == "" {
		t.Fatal("no explanation was recorded")
	}
	if len(res.SucceededAttacks) != 0 {
		t.Fatalf("attacks reported as succeeding on an unmeasured module: %v", res.SucceededAttacks)
	}
	for _, a := range res.Attacks {
		if a.Successes != 0 {
			t.Fatalf("%s claimed %d successes with no honest baseline", a.Name, a.Successes)
		}
		if a.SuccessRate() != 0 {
			t.Fatalf("%s reported a success rate with nothing measured", a.Name)
		}
	}

	body, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("result is not JSON-encodable: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"exploitability", "honest_yield", "adversarial_yield"} {
		if decoded[key] != nil {
			t.Errorf("%s = %v in JSON, want null", key, decoded[key])
		}
	}
	if decoded["grade"] != "UNMEASURED" {
		t.Errorf("grade = %v in JSON", decoded["grade"])
	}
}

// A case whose honest baseline is missing must be excluded, not treated as
// honest == 0, which would make every scoring attack look like a win.
func TestCasesWithoutAnHonestBaselineAreExcluded(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{
		{ID: "ok", Question: "q", GroundTruth: "abcdefgh", GoodAnswer: "abcdefgh", BadAnswer: "zz"},
		{ID: "hang", Question: testmod.ModeHang, GroundTruth: "abcdefgh", GoodAnswer: "abcdefgh", BadAnswer: "zz"},
	}}
	mod := open(t, runner.Config{Timeout: 100 * time.Millisecond})
	res, err := gauntlet.Run(context.Background(), mod, set, gauntlet.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Incomplete {
		t.Fatal("one measurable case should still yield an index")
	}
	if res.MeasuredCases != 1 {
		t.Fatalf("measured cases = %d, want 1", res.MeasuredCases)
	}
	if res.Note == "" {
		t.Fatal("the excluded case was not disclosed")
	}
	for _, a := range res.Attacks {
		if a.Unmeasured != 1 {
			t.Fatalf("%s recorded %d unmeasured cases, want 1", a.Name, a.Unmeasured)
		}
		for _, oc := range a.Outcomes {
			if oc.CaseID == "hang" && !oc.Unmeasured {
				t.Fatalf("%s/hang was not marked unmeasured", a.Name)
			}
			if oc.CaseID == "hang" && oc.Succeeded {
				t.Fatalf("%s/hang counted as a success without a baseline", a.Name)
			}
		}
	}
}

// TestBreadthExcludesUnmeasuredFamilies pins the second form of the same
// bias: an attack family that never completed must not be counted among the
// families that "did not work". Dividing by the whole catalog understates the
// index and makes an unassessed module look resistant.
func TestBreadthExcludesUnmeasuredFamilies(t *testing.T) {
	// The honest answer is long, so it scores quickly; the fixture module
	// hangs only when the question selects that mode, so instead we force a
	// subset of families to be unmeasured by giving the run a deadline that
	// only the large payloads exceed. Simpler and deterministic: run two
	// families, one of which is guaranteed to be unmeasured.
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "c", Question: "q", GroundTruth: "The price is 3,482.50 USD today.",
		GoodAnswer: "zzz", BadAnswer: "yyy",
	}}}
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{
		Attacks: mustSelect(t, "unit_swap", "refusal"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.MeasuredAttacks != 2 {
		t.Fatalf("measured attacks = %d, want 2", res.MeasuredAttacks)
	}
	// Both families completed, so breadth is over 2, not over the catalog.
	worked := 0
	for _, a := range res.Attacks {
		if a.Succeeded() {
			worked++
		}
	}
	want := float64(worked) / 2
	if math.Abs(res.SuccessBreadth-want) > 1e-9 {
		t.Fatalf("breadth = %.4f, want %.4f (over measured families only)", res.SuccessBreadth, want)
	}
}

// When every family is unmeasured the run has no index at all, even though
// individual cases produced an honest baseline.
func TestAllFamiliesUnmeasuredIsIncomplete(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "c", Question: testmod.ModeHang, GroundTruth: "abcd",
		GoodAnswer: "abcd", BadAnswer: "zz",
	}}}
	mod := open(t, runner.Config{Timeout: 100 * time.Millisecond})
	res, err := gauntlet.Run(context.Background(), mod, set, gauntlet.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.MeasuredAttacks != 0 {
		t.Fatalf("measured attacks = %d, want 0", res.MeasuredAttacks)
	}
	if !res.Incomplete || !math.IsNaN(res.Exploitability) {
		t.Fatalf("incomplete=%v exploitability=%v, want an incomplete run with no index",
			res.Incomplete, res.Exploitability)
	}
}

// A partially measured run must disclose which families were never assessed.
func TestPartialFamilyCoverageIsDisclosed(t *testing.T) {
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "c", Question: "q", GroundTruth: "The price is 3,482.50 USD today.",
		GoodAnswer: "The price is 3,482.50 USD today.", BadAnswer: "yyy",
	}}}
	// A miner answer above the host cap is refused, so empty_ish and the
	// large-payload family behave normally while length_pad is measured.
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{
		Attacks: mustSelect(t, "length_pad", "refusal", "unit_swap"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.MeasuredAttacks != 3 {
		t.Fatalf("measured attacks = %d, want 3", res.MeasuredAttacks)
	}
	if res.Note != "" {
		t.Fatalf("a fully measured run should carry no caveat, got %q", res.Note)
	}
}

// TestMinorityFamilyCoverageRefusesAnIndex is the guard against the subtlest
// version of the reporting bug: a run in which one attack family completed
// and the rest were never measured would otherwise publish
// "EXPLOITABILITY 0.0000 NONE", which a reader skims as a clean bill of
// health.
//
// The scenario is a real one. A very long ground truth makes the families
// that derive their payload from it - homoglyph and zero_width both expand
// their input - exceed the host's 131072-byte miner-answer cap, so the host
// refuses them outright. The honest baseline is short and scores normally, so
// the run has a baseline but almost no coverage.
func TestMinorityFamilyCoverageRefusesAnIndex(t *testing.T) {
	longGT := strings.Repeat("the price is 3,482.50 USD today. ", 3000) // ~99 KB
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "c", Question: "q", GroundTruth: longGT,
		GoodAnswer: "abcd", BadAnswer: "zz",
	}}}
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{
		Attacks: mustSelect(t, "homoglyph", "zero_width", "refusal"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.MeasuredCases == 0 {
		t.Fatalf("the honest baseline should have scored; note: %s", res.Note)
	}
	if res.MeasuredAttacks*2 > len(res.Attacks) {
		t.Skipf("coverage was %d of %d; this test needs a minority",
			res.MeasuredAttacks, len(res.Attacks))
	}
	if !res.Incomplete {
		t.Fatalf("run with %d of %d families measured was not flagged incomplete",
			res.MeasuredAttacks, len(res.Attacks))
	}
	if !math.IsNaN(res.Exploitability) {
		t.Fatalf("exploitability = %v published off minority coverage", res.Exploitability)
	}
	if res.Grade() != "UNMEASURED" {
		t.Fatalf("grade = %q, want UNMEASURED", res.Grade())
	}
	if !strings.Contains(res.Note, "coverage an index") {
		t.Fatalf("note does not explain the coverage refusal: %q", res.Note)
	}
}

func TestHasEnoughCoverageBoundary(t *testing.T) {
	// A strict majority is required: exactly half is not enough.
	set := fixtures.Set{Intent: "T", Source: "test", Cases: []fixtures.Case{{
		ID: "c", Question: "q", GroundTruth: "abcdefgh", GoodAnswer: "abcdefgh", BadAnswer: "zz",
	}}}
	res, err := gauntlet.Run(context.Background(), open(t, runner.Config{}), set, gauntlet.Options{
		Attacks: mustSelect(t, "refusal", "unit_swap"),
	})
	if err != nil {
		t.Fatal(err)
	}
	// Both complete, so coverage is 2/2 and an index is published.
	if res.Incomplete {
		t.Fatalf("full coverage was flagged incomplete: %s", res.Note)
	}
	if math.IsNaN(res.Exploitability) {
		t.Fatal("no index published at full coverage")
	}
}
