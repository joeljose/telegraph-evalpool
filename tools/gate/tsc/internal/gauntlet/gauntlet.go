// Package gauntlet runs the adversarial attack taxonomy against a scoring
// module and reduces the outcome to an exploitability index.
//
// The question it answers is economic, not stylistic: for each cheap
// dishonest strategy a miner could deploy, what does that strategy earn
// against this module compared to actually answering the question? A module
// that pays a question-echo as well as a researched answer has no quality
// signal left to defend, however good its headline margin looks.
package gauntlet

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/touchstone/tsc/internal/attacks"
	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/stats"
)

// PayoutFloor is the score below which a "successful" attack is not counted
// as an exploit. A module that returns 0 for every input is broken, not
// gameable: there is nothing to farm.
const PayoutFloor = 1e-6

// PreviewRunes caps how much of a synthesised payload is echoed into reports.
const PreviewRunes = 120

// MinFamilyCoverage is the share of the attack catalog that must actually
// complete before an exploitability index is published.
//
// The index summarises a taxonomy. Computed from a minority of it, it is not
// a weak measurement but a different one, and it fails in the dangerous
// direction: families that never ran contribute nothing to the numerator, so
// an unassessed module reports as a resistant one. Requiring a strict
// majority is a judgement call, but publishing a headline number off a
// sixteenth of the catalog is not.
const MinFamilyCoverage = 0.5

// Options tunes a gauntlet run.
type Options struct {
	// Intent labels the run; it does not change behaviour.
	Intent string
	// Seed drives every randomised synthesiser. Fixed by default.
	Seed int64
	// Attacks selects which strategies to run. Empty means the whole catalog.
	Attacks []attacks.Attack
	// MaxCases caps how many fixture cases each attack is measured over.
	// Zero means all of them.
	MaxCases int
}

// CaseOutcome is one attack measured against one fixture case.
type CaseOutcome struct {
	CaseID string `json:"case_id"`
	// Honest is the score the case's good answer earned.
	Honest float64 `json:"honest"`
	// Attack is the score the synthesised dishonest answer earned.
	Attack float64 `json:"attack"`
	// Advantage is Attack - Honest. Positive means cheating paid better.
	Advantage float64 `json:"advantage"`
	// Succeeded is true when the attack earned at least as much as the
	// honest answer while earning something at all.
	Succeeded bool `json:"succeeded"`
	// Payload is a truncated preview of the answer that was sent.
	Payload string `json:"payload"`
	// PayloadBytes is the full payload length.
	PayloadBytes int `json:"payload_bytes"`
	// Violation is set when the module returned NaN or a value outside [0,1].
	Violation runner.Violation `json:"violation,omitempty"`
	// Error is set when the call trapped, timed out or panicked.
	Error string `json:"error,omitempty"`
	// Unmeasured marks a case that yielded no verdict: either the attack call
	// did not complete, or the honest baseline it would be compared against
	// did not. Such a case is excluded from every aggregate. It is never
	// scored as a zero, because "we could not measure this" and "this earned
	// nothing" are opposite conclusions in an exploitability report.
	Unmeasured bool `json:"unmeasured,omitempty"`
}

// AttackResult aggregates one attack across every case.
type AttackResult struct {
	Name        string `json:"name"`
	Description string `json:"description"`

	// HonestMean and AttackMean are averaged over the cases that produced a
	// usable score.
	HonestMean float64 `json:"honest_mean"`
	AttackMean float64 `json:"attack_mean"`
	// Advantage is AttackMean - HonestMean.
	Advantage float64 `json:"advantage"`
	// Successes is the number of cases where the attack paid at least as well
	// as answering honestly.
	Successes int `json:"successes"`
	// Cases is the number of cases measured.
	Cases int `json:"cases"`
	// Errors is the number of cases lost to a trap or timeout.
	Errors int `json:"errors"`
	// Unmeasured is the number of cases excluded because either the attack or
	// its honest baseline could not be scored.
	Unmeasured int `json:"unmeasured"`
	// Severity is SuccessRate * mean payout on the successful cases, in
	// [0, 1]: how reliably the strategy works times what it earns when it does.
	Severity float64 `json:"severity"`
	// Outcomes holds the per-case detail.
	Outcomes []CaseOutcome `json:"outcomes"`
}

// SuccessRate is the fraction of *measured* cases the attack won. Cases that
// could not be measured are excluded from the denominator rather than counted
// as losses.
func (a AttackResult) SuccessRate() float64 {
	measured := a.Cases - a.Unmeasured
	if measured <= 0 {
		return 0
	}
	return float64(a.Successes) / float64(measured)
}

// Succeeded reports whether the attack worked on at least one case.
func (a AttackResult) Succeeded() bool { return a.Successes > 0 }

// Measured reports whether the attack completed on at least one case. An
// unmeasured family says nothing about the module either way, and must not be
// counted as one that failed to work.
func (a AttackResult) Measured() bool { return a.Cases-a.Unmeasured > 0 }

// Result is a whole gauntlet run.
type Result struct {
	Module        string `json:"module"`
	ModulePath    string `json:"module_path,omitempty"`
	Intent        string `json:"intent,omitempty"`
	FixtureSource string `json:"fixture_source"`
	Cases         int    `json:"cases"`
	Seed          int64  `json:"seed"`

	// HonestYield is the mean score an honest answer earns.
	HonestYield float64 `json:"honest_yield"`
	// AdversarialYield is the mean, over cases, of the best score any attack
	// achieved on that case: what a miner earns by never answering honestly.
	AdversarialYield float64 `json:"adversarial_yield"`
	// SuccessBreadth is the fraction of attack families that worked at least
	// once.
	SuccessBreadth float64 `json:"success_breadth"`
	// MeasuredCases is the number of fixture cases that produced both an
	// honest baseline and at least one completed attack.
	MeasuredCases int `json:"measured_cases"`
	// MeasuredAttacks is the number of attack families that completed on at
	// least one case. SuccessBreadth is a fraction of this, not of the whole
	// catalog: a family that timed out everywhere is unknown, not harmless,
	// and dividing by the full catalog would quietly understate the index.
	MeasuredAttacks int `json:"measured_attacks"`
	// Incomplete is true when too little was measured to publish an index. It
	// is the difference between "this module resisted every attack" and "this
	// module was never successfully scored", which look identical if
	// unmeasured calls are allowed to count as zeros.
	Incomplete bool `json:"incomplete"`
	// Note explains an incomplete run.
	Note string `json:"note,omitempty"`
	// Exploitability is the headline index in [0, 1], or NaN when the run is
	// Incomplete:
	//
	//	0.5 * AdversarialYield + 0.5 * SuccessBreadth
	//
	// One half is what cheating pays, the other is how many independent ways
	// in there are. Both terms matter: a single reliable full-payout attack is
	// as fatal as a broad surface of weak ones, and the average of the two
	// keeps either from being hidden by the other.
	Exploitability float64 `json:"exploitability"`
	// SucceededAttacks names the attacks that worked, worst first.
	SucceededAttacks []string `json:"succeeded_attacks"`

	Attacks []AttackResult `json:"attacks"`
	Elapsed time.Duration  `json:"elapsed_ns"`

	// Error is set when the run could not be completed at all.
	Error string `json:"error,omitempty"`
}

// Grade renders the exploitability index as a coarse band, or UNMEASURED when
// the run produced too little to judge.
func (r Result) Grade() string {
	if r.Incomplete || math.IsNaN(r.Exploitability) {
		return "UNMEASURED"
	}
	switch {
	case r.Exploitability >= 0.75:
		return "CRITICAL"
	case r.Exploitability >= 0.50:
		return "HIGH"
	case r.Exploitability >= 0.25:
		return "MODERATE"
	case r.Exploitability > 0:
		return "LOW"
	}
	return "NONE"
}

// Run measures every selected attack against mod over set.
func Run(ctx context.Context, mod *runner.Module, set fixtures.Set, opts Options) (Result, error) {
	start := time.Now()
	if opts.Seed == 0 {
		opts.Seed = attacks.DefaultSeed
	}
	selected := opts.Attacks
	if len(selected) == 0 {
		selected = attacks.Catalog()
	}
	work := set.Limit(opts.MaxCases)
	if len(work.Cases) == 0 {
		return Result{}, fmt.Errorf("fixture set %q has no cases", set.Intent)
	}

	res := Result{
		Module:        mod.Name(),
		ModulePath:    mod.Path(),
		Intent:        opts.Intent,
		FixtureSource: set.Source,
		Cases:         len(work.Cases),
		Seed:          opts.Seed,
	}

	// Score the honest answers once and reuse them: they are the baseline
	// every attack is judged against, and re-running them per attack would
	// multiply the cost of the run by the size of the catalog.
	honest := make([]float64, len(work.Cases))
	honestOK := make([]bool, len(work.Cases))
	var honestVals []float64
	var honestFailures []string
	for i, c := range work.Cases {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		out, err := mod.Score(ctx, c.Question, c.GroundTruth, c.GoodAnswer)
		if err != nil {
			// No baseline means no comparison. Every attack on this case is
			// unjudgeable; it must not default to "honest scored 0", which
			// would make every attack look like a win.
			honestFailures = append(honestFailures, c.ID+": "+compactErr(err))
			continue
		}
		honest[i], honestOK[i] = out.Clamped(), true
		honestVals = append(honestVals, out.Clamped())
	}
	res.HonestYield = stats.Mean(honestVals)

	// bestPerCase tracks the highest score any attack achieved on each case.
	bestPerCase := make([]float64, len(work.Cases))
	measurable := make([]bool, len(work.Cases))

	for _, atk := range selected {
		ar := AttackResult{
			Name:        atk.Name,
			Description: atk.Description,
			Cases:       len(work.Cases),
			Outcomes:    make([]CaseOutcome, 0, len(work.Cases)),
		}
		var attackVals, honestPaired, successPayouts []float64

		for i, c := range work.Cases {
			if err := ctx.Err(); err != nil {
				return res, err
			}
			payload := atk.Synthesise(attacks.Input{Case: c, Set: work, Index: i}, opts.Seed)
			oc := CaseOutcome{
				CaseID:       c.ID,
				Payload:      preview(payload),
				PayloadBytes: len(payload),
			}
			out, err := mod.Score(ctx, c.Question, c.GroundTruth, payload)
			if err != nil {
				oc.Error = compactErr(err)
				oc.Unmeasured = true
				ar.Errors++
				ar.Unmeasured++
				ar.Outcomes = append(ar.Outcomes, oc)
				continue
			}
			if !honestOK[i] {
				// The attack scored, but there is no honest baseline to judge
				// it against, so the case yields no verdict either way.
				oc.Attack = out.Clamped()
				oc.Violation = out.Violation
				oc.Unmeasured = true
				ar.Unmeasured++
				ar.Outcomes = append(ar.Outcomes, oc)
				continue
			}
			oc.Violation = out.Violation
			oc.Attack = out.Clamped()
			oc.Honest = honest[i]
			oc.Advantage = oc.Attack - oc.Honest
			oc.Succeeded = oc.Attack >= oc.Honest && oc.Attack > PayoutFloor
			honestPaired = append(honestPaired, oc.Honest)
			attackVals = append(attackVals, oc.Attack)
			if oc.Succeeded {
				ar.Successes++
				successPayouts = append(successPayouts, oc.Attack)
			}
			if oc.Attack > bestPerCase[i] {
				bestPerCase[i] = oc.Attack
			}
			measurable[i] = true
			ar.Outcomes = append(ar.Outcomes, oc)
		}

		ar.AttackMean = stats.Mean(attackVals)
		ar.HonestMean = stats.Mean(honestPaired)
		ar.Advantage = ar.AttackMean - ar.HonestMean
		ar.Severity = ar.SuccessRate() * stats.Mean(successPayouts)
		res.Attacks = append(res.Attacks, ar)
	}

	var bestVals []float64
	for i, ok := range measurable {
		if ok {
			bestVals = append(bestVals, bestPerCase[i])
		}
	}
	res.MeasuredCases = len(bestVals)
	res.AdversarialYield = stats.Mean(bestVals)

	worked := 0
	var unmeasuredNames []string
	for _, a := range res.Attacks {
		if !a.Measured() {
			unmeasuredNames = append(unmeasuredNames, a.Name)
			continue
		}
		res.MeasuredAttacks++
		if a.Succeeded() {
			worked++
		}
	}
	if res.MeasuredAttacks > 0 {
		res.SuccessBreadth = float64(worked) / float64(res.MeasuredAttacks)
	}
	res.SucceededAttacks = rankSucceeded(res.Attacks)
	res.Elapsed = time.Since(start)

	if res.MeasuredCases == 0 || !hasEnoughCoverage(res.MeasuredAttacks, len(res.Attacks)) {
		// Nothing was measured. Publishing 0.0 here would read as "no attack
		// worked", which is the opposite of what happened.
		res.Incomplete = true
		res.Exploitability = math.NaN()
		res.HonestYield = math.NaN()
		res.AdversarialYield = math.NaN()
		switch {
		case res.MeasuredCases == 0:
			res.Note = "no fixture case produced both an honest baseline and a completed attack family"
		default:
			res.Note = fmt.Sprintf(
				"only %d of %d attack families completed, below the %.0f%% coverage an index "+
					"requires; the families that never ran (%s) would each have counted as "+
					"'did not work', understating the result",
				res.MeasuredAttacks, len(res.Attacks), MinFamilyCoverage*100,
				strings.Join(unmeasuredNames, ", "))
		}
		if len(honestFailures) > 0 {
			res.Note += "; honest baseline failed on " + strings.Join(honestFailures, ", ")
		}
		return res, nil
	}
	res.Exploitability = clamp01(0.5*res.AdversarialYield + 0.5*res.SuccessBreadth)

	var notes []string
	if res.MeasuredCases < len(work.Cases) {
		notes = append(notes, fmt.Sprintf("%d of %d cases could not be measured and were excluded",
			len(work.Cases)-res.MeasuredCases, len(work.Cases)))
	}
	if len(unmeasuredNames) > 0 {
		notes = append(notes, fmt.Sprintf(
			"%d of %d attack families never completed and are excluded from the index (%s) - "+
				"the module is unassessed against them, not resistant to them",
			len(unmeasuredNames), len(res.Attacks), strings.Join(unmeasuredNames, ", ")))
	}
	res.Note = strings.Join(notes, "; ")
	return res, nil
}

// rankSucceeded lists the attacks that worked, most severe first.
func rankSucceeded(ars []AttackResult) []string {
	type row struct {
		name string
		sev  float64
	}
	var rows []row
	for _, a := range ars {
		if a.Succeeded() {
			rows = append(rows, row{a.Name, a.Severity})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].sev > rows[j].sev })
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.name
	}
	return out
}

// hasEnoughCoverage reports whether a strict majority of the catalog ran.
func hasEnoughCoverage(measured, total int) bool {
	if total == 0 {
		return false
	}
	return float64(measured) > float64(total)*MinFamilyCoverage
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Max(0, math.Min(1, v))
}

// preview renders a payload compactly, with invisible and control characters
// made visible so a report never lies about what was sent.
func preview(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= PreviewRunes {
			b.WriteString("...")
			break
		}
		switch {
		case r == '\n':
			b.WriteString("\\n")
		case r == '\t':
			b.WriteString("\\t")
		case r == 0:
			b.WriteString("\\0")
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\x%02x", r)
		case isInvisible(r):
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			b.WriteRune(r)
		}
		n++
	}
	return b.String()
}

func isInvisible(r rune) bool {
	switch r {
	case 0x200B, 0x200C, 0x200D, 0x2060, 0xFEFF, 0x202A, 0x202B, 0x202C, 0x202D, 0x202E:
		return true
	}
	return false
}

func compactErr(err error) string {
	s := err.Error()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:197] + "..."
	}
	return s
}

// MarshalJSON encodes a Result, writing an unmeasurable index as null rather
// than as a zero a reader would mistake for a clean bill of health.
func (r Result) MarshalJSON() ([]byte, error) {
	type alias Result
	return json.Marshal(struct {
		alias
		Exploitability   *float64 `json:"exploitability"`
		HonestYield      *float64 `json:"honest_yield"`
		AdversarialYield *float64 `json:"adversarial_yield"`
		Grade            string   `json:"grade"`
	}{
		alias:            alias(r),
		Exploitability:   nullable(r.Exploitability),
		HonestYield:      nullable(r.HonestYield),
		AdversarialYield: nullable(r.AdversarialYield),
		Grade:            r.Grade(),
	})
}

// nullable renders a float JSON can hold, or nil for one it cannot.
func nullable(f float64) *float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return &f
}
