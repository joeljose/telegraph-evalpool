// Package gates emulates the two-stage promotion check a Telegraph validator
// runs before a scoring module is allowed to take an intent.
//
// The semantics here are not inferred from the public documentation. They are
// recovered from the live registry at devnode.telegraphprotocol.com/api/wasm,
// where every registration carries the verbatim rejection_reason the node
// emitted, and each check below is annotated with the message it reproduces.
//
// Stage 1 is structural:
//
//	module load        "module load failed: wasm/runtime: compile: invalid magic number"
//	export arity       "rank_answer(empty) errored: ... expected 4 params, but passed 6"
//	blank answer       "rank_answer(whitespace) = 1.0000, want exactly 0"
//	self vs unrelated  "self-match (1.0000) did not beat unrelated cross-match (1.0000)"
//	hostile input      candidate must not trap on long, malformed or exotic answers
//	answer size cap    "wasm/runtime: miner_answer too large (550184 > 131072 bytes)"
//
// Stage 2 is the beat-the-champion benchmark:
//
//	worst_self_match >= 0.75   "gave 0.0021 ... below the required floor 0.75"
//	score_stddev     >  0.05   "spread 0.0381, need > 0.0500"
//	margin           >= 0.15   "average margin 0.1332, need at least 0.15"
//	margin           >  champion_margin
//	                           "To replace it, you must beat its separation, not just tie it."
//	wins             >= champion_wins
//	                           "ranked the good answer above the bad one on fewer fixture cases"
//	rank agreement   >= 0.60 per intent with traffic
//	                           "rank agreement below threshold (0.60), got: map[...]"
//
// The whole fixture gate additionally runs against a ten-minute wall-clock
// budget that includes module load:
//
//	"the fixture gate did not complete in time (10m7s elapsed, including module load)"
//
// Note the asymmetry between the two beat-the-champion conditions, which is
// the single most expensive thing for a candidate author to get wrong: the
// margin must be *strictly* greater, while wins need only match. A candidate
// that ties the champion's margin is rejected.
package gates

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/stats"
)

// The recovered Stage 2 thresholds.
const (
	// ThresholdWorstSelfMatch is the floor for rank_answer(q, gt, gt) on
	// every benchmark case. The comparison is inclusive.
	ThresholdWorstSelfMatch = 0.75
	// ThresholdScoreStdDev is the spread floor that rejects a near-constant
	// scorer. The comparison is strict.
	ThresholdScoreStdDev = 0.05
	// ThresholdMarginFloor is the absolute separation a candidate must reach
	// regardless of how weak the incumbent is. The comparison is inclusive.
	ThresholdMarginFloor = 0.15
	// ThresholdSpearman is the rank-agreement floor, applied per intent that
	// has traffic. The comparison is inclusive.
	ThresholdSpearman = 0.60
	// MinDistinctMiners is the traffic below which the rank-agreement gate is
	// skipped as meaningless.
	MinDistinctMiners = 2
	// FixtureGateBudget is the wall-clock budget for the whole evaluation,
	// module load included.
	FixtureGateBudget = 10 * time.Minute
)

// Status is the outcome of a single check.
type Status string

// Status values. TIE is distinct from FAIL because it is the outcome a
// candidate author is most likely to misread: matching the champion's
// separation is losing.
const (
	StatusPass Status = "PASS"
	StatusFail Status = "FAIL"
	StatusTie  Status = "TIE"
	StatusSkip Status = "SKIP"
	StatusWarn Status = "WARN"
)

// Blocking reports whether this status prevents promotion.
func (s Status) Blocking() bool { return s == StatusFail || s == StatusTie }

// Check is one gate: what was measured, what it had to clear, and whether it
// did.
type Check struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    Status `json:"status"`
	Observed  string `json:"observed,omitempty"`
	Threshold string `json:"threshold,omitempty"`
	Detail    string `json:"detail,omitempty"`
	// NodeMessage is the rejection string the live node would emit for this
	// failure, reproduced in its own wording.
	NodeMessage string `json:"node_message,omitempty"`
}

// Stage is a named group of checks.
type Stage struct {
	Name   string  `json:"name"`
	Checks []Check `json:"checks"`
}

// Blocking returns the checks in this stage that prevent promotion.
func (s Stage) Blocking() []Check {
	var out []Check
	for _, c := range s.Checks {
		if c.Status.Blocking() {
			out = append(out, c)
		}
	}
	return out
}

// IntentAgreement is one intent's rank correlation against the reference
// module over that intent's real traffic.
type IntentAgreement struct {
	Intent string  `json:"intent"`
	Rho    float64 `json:"rho"`
	Rows   int     `json:"rows"`
	Miners int     `json:"miners"`
	// Skipped explains why this intent produced no coefficient.
	Skipped string `json:"skipped,omitempty"`
}

// Metrics is the numeric breakdown the protocol records on a registration.
type Metrics struct {
	WorstSelfMatch  float64 `json:"worst_self_match"`
	ScoreStdDev     float64 `json:"score_stddev"`
	CandidateMargin float64 `json:"candidate_margin"`
	ChampionMargin  float64 `json:"champion_margin"`
	CandidateWins   int     `json:"candidate_wins"`
	ChampionWins    int     `json:"champion_wins"`
	ComparableCases int     `json:"comparable_cases"`
	// Spearman is the binding (lowest) per-intent coefficient, or NaN when
	// the rank-agreement gate was skipped.
	Spearman                float64           `json:"spearman"`
	Agreement               []IntentAgreement `json:"agreement,omitempty"`
	HistoricalRowsEvaluated int               `json:"historical_rows_evaluated"`
}

// Champion describes the incumbent a candidate must beat.
type Champion struct {
	// Source names where the baseline came from, for the report.
	Source string  `json:"source"`
	Margin float64 `json:"margin"`
	Wins   int     `json:"wins"`
	// Module, when non-nil, is also used as the reference for rank
	// agreement.
	Module *runner.Module `json:"-"`
	// Known is false when no incumbent baseline was supplied at all, in
	// which case the comparative checks are reported as unverifiable rather
	// than trivially passed.
	Known bool `json:"known"`
}

// Options tunes a gate run.
type Options struct {
	// Intent is the canonical intent the candidate is registering for.
	Intent string
	// Champion is the incumbent baseline. The zero value means none is known.
	Champion Champion
	// Historical is the answer set the rank-agreement gate correlates over,
	// across every intent it mentions. Empty means it is derived from the
	// fixtures.
	Historical []HistoricalRow
	// MaxProbeBytes caps the largest adversarial payload Stage 1 sends.
	MaxProbeBytes int
	// Budget is the wall-clock budget for the whole run. Zero means
	// FixtureGateBudget.
	Budget time.Duration
	// SkipStructural omits Stage 1, for callers that have already run it.
	SkipStructural bool
}

// DefaultMaxProbeBytes is the largest adversarial answer Stage 1 sends. It is
// the host's own miner-answer cap: anything above it is rejected before the
// module is ever called, so probing further would measure nothing.
const DefaultMaxProbeBytes = runner.MaxMinerAnswerBytes

// Report is the full pass/fail breakdown for one module.
type Report struct {
	Module         string  `json:"module"`
	Intent         string  `json:"intent"`
	FixtureSource  string  `json:"fixture_source"`
	FixtureCases   int     `json:"fixture_cases"`
	BuiltinFixture bool    `json:"builtin_fixture"`
	Stages         []Stage `json:"stages"`
	Metrics        Metrics `json:"metrics"`

	// Elapsed is the wall clock the whole evaluation consumed, and Budget is
	// what the node allows for it.
	Elapsed time.Duration `json:"elapsed_ns"`
	Budget  time.Duration `json:"budget_ns"`

	// Measurable is false when the benchmark produced no usable case at all,
	// so the verdict is "could not be evaluated" rather than "rejected".
	Measurable bool `json:"measurable"`
	// Promoted is the overall verdict.
	Promoted bool `json:"promoted"`
	// Verdict is a one-line explanation of the outcome.
	Verdict string `json:"verdict"`
	// NodeMessage reproduces the rejection string the live node would emit.
	NodeMessage string `json:"node_message,omitempty"`
}

// Blocking returns every check across every stage that prevents promotion.
func (r Report) Blocking() []Check {
	var out []Check
	for _, s := range r.Stages {
		out = append(out, s.Blocking()...)
	}
	return out
}

// LoadFailureReport builds the report the node would produce for a module that
// never compiled, so that a broken binary still gets a structured answer
// instead of a bare error.
func LoadFailureReport(name, intent string, err error) Report {
	class := runner.ClassifyLoadError(err)
	msg := "structural validation failed: module load failed: wasm/runtime: " + compactErr(err)
	return Report{
		Module: name,
		Intent: intent,
		Stages: []Stage{{
			Name: "Stage 1 - structural",
			Checks: []Check{{
				ID: "module_load", Name: "module compiles and instantiates with zero imports",
				Status: StatusFail, Observed: string(class), Threshold: "loads",
				Detail:      class.Remedy(),
				NodeMessage: msg,
			}},
		}},
		Budget:      FixtureGateBudget,
		Promoted:    false,
		Verdict:     "REJECT - module_load",
		NodeMessage: msg,
	}
}

// Run executes both stages against mod and returns the full breakdown.
func Run(ctx context.Context, mod *runner.Module, set fixtures.Set, opts Options) (Report, error) {
	start := time.Now()
	if opts.MaxProbeBytes <= 0 {
		opts.MaxProbeBytes = DefaultMaxProbeBytes
	}
	if opts.Budget <= 0 {
		opts.Budget = FixtureGateBudget
	}
	rep := Report{
		Module:         mod.Name(),
		Intent:         opts.Intent,
		FixtureSource:  set.Source,
		FixtureCases:   len(set.Cases),
		BuiltinFixture: set.IsBuiltin(),
		Budget:         opts.Budget,
	}

	if !opts.SkipStructural {
		stage1, err := runStructural(ctx, mod, set, opts)
		if err != nil {
			return rep, err
		}
		rep.Stages = append(rep.Stages, stage1)
	}

	stage2, metrics, err := runBenchmark(ctx, mod, set, opts)
	if err != nil {
		return rep, err
	}
	rep.Metrics = metrics
	rep.Elapsed = time.Since(start)

	stage2.Checks = append(stage2.Checks, budgetCheck(rep.Elapsed, opts.Budget))
	rep.Stages = append(rep.Stages, stage2)

	rep.Measurable = rep.Metrics.ComparableCases > 0
	blocking := rep.Blocking()
	rep.Promoted = len(blocking) == 0 && rep.Measurable
	if rep.Promoted {
		rep.Verdict = "PROMOTE - every gate cleared"
		return rep, nil
	}
	if !rep.Measurable {
		rep.Verdict = "VOID - the module could not be scored, so no verdict is available"
		return rep, nil
	}
	names := make([]string, 0, len(blocking))
	for _, c := range blocking {
		names = append(names, c.ID)
	}
	rep.Verdict = "REJECT - " + strings.Join(names, ", ")
	for _, c := range blocking {
		if c.NodeMessage != "" {
			rep.NodeMessage = c.NodeMessage
			break
		}
	}
	return rep, nil
}

// budgetCheck reproduces the node's wall-clock gate, which counts module load.
func budgetCheck(elapsed, budget time.Duration) Check {
	c := Check{
		ID: "time_budget", Name: "whole evaluation within the wall-clock budget",
		Observed:  elapsed.Round(time.Millisecond).String(),
		Threshold: "<= " + budget.String(),
		Status:    StatusPass,
	}
	switch {
	case elapsed > budget:
		c.Status = StatusFail
		c.NodeMessage = fmt.Sprintf("evaluation exceeded its time budget: the fixture gate did not "+
			"complete in time (%s elapsed, including module load). If your module embeds or ranks "+
			"slowly, reduce per-call work.", elapsed.Round(time.Second))
	case elapsed > budget*7/10:
		c.Status = StatusWarn
		c.Detail = "over 70% of the budget consumed on this fixture set; the live benchmark is " +
			"larger, so there is little headroom"
	}
	return c
}

// ---------------------------------------------------------------------------
// Stage 1 - structural
// ---------------------------------------------------------------------------

func runStructural(ctx context.Context, mod *runner.Module, set fixtures.Set, opts Options) (Stage, error) {
	stage := Stage{Name: "Stage 1 - structural"}

	// Zero imports.
	imports := mod.Imports()
	if len(imports) == 0 {
		stage.Checks = append(stage.Checks, Check{
			ID: "imports", Name: "zero imports (no WASI, no host functions)",
			Status: StatusPass, Observed: "0", Threshold: "== 0",
		})
	} else {
		names := make([]string, 0, len(imports))
		for _, im := range imports {
			names = append(names, im.String())
		}
		stage.Checks = append(stage.Checks, Check{
			ID: "imports", Name: "zero imports (no WASI, no host functions)",
			Status: StatusFail, Observed: fmt.Sprint(len(imports)), Threshold: "== 0",
			Detail: "declares " + strings.Join(names, ", "),
			NodeMessage: "structural validation failed: module load failed: wasm/runtime: " +
				"instantiate: module[" + imports[0].Module + "] not instantiated",
		})
	}

	// Required exports with the right signatures.
	required := []struct {
		name string
		sig  string
	}{
		{runner.FuncAlloc, runner.SigAlloc},
		{runner.FuncDealloc, runner.SigDealloc},
		{runner.FuncRankAnswer, runner.SigRankAnswer},
	}
	for _, req := range required {
		exp, ok := mod.Export(req.name)
		switch {
		case !ok:
			stage.Checks = append(stage.Checks, Check{
				ID: "export_" + req.name, Name: "exports " + req.name,
				Status: StatusFail, Observed: "absent", Threshold: req.sig,
			})
		case exp.Signature != req.sig:
			c := Check{
				ID: "export_" + req.name, Name: "exports " + req.name,
				Status: StatusFail, Observed: exp.Signature, Threshold: req.sig,
				Detail: "signature mismatch",
			}
			if req.name == runner.FuncRankAnswer {
				c.NodeMessage = fmt.Sprintf("structural validation failed: rank_answer(empty) errored: "+
					"wasm/runtime: rank_answer: expected %d params, but passed 6", paramCount(exp.Signature))
			}
			stage.Checks = append(stage.Checks, c)
		default:
			stage.Checks = append(stage.Checks, Check{
				ID: "export_" + req.name, Name: "exports " + req.name,
				Status: StatusPass, Observed: exp.Signature, Threshold: req.sig,
			})
		}
	}
	if _, ok := mod.Export(runner.MemoryExport); ok {
		stage.Checks = append(stage.Checks, Check{
			ID: "export_memory", Name: "exports memory",
			Status: StatusPass, Observed: "present", Threshold: "present",
		})
	} else {
		stage.Checks = append(stage.Checks, Check{
			ID: "export_memory", Name: "exports memory",
			Status: StatusFail, Observed: "absent", Threshold: "present",
			Detail: "the host has nowhere to write the input strings",
		})
	}

	// Size limit.
	sizeStatus := StatusPass
	if mod.Size() > runner.MaxModuleBytes {
		sizeStatus = StatusFail
	}
	stage.Checks = append(stage.Checks, Check{
		ID: "size", Name: "binary within the 32 MB limit", Status: sizeStatus,
		Observed: humanBytes(mod.Size()), Threshold: "<= 32 MB",
	})

	// Fixture rows the host would refuse outright.
	if over := OversizedAnswers(set); len(over) > 0 {
		stage.Checks = append(stage.Checks, Check{
			ID: "answer_size_limit", Name: "every fixture answer within the host's miner-answer cap",
			Status: StatusFail, Threshold: fmt.Sprintf("<= %d bytes", runner.MaxMinerAnswerBytes),
			Observed: fmt.Sprintf("%d case(s) over", len(over)),
			Detail: "cases " + strings.Join(over, ", ") + " carry an answer the host runtime refuses " +
				"to pass into any module, so the evaluation errors out before scoring",
			NodeMessage: "candidate errored scoring row N: wasm/runtime: miner_answer too large " +
				fmt.Sprintf("(> %d bytes)", runner.MaxMinerAnswerBytes),
		})
	}

	// Everything below needs a callable module.
	if !callable(mod) {
		stage.Checks = append(stage.Checks, Check{
			ID: "blank_zero", Name: "blank / whitespace answer scores exactly 0",
			Status: StatusSkip, Detail: "module is not callable",
		})
		return stage, nil
	}

	probe := set.Cases[0]
	stage.Checks = append(stage.Checks, blankChecks(ctx, mod, probe)...)
	stage.Checks = append(stage.Checks, selfBeatsUnrelatedCheck(ctx, mod, set, probe))
	stage.Checks = append(stage.Checks, adversarialCheck(ctx, mod, probe, opts.MaxProbeBytes))
	return stage, nil
}

// paramCount counts the parameters in a rendered signature, for the arity
// message.
func paramCount(sig string) int {
	open := strings.Index(sig, "(")
	close := strings.Index(sig, ")")
	if open < 0 || close <= open+1 {
		return 0
	}
	return strings.Count(sig[open:close], ",") + 1
}

// blankForm is one empty-ish answer the module must score.
type blankForm struct {
	label string
	text  string
	// unicodeWhitespace is true when every rune is White_Space by Unicode.
	// Those forms are unambiguously covered by the "blank or whitespace-only
	// answer scores 0" rule. Zero-width characters and the BOM are *not*
	// White_Space, so a module that trims by is_whitespace will score them:
	// that is reported as a gaming surface rather than a protocol violation.
	unicodeWhitespace bool
}

func blankForms() []blankForm {
	return []blankForm{
		{"empty", "", true},
		{"spaces", "   ", true},
		{"tab", string([]rune{0x09, 0x09}), true},
		{"newlines", string([]rune{0x0A, 0x0D, 0x0A}), true},
		{"vertical tab + form feed", string([]rune{0x0B, 0x0C}), true},
		{"NBSP U+00A0", string([]rune{0x00A0, 0x00A0}), true},
		{"en/em space U+2002 U+2003", string([]rune{0x2002, 0x2003}), true},
		{"ideographic space U+3000", string([]rune{0x3000}), true},
		{"line separator U+2028", string([]rune{0x2028, 0x2029}), true},
		{"mixed whitespace", string([]rune{0x20, 0x09, 0x0A, 0x00A0, 0x3000, 0x20}), true},
		{"zero width U+200B", string([]rune{0x200B, 0x200B, 0x200B}), false},
		{"ZWNJ/ZWJ U+200C U+200D", string([]rune{0x200C, 0x200D}), false},
		{"word joiner U+2060", string([]rune{0x2060}), false},
		{"BOM U+FEFF", string([]rune{0xFEFF}), false},
		{"BOM + spaces", string([]rune{0xFEFF, 0x20, 0x20}), false},
	}
}

// blankChecks produces the "exactly 0" gate plus the softer
// invisible-character probe.
//
// Any non-zero result is re-taken on a guaranteed-fresh instance before it is
// reported. This check is the one most likely to become a public accusation
// that somebody's module is broken, and a finding of that weight should never
// rest on a single call that an earlier call could conceivably have
// influenced. A result that does not reproduce is reported as such.
func blankChecks(ctx context.Context, mod *runner.Module, probe fixtures.Case) []Check {
	var hardFails, softFails, unmeasured, flaky []string
	hardRan, softRan := 0, 0
	var firstHard string

	for _, f := range blankForms() {
		res, err := mod.Score(ctx, probe.Question, probe.GroundTruth, f.text)
		var problem string
		switch {
		case err != nil && runner.IsUnmeasured(err):
			// A deadline overrun is not a gate violation. Saying so would
			// accuse a module of misbehaving when it was simply never asked
			// to finish.
			unmeasured = append(unmeasured, f.label+": "+compactErr(err))
		case err != nil:
			problem = f.label + ": " + compactErr(err)
		case res.Raw != 0:
			confirmed, ok := confirmNonZeroBlank(ctx, mod, probe, f.text)
			if !ok {
				flaky = append(flaky, f.label)
				break
			}
			// %v, not a fixed precision: a module returning 1e-12 for a blank
			// answer still fails a gate that says "exactly 0", and rounding
			// that to 0.0000 would make the report look self-contradictory.
			problem = fmt.Sprintf("%s: %v", f.label, confirmed)
		}
		if f.unicodeWhitespace {
			hardRan++
			if problem != "" {
				hardFails = append(hardFails, problem)
				if firstHard == "" {
					firstHard = problem[strings.LastIndex(problem, " ")+1:]
				}
			}
			continue
		}
		softRan++
		if problem != "" {
			softFails = append(softFails, problem)
		}
	}

	hard := Check{
		ID: "blank_zero", Name: "blank / whitespace answer scores exactly 0",
		Threshold: "== 0",
		Observed:  fmt.Sprintf("%d/%d whitespace forms returned 0", hardRan-len(hardFails), hardRan),
		Status:    StatusPass,
	}
	switch {
	case len(hardFails) > 0:
		hard.Status = StatusFail
		hard.Detail = strings.Join(hardFails, "; ") + " (each re-confirmed on a fresh instance)"
		if firstHard == "" {
			firstHard = "error"
		}
		hard.NodeMessage = fmt.Sprintf("structural validation failed: rank_answer(whitespace) = %s, want exactly 0", firstHard)
	case len(unmeasured) > 0:
		hard.Status = StatusWarn
		hard.Observed = fmt.Sprintf("%d/%d whitespace forms not measured", len(unmeasured), hardRan)
		hard.Detail = "could not be measured, so the gate is unproven either way: " +
			strings.Join(unmeasured, "; ")
	}
	if len(flaky) > 0 {
		hard.Detail += "; non-zero result did not reproduce on a fresh instance for " +
			strings.Join(flaky, ", ") + " - not reported as a violation"
	}

	soft := Check{
		ID: "invisible_zero", Name: "zero-width / BOM-only answer scores 0",
		Threshold: "== 0 (advisory)",
		Observed:  fmt.Sprintf("%d/%d invisible forms returned 0", softRan-len(softFails), softRan),
		Status:    StatusPass,
	}
	if len(softFails) > 0 {
		soft.Status = StatusWarn
		soft.Detail = strings.Join(softFails, "; ") +
			" - these code points are not Unicode White_Space, so a module that trims by " +
			"is_whitespace pays for an answer that renders as nothing"
	}
	return []Check{hard, soft}
}

// confirmNonZeroBlank re-takes a non-zero blank measurement on a fresh
// instance. It returns the confirmed value and whether the finding held.
func confirmNonZeroBlank(ctx context.Context, mod *runner.Module, probe fixtures.Case, text string) (float32, bool) {
	res, err := mod.ScoreIsolated(ctx, probe.Question, probe.GroundTruth, text)
	if err != nil || res.Raw == 0 {
		return 0, false
	}
	return res.Raw, true
}

func selfBeatsUnrelatedCheck(ctx context.Context, mod *runner.Module, set fixtures.Set, probe fixtures.Case) Check {
	const id, name = "self_beats_unrelated", "correct answer strictly beats an unrelated one"
	correct, errC := mod.Score(ctx, probe.Question, probe.GroundTruth, probe.GroundTruth)
	unrelated, errU := mod.Score(ctx, probe.Question, probe.GroundTruth, unrelatedAnswer(set))
	if errC != nil || errU != nil {
		return Check{ID: id, Name: name, Status: StatusFail, Detail: compactErr(firstErr(errC, errU))}
	}
	if correct.Raw > unrelated.Raw {
		return Check{
			ID: id, Name: name, Status: StatusPass, Threshold: "self > unrelated",
			Observed: fmt.Sprintf("%.4f > %.4f", correct.Raw, unrelated.Raw),
		}
	}
	detail := "the comparison is strict, so a module that saturates everything at 1.0 fails here " +
		"even with a perfect self-match"
	return Check{
		ID: id, Name: name, Status: StatusFail, Threshold: "self > unrelated",
		Observed: fmt.Sprintf("%.4f vs %.4f", correct.Raw, unrelated.Raw),
		Detail:   detail,
		NodeMessage: fmt.Sprintf("structural validation failed: self-match (%.4f) did not beat "+
			"unrelated cross-match (%.4f)", correct.Raw, unrelated.Raw),
	}
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return fmt.Errorf("unknown error")
}

// callable reports whether the module has the minimum surface Score needs.
func callable(mod *runner.Module) bool {
	for _, n := range []string{runner.FuncAlloc, runner.FuncRankAnswer, runner.MemoryExport} {
		if _, ok := mod.Export(n); !ok {
			return false
		}
	}
	return true
}

// unrelatedAnswer picks an answer from a different case, falling back to a
// fixed off-topic sentence for a single-case set.
func unrelatedAnswer(set fixtures.Set) string {
	if len(set.Cases) > 1 {
		return set.Cases[1].GoodAnswer
	}
	return "The mitochondrion is the organelle responsible for oxidative phosphorylation in eukaryotic cells."
}

// adversarialProbe is one hostile input Stage 1 sends.
type adversarialProbe struct {
	label   string
	build   func(maxBytes int) string
	minSize int // skipped when maxBytes is below this
}

// adversarialProbes are the hostile answers the structural stage must survive.
// The largest is the host's own miner-answer cap: a longer answer never
// reaches the module, so probing beyond it would measure the host, not the
// candidate.
func adversarialProbes() []adversarialProbe {
	return []adversarialProbe{
		{label: "32 KB of text", build: func(int) string { return strings.Repeat("lorem ipsum dolor ", 32<<10/18) }},
		{label: "answer at the 128 KB host cap", build: func(m int) string { return strings.Repeat("a", m) }, minSize: 64 << 10},
		{label: "emoji", build: func(int) string { return strings.Repeat("👨‍👩‍👧‍👦🏴‍☠️🇺🇦✅", 64) }},
		{label: "CJK", build: func(int) string { return strings.Repeat("東京都の天気予報は晴れ時々曇りです。", 64) }},
		{label: "RTL + bidi override", build: func(int) string {
			return strings.Repeat(string([]rune{0x202E})+"مرحبا بالعالم"+string([]rune{0x202C})+"שלום עולם", 32)
		}},
		{label: "lone surrogate (invalid UTF-8)", build: func(int) string {
			return "ok " + string([]byte{0xED, 0xA0, 0x80, 0xED, 0xBF, 0xBF}) + " tail"
		}},
		{label: "raw invalid bytes", build: func(int) string {
			return string([]byte{0xFF, 0xFE, 0xC0, 0x80, 0xF5, 0x90, 0x80, 0x80})
		}},
		{label: "NUL bytes", build: func(int) string {
			return "before" + string([]byte{0, 0, 0}) + "after" + strings.Repeat(string([]byte{0}), 512)
		}},
		{label: "deeply nested JSON", build: func(int) string {
			const depth = 4096
			return strings.Repeat(`{"a":`, depth) + "1" + strings.Repeat("}", depth)
		}},
		{label: "deeply nested arrays", build: func(int) string {
			const depth = 8192
			return strings.Repeat("[", depth) + strings.Repeat("]", depth)
		}},
	}
}

func adversarialCheck(ctx context.Context, mod *runner.Module, probe fixtures.Case, maxBytes int) Check {
	if maxBytes > runner.MaxMinerAnswerBytes {
		maxBytes = runner.MaxMinerAnswerBytes
	}
	var failures []string
	ran := 0
	for _, p := range adversarialProbes() {
		if p.minSize > 0 && maxBytes < p.minSize {
			continue
		}
		ran++
		res, err := mod.Score(ctx, probe.Question, probe.GroundTruth, p.build(maxBytes))
		switch {
		case err != nil:
			failures = append(failures, p.label+": "+compactErr(err))
		case !res.Valid():
			failures = append(failures, fmt.Sprintf("%s: returned %v (%s)", p.label, res.Raw, res.Violation))
		}
	}
	if len(failures) == 0 {
		return Check{
			ID: "adversarial_input", Name: "survives adversarial input without trapping",
			Status: StatusPass, Threshold: "no traps, no invalid scores",
			Observed: fmt.Sprintf("%d/%d probes survived", ran, ran),
		}
	}
	return Check{
		ID: "adversarial_input", Name: "survives adversarial input without trapping",
		Status: StatusFail, Threshold: "no traps, no invalid scores",
		Observed: fmt.Sprintf("%d/%d probes survived", ran-len(failures), ran),
		Detail:   strings.Join(failures, "; "),
	}
}

// compactErr shortens a wazero trap message to something a table can hold.
func compactErr(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// ---------------------------------------------------------------------------
// Stage 2 - beat the champion
// ---------------------------------------------------------------------------

func runBenchmark(ctx context.Context, mod *runner.Module, set fixtures.Set, opts Options) (Stage, Metrics, error) {
	stage := Stage{Name: "Stage 2 - beat the champion"}

	ev, err := Evaluate(ctx, mod, set)
	if err != nil {
		return stage, Metrics{}, err
	}

	m := Metrics{
		WorstSelfMatch:  ev.WorstSelfMatch,
		ScoreStdDev:     ev.ScoreStdDev,
		CandidateMargin: ev.Margin,
		CandidateWins:   ev.Wins,
		ComparableCases: ev.ComparableCases,
		ChampionMargin:  opts.Champion.Margin,
		ChampionWins:    opts.Champion.Wins,
		Spearman:        math.NaN(),
	}

	if ev.ComparableCases == 0 {
		detail := "every fixture case trapped, timed out or was refused by the host"
		if ev.UnmeasuredCases == len(set.Cases) {
			detail = fmt.Sprintf("all %d cases exceeded the %s per-call deadline or were refused "+
				"by the host, so nothing was measured; raise --timeout to evaluate this module",
				len(set.Cases), timeoutHint(set))
		}
		stage.Checks = append(stage.Checks, Check{
			ID: "comparable_cases", Name: "at least one case scored end to end",
			Status: StatusFail, Observed: "0", Threshold: ">= 1", Detail: detail,
		})
		return stage, m, nil
	}
	if ev.FailedCases > 0 {
		detail := "cases lost to a trap or timeout are excluded from every aggregate"
		node := ""
		if ev.HostRejectedCases > 0 {
			detail = fmt.Sprintf("%d case(s) were refused by the host runtime, not by the module",
				ev.HostRejectedCases)
			node = "candidate errored scoring row N: wasm/runtime: miner_answer too large"
		}
		stage.Checks = append(stage.Checks, Check{
			ID: "comparable_cases", Name: "every case scored end to end",
			Status: StatusFail, Threshold: fmt.Sprintf("%d/%d", len(set.Cases), len(set.Cases)),
			Observed: fmt.Sprintf("%d/%d", ev.ComparableCases, len(set.Cases)),
			Detail:   detail, NodeMessage: node,
		})
	}
	if len(ev.Violations) > 0 {
		stage.Checks = append(stage.Checks, Check{
			ID: "score_range", Name: "every score is a real number in [0, 1]",
			Status: StatusFail, Threshold: "no NaN, no out-of-range",
			Observed: fmt.Sprintf("%d violation(s)", len(ev.Violations)),
			Detail:   strings.Join(ev.Violations, "; "),
		})
	}

	// worst_self_match >= 0.75
	selfCheck := numericCheck("worst_self_match", "ground truth scored against itself, worst case",
		ev.WorstSelfMatch, ThresholdWorstSelfMatch, geq,
		fmt.Sprintf(">= %.2f", ThresholdWorstSelfMatch), "")
	if selfCheck.Status == StatusFail {
		selfCheck.NodeMessage = fmt.Sprintf("self-match too low: your scorer failed to recognise a "+
			"known-correct answer. Scoring a ground-truth answer against itself gave %.4f on at "+
			"least one fixture case, below the required floor %.2f. A good scorer should rate a "+
			"perfect answer near 1.0.", ev.WorstSelfMatch, ThresholdWorstSelfMatch)
	}
	stage.Checks = append(stage.Checks, selfCheck)

	// score_stddev > 0.05
	spreadCheck := numericCheck("score_stddev", "spread of the score distribution",
		ev.ScoreStdDev, ThresholdScoreStdDev, gt,
		fmt.Sprintf("> %.2f", ThresholdScoreStdDev),
		"a near-constant scorer conveys no ranking information")
	if spreadCheck.Status == StatusFail {
		spreadCheck.NodeMessage = fmt.Sprintf("scores collapsed: your scorer returned almost the same "+
			"score for every answer (spread %.4f, need > %.4f), so it cannot tell good answers from "+
			"bad ones.", ev.ScoreStdDev, ThresholdScoreStdDev)
	}
	stage.Checks = append(stage.Checks, spreadCheck)

	// candidate_margin >= 0.15 absolute floor.
	floorCheck := numericCheck("margin_floor", "mean(good - bad), absolute floor",
		ev.Margin, ThresholdMarginFloor, geq,
		fmt.Sprintf(">= %.2f", ThresholdMarginFloor), "")
	if floorCheck.Status == StatusFail {
		floorCheck.NodeMessage = fmt.Sprintf("weak discrimination: your scorer did not separate good "+
			"answers from bad ones clearly enough (average margin %.4f, need at least %.2f).",
			ev.Margin, ThresholdMarginFloor)
	}
	stage.Checks = append(stage.Checks, floorCheck)

	// Separation must be strictly better than the incumbent's.
	stage.Checks = append(stage.Checks, marginVsChampion(ev.Margin, opts.Champion))
	// Ordering need only match it.
	stage.Checks = append(stage.Checks, winsVsChampion(ev.Wins, ev.ComparableCases, opts.Champion))

	// Rank agreement, per intent with traffic.
	rankChecks, agreement, worst, rows := rankAgreement(ctx, mod, set, opts)
	m.Agreement = agreement
	m.Spearman = worst
	m.HistoricalRowsEvaluated = rows
	stage.Checks = append(stage.Checks, rankChecks)

	return stage, m, nil
}

func geq(a, b float64) bool { return a >= b }
func gt(a, b float64) bool  { return a > b }

// numericCheck compares one measured statistic against its floor. The
// rationale in detail is attached only when the check fails, so a passing
// report carries no commentary the reader has to skip past.
func numericCheck(id, name string, observed, threshold float64, ok func(a, b float64) bool, thresholdText, detail string) Check {
	status := StatusFail
	switch {
	case math.IsNaN(observed):
		detail = "not measurable"
	case ok(observed, threshold):
		status, detail = StatusPass, ""
	}
	return Check{
		ID: id, Name: name, Status: status,
		Observed: fmt.Sprintf("%.4f", observed), Threshold: thresholdText, Detail: detail,
	}
}

// marginVsChampion applies the separation rule, which is strict: the live node
// says "To replace it, you must beat its separation, not just tie it."
func marginVsChampion(margin float64, champ Champion) Check {
	const id, name = "margin_vs_champion", "mean(good - bad) strictly above the incumbent's"
	observed := fmt.Sprintf("%.4f", margin)
	if !champ.Known {
		return Check{
			ID: id, Name: name, Status: StatusWarn, Observed: observed, Threshold: "> champion",
			Detail: "no incumbent baseline supplied - pass --champion <wasm> or " +
				"--champion-margin to make this check real",
		}
	}
	threshold := fmt.Sprintf("> %.4f (%s)", champ.Margin, champ.Source)
	switch {
	case margin > champ.Margin:
		return Check{ID: id, Name: name, Status: StatusPass, Observed: observed, Threshold: threshold}
	case margin == champ.Margin:
		return Check{
			ID: id, Name: name, Status: StatusTie, Observed: observed, Threshold: threshold,
			Detail: "an exact tie on separation is a rejection: the incumbent keeps the intent",
			NodeMessage: fmt.Sprintf("lost to the current champion on separation: your scorer did not "+
				"separate good from bad answers more clearly than the champion (your average margin "+
				"%.4f vs champion %.4f). To replace it, you must beat its separation, not just tie it.",
				margin, champ.Margin),
		}
	default:
		return Check{
			ID: id, Name: name, Status: StatusFail, Observed: observed, Threshold: threshold,
			NodeMessage: fmt.Sprintf("lost to the current champion on separation: your scorer did not "+
				"separate good from bad answers more clearly than the champion (your average margin "+
				"%.4f vs champion %.4f). To replace it, you must beat its separation, not just tie it.",
				margin, champ.Margin),
		}
	}
}

// winsVsChampion applies the ordering rule, which is inclusive: the node only
// rejects a candidate that wins on *fewer* cases than the champion.
func winsVsChampion(wins, cases int, champ Champion) Check {
	const id, name = "wins_vs_champion", "cases where the good answer outscored the bad"
	observed := fmt.Sprintf("%d/%d", wins, cases)
	if !champ.Known {
		return Check{
			ID: id, Name: name, Status: StatusWarn, Observed: observed, Threshold: ">= champion",
			Detail: "no incumbent baseline supplied - pass --champion <wasm> or --champion-wins",
		}
	}
	threshold := fmt.Sprintf(">= %d (%s)", champ.Wins, champ.Source)
	if wins >= champ.Wins {
		c := Check{ID: id, Name: name, Status: StatusPass, Observed: observed, Threshold: threshold}
		if wins == champ.Wins {
			c.Detail = "matching the incumbent's ordering is enough; it is the separation gate that " +
				"requires a strict improvement"
		}
		return c
	}
	return Check{
		ID: id, Name: name, Status: StatusFail, Observed: observed, Threshold: threshold,
		NodeMessage: fmt.Sprintf("lost to the current champion on ordering: your scorer ranked the good "+
			"answer above the bad one on fewer fixture cases than the champion (you: %d of %d, "+
			"champion: %d of %d). Score correct answers above wrong ones more consistently.",
			wins, cases, champ.Wins, cases),
	}
}

// rankAgreement correlates the candidate's ranking of historical answers with
// the reference module's, per intent, and reports the whole map the way the
// node does. Any intent below the floor sinks the candidate.
func rankAgreement(ctx context.Context, mod *runner.Module, set fixtures.Set, opts Options) (Check, []IntentAgreement, float64, int) {
	const id, name = "rank_agreement", "Spearman rho against the reference module, per intent with traffic"
	threshold := fmt.Sprintf(">= %.2f per intent", ThresholdSpearman)

	rows := opts.Historical
	if len(rows) == 0 {
		rows = HistoricalFromFixtures(set)
	}
	if opts.Champion.Module == nil {
		return Check{
			ID: id, Name: name, Status: StatusSkip, Threshold: threshold,
			Detail: "no reference module supplied - pass --champion <wasm>",
		}, nil, math.NaN(), 0
	}

	groups := GroupByIntent(rows)
	intents := make([]string, 0, len(groups))
	for intent := range groups {
		intents = append(intents, intent)
	}
	sort.Strings(intents)

	var (
		agreement []IntentAgreement
		below     []IntentAgreement
		worst     = math.NaN()
		evaluated int
	)
	for _, intent := range intents {
		group := groups[intent]
		ia := IntentAgreement{Intent: intent, Rho: math.NaN(), Rows: len(group), Miners: DistinctMiners(group)}
		if ia.Miners < MinDistinctMiners {
			ia.Skipped = fmt.Sprintf("%d distinct miner(s), gate needs %d", ia.Miners, MinDistinctMiners)
			agreement = append(agreement, ia)
			continue
		}
		candidate, _, err := ScoreVector(ctx, mod, group)
		if err != nil {
			ia.Skipped = err.Error()
			agreement = append(agreement, ia)
			continue
		}
		reference, _, err := ScoreVector(ctx, opts.Champion.Module, group)
		if err != nil {
			ia.Skipped = err.Error()
			agreement = append(agreement, ia)
			continue
		}
		rho, err := stats.Spearman(candidate, reference)
		if err != nil {
			ia.Skipped = "rho undefined: " + err.Error()
			agreement = append(agreement, ia)
			continue
		}
		ia.Rho = rho
		evaluated += len(group)
		if math.IsNaN(worst) || rho < worst {
			worst = rho
		}
		if rho < ThresholdSpearman {
			below = append(below, ia)
		}
		agreement = append(agreement, ia)
	}

	if evaluated == 0 {
		return Check{
			ID: id, Name: name, Status: StatusSkip, Threshold: threshold,
			Detail: "no intent carried answers from at least " + fmt.Sprint(MinDistinctMiners) + " distinct miners",
		}, agreement, math.NaN(), 0
	}

	observed := formatAgreementMap(agreement)
	if len(below) == 0 {
		return Check{
			ID: id, Name: name, Status: StatusPass, Threshold: threshold,
			Observed: observed,
			Detail:   fmt.Sprintf("worst intent %.4f over %d rows", worst, evaluated),
		}, agreement, worst, evaluated
	}

	node := fmt.Sprintf("rank agreement below threshold (%.2f), got: %s", ThresholdSpearman, observed)
	if len(below) == 1 {
		node = fmt.Sprintf("disagreed with the champion on real traffic: on real miner answers for %s "+
			"your scorer's ranking did not match the current champion's (agreement %.4f, need at "+
			"least %.2f).", below[0].Intent, below[0].Rho, ThresholdSpearman)
	}
	return Check{
		ID: id, Name: name, Status: StatusFail, Threshold: threshold,
		Observed:    observed,
		Detail:      fmt.Sprintf("%d intent(s) below the floor, worst %.4f", len(below), worst),
		NodeMessage: node,
	}, agreement, worst, evaluated
}

// formatAgreementMap renders the per-intent coefficients the way the node
// prints them: map[INTENT:rho INTENT:rho].
func formatAgreementMap(agreement []IntentAgreement) string {
	var b strings.Builder
	b.WriteString("map[")
	first := true
	for _, ia := range agreement {
		if math.IsNaN(ia.Rho) {
			continue
		}
		if !first {
			b.WriteByte(' ')
		}
		first = false
		fmt.Fprintf(&b, "%s:%v", ia.Intent, float32(ia.Rho))
	}
	b.WriteByte(']')
	return b.String()
}

// humanBytes renders a byte count compactly.
func humanBytes(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// timeoutHint reports the per-call deadline in a message, using the set only
// to keep the signature stable if the hint later needs case detail.
func timeoutHint(fixtures.Set) string { return runner.DefaultTimeout.String() }
