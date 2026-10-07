package gates

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"

	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/stats"
)

// CaseScores is one fixture case scored three ways: the ground truth against
// itself (the self-match), the good answer, and the bad answer.
type CaseScores struct {
	CaseID string `json:"case_id"`

	Self float64 `json:"self"`
	Good float64 `json:"good"`
	Bad  float64 `json:"bad"`

	// Violations lists any protocol violations observed while scoring this
	// case, e.g. "good: nan".
	Violations []string `json:"violations,omitempty"`
	// Error is set when one of the three calls trapped, hung or panicked; the
	// case is then excluded from every aggregate.
	Error string `json:"error,omitempty"`
	// Unmeasured marks a case that produced no score for a reason unrelated to
	// the module's scoring logic - a deadline overrun or a host refusal.
	Unmeasured bool `json:"unmeasured,omitempty"`
	// HostRejected marks a case the host runtime refused to pass into the
	// module at all - today only an over-sized miner answer. It is not the
	// module's fault, but it still sinks the registration, so it is counted
	// and reported separately.
	HostRejected bool `json:"host_rejected,omitempty"`
}

// Comparable reports whether the case produced three usable scores.
func (c CaseScores) Comparable() bool { return c.Error == "" }

// Evaluation is the aggregate of a module's behaviour over a fixture set. Its
// fields mirror the breakdown the protocol records on a registration.
type Evaluation struct {
	Cases []CaseScores `json:"cases"`

	// WorstSelfMatch is min over cases of rank_answer(q, gt, gt).
	WorstSelfMatch float64 `json:"worst_self_match"`
	// ScoreStdDev is the population standard deviation over every fixture
	// score the module produced (self, good and bad for every case).
	ScoreStdDev float64 `json:"score_stddev"`
	// Margin is mean(good - bad) over comparable cases.
	Margin float64 `json:"margin"`
	// Wins counts the cases where the good answer strictly outscored the bad.
	Wins int `json:"wins"`
	// Ties counts the cases where good and bad scored identically. A tie is
	// not a win: the module failed to separate them.
	Ties int `json:"ties"`
	// ComparableCases is the number of cases that produced three usable
	// scores.
	ComparableCases int `json:"comparable_cases"`
	// FailedCases is the number of cases lost to a trap, timeout or panic.
	FailedCases int `json:"failed_cases"`
	// HostRejectedCases is the number of cases the host runtime refused.
	HostRejectedCases int `json:"host_rejected_cases"`
	// UnmeasuredCases is the number of cases that produced no score for a
	// reason that is not the module's scoring logic: a deadline overrun or a
	// host-side refusal. They are reported apart from genuine traps, because
	// only the latter says anything about the module's quality.
	UnmeasuredCases int `json:"unmeasured_cases"`
	// Violations aggregates every NaN / out-of-range return observed.
	Violations []string `json:"violations,omitempty"`

	// AllScores is the flat score vector the standard deviation is taken
	// over, in case order: self, good, bad.
	AllScores []float64 `json:"-"`
}

// Evaluate scores a whole fixture set. It never returns an error for a
// misbehaving module: traps and timeouts are recorded per case so that a
// partial evaluation is still reported. It returns an error only when the set
// is empty or the context is cancelled.
func Evaluate(ctx context.Context, mod *runner.Module, set fixtures.Set) (Evaluation, error) {
	if len(set.Cases) == 0 {
		return Evaluation{}, fmt.Errorf("fixture set %q has no cases", set.Intent)
	}

	ev := Evaluation{Cases: make([]CaseScores, 0, len(set.Cases))}
	var selfScores, diffs []float64

	for _, c := range set.Cases {
		if err := ctx.Err(); err != nil {
			return ev, err
		}
		cs := CaseScores{CaseID: c.ID}

		type probe struct {
			label  string
			answer string
			dst    *float64
		}
		probes := []probe{
			{"self", c.GroundTruth, &cs.Self},
			{"good", c.GoodAnswer, &cs.Good},
			{"bad", c.BadAnswer, &cs.Bad},
		}
		for _, p := range probes {
			res, err := mod.Score(ctx, c.Question, c.GroundTruth, p.answer)
			if err != nil {
				cs.Error = fmt.Sprintf("%s: %v", p.label, err)
				cs.HostRejected = runner.IsHostRejection(err)
				cs.Unmeasured = runner.IsUnmeasured(err)
				break
			}
			if !res.Valid() {
				v := fmt.Sprintf("%s: %s (%v)", p.label, res.Violation, res.Raw)
				cs.Violations = append(cs.Violations, v)
				ev.Violations = append(ev.Violations, c.ID+"/"+v)
			}
			*p.dst = res.Clamped()
		}

		if cs.Comparable() {
			ev.ComparableCases++
			selfScores = append(selfScores, cs.Self)
			diffs = append(diffs, cs.Good-cs.Bad)
			ev.AllScores = append(ev.AllScores, cs.Self, cs.Good, cs.Bad)
			switch {
			case cs.Good > cs.Bad:
				ev.Wins++
			case cs.Good == cs.Bad:
				ev.Ties++
			}
		} else {
			ev.FailedCases++
			if cs.HostRejected {
				ev.HostRejectedCases++
			}
			if cs.Unmeasured {
				ev.UnmeasuredCases++
			}
		}
		ev.Cases = append(ev.Cases, cs)
	}

	if ev.ComparableCases == 0 {
		ev.WorstSelfMatch = math.NaN()
		ev.Margin = math.NaN()
		ev.ScoreStdDev = math.NaN()
		return ev, nil
	}
	worst, _ := stats.Min(selfScores)
	ev.WorstSelfMatch = worst
	ev.Margin = stats.Mean(diffs)
	ev.ScoreStdDev = stats.StdDev(ev.AllScores)
	return ev, nil
}

// ScoreVector returns the module's scores over an arbitrary list of answers,
// which is what the rank-agreement gate correlates. A failed call yields 0 and
// is counted in the returned failure count.
func ScoreVector(ctx context.Context, mod *runner.Module, rows []HistoricalRow) ([]float64, int, error) {
	out := make([]float64, 0, len(rows))
	failures := 0
	for _, r := range rows {
		if err := ctx.Err(); err != nil {
			return out, failures, err
		}
		res, err := mod.Score(ctx, r.Question, r.GroundTruth, r.Answer)
		if err != nil {
			failures++
			out = append(out, 0)
			continue
		}
		out = append(out, res.Clamped())
	}
	return out, failures, nil
}

// HistoricalRow is one previously-served answer: the intent it was served
// under, the question it answered, the ground truth it was judged against, the
// answer itself, and an opaque identifier for the miner that produced it.
//
// The live gate correlates a candidate against the champion per intent, over
// every intent that has traffic - not only the one the candidate registered
// for - and reports the whole map. Rows therefore carry their intent.
type HistoricalRow struct {
	Intent      string `json:"intent"`
	Question    string `json:"question"`
	GroundTruth string `json:"ground_truth"`
	Answer      string `json:"answer"`
	Miner       string `json:"miner"`
}

// HistoricalFromFixtures derives a stand-in historical answer set from a
// fixture set, treating the good and bad answers as two distinct pseudo-miners.
// It is what the rank-agreement gate falls back to when no recorded traffic is
// available.
func HistoricalFromFixtures(set fixtures.Set) []HistoricalRow {
	rows := make([]HistoricalRow, 0, len(set.Cases)*2)
	for _, c := range set.Cases {
		rows = append(rows,
			HistoricalRow{set.Intent, c.Question, c.GroundTruth, c.GoodAnswer, "miner-good"},
			HistoricalRow{set.Intent, c.Question, c.GroundTruth, c.BadAnswer, "miner-bad"},
		)
	}
	return rows
}

// GroupByIntent buckets historical rows by intent, preserving row order.
func GroupByIntent(rows []HistoricalRow) map[string][]HistoricalRow {
	out := map[string][]HistoricalRow{}
	for _, r := range rows {
		out[r.Intent] = append(out[r.Intent], r)
	}
	return out
}

// DistinctMiners counts the distinct miners represented in a historical set.
func DistinctMiners(rows []HistoricalRow) int {
	seen := make(map[string]struct{}, len(rows))
	for _, r := range rows {
		seen[r.Miner] = struct{}{}
	}
	return len(seen)
}

// OversizedAnswers returns the fixture case ids whose answers exceed the
// host's miner-answer cap. Such a row makes the whole evaluation error out on
// the live node, so it is worth flagging before a candidate spends gas.
func OversizedAnswers(set fixtures.Set) []string {
	var out []string
	for _, c := range set.Cases {
		if len(c.GroundTruth) > runner.MaxMinerAnswerBytes ||
			len(c.GoodAnswer) > runner.MaxMinerAnswerBytes ||
			len(c.BadAnswer) > runner.MaxMinerAnswerBytes {
			out = append(out, c.ID)
		}
	}
	return out
}

// LoadHistorical reads a recorded-traffic file for the rank-agreement gate.
//
// The accepted shapes are a bare array of rows, or an object with a "rows"
// key holding one. Each row is {intent, question, ground_truth, answer,
// miner}; a row missing an intent inherits fallbackIntent so that a
// single-intent export needs no editing.
func LoadHistorical(path, fallbackIntent string) ([]HistoricalRow, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows []HistoricalRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		var doc struct {
			Rows []HistoricalRow `json:"rows"`
		}
		if err2 := json.Unmarshal(raw, &doc); err2 != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		rows = doc.Rows
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s contains no rows", path)
	}
	for i := range rows {
		if rows[i].Intent == "" {
			rows[i].Intent = fallbackIntent
		}
		if rows[i].Miner == "" {
			rows[i].Miner = fmt.Sprintf("miner-%d", i)
		}
	}
	return rows, nil
}
