package gates

import (
	"context"
	"fmt"
	"math"

	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/stats"
)

// Side is one module's showing in a head-to-head.
type Side struct {
	Name string     `json:"name"`
	Path string     `json:"path,omitempty"`
	Eval Evaluation `json:"eval"`
}

// Comparison is a head-to-head of two modules over the same fixture set,
// answered from the incumbent's point of view: would A displace B?
type Comparison struct {
	Intent        string `json:"intent"`
	FixtureSource string `json:"fixture_source"`
	FixtureCases  int    `json:"fixture_cases"`

	A Side `json:"a"`
	B Side `json:"b"`

	// Spearman correlates the two modules' score vectors over the same
	// answers. A high value means they rank miners the same way; a low one
	// means promoting A would reorder the leaderboard, which is exactly what
	// the node's rank-agreement gate rejects.
	Spearman float64 `json:"spearman"`
	// SpearmanNote explains a NaN coefficient.
	SpearmanNote string `json:"spearman_note,omitempty"`
	// AnswersCompared is the number of answers the correlation ran over.
	AnswersCompared int `json:"answers_compared"`

	// Checks is the promotion rule applied with B as the incumbent.
	Checks []Check `json:"checks"`
	// Promoted is the verdict: would A take the intent from B?
	Promoted bool   `json:"promoted"`
	Verdict  string `json:"verdict"`
}

// Compare evaluates both modules over the same fixture set and applies the
// promotion rule with b as the incumbent.
func Compare(ctx context.Context, a, b *runner.Module, set fixtures.Set, intent string) (Comparison, error) {
	evA, err := Evaluate(ctx, a, set)
	if err != nil {
		return Comparison{}, fmt.Errorf("evaluate %s: %w", a.Name(), err)
	}
	evB, err := Evaluate(ctx, b, set)
	if err != nil {
		return Comparison{}, fmt.Errorf("evaluate %s: %w", b.Name(), err)
	}

	cmp := Comparison{
		Intent:        intent,
		FixtureSource: set.Source,
		FixtureCases:  len(set.Cases),
		A:             Side{Name: a.Name(), Path: a.Path(), Eval: evA},
		B:             Side{Name: b.Name(), Path: b.Path(), Eval: evB},
		Spearman:      math.NaN(),
	}

	// Correlate over a common, index-aligned answer list so that a case that
	// fails for one module cannot shift the other's vector.
	rows := HistoricalFromFixtures(set)
	vecA, _, err := ScoreVector(ctx, a, rows)
	if err != nil {
		return cmp, err
	}
	vecB, _, err := ScoreVector(ctx, b, rows)
	if err != nil {
		return cmp, err
	}
	cmp.AnswersCompared = len(rows)
	if rho, err := stats.Spearman(vecA, vecB); err != nil {
		cmp.SpearmanNote = err.Error()
	} else {
		cmp.Spearman = rho
	}

	champ := Champion{
		Source: b.Name(),
		Margin: evB.Margin,
		Wins:   evB.Wins,
		Module: b,
		Known:  true,
	}

	cmp.Checks = []Check{
		numericCheck("worst_self_match", "A: ground truth scored against itself, worst case",
			evA.WorstSelfMatch, ThresholdWorstSelfMatch, geq,
			fmt.Sprintf(">= %.2f", ThresholdWorstSelfMatch), ""),
		numericCheck("score_stddev", "A: spread of the score distribution",
			evA.ScoreStdDev, ThresholdScoreStdDev, gt,
			fmt.Sprintf("> %.2f", ThresholdScoreStdDev), ""),
		numericCheck("margin_floor", "A: mean(good - bad), absolute floor",
			evA.Margin, ThresholdMarginFloor, geq,
			fmt.Sprintf(">= %.2f", ThresholdMarginFloor), ""),
		marginVsChampion(evA.Margin, champ),
		winsVsChampion(evA.Wins, evA.ComparableCases, champ),
		pairwiseAgreementCheck(cmp.Spearman, cmp.SpearmanNote, cmp.AnswersCompared),
	}

	blocking := 0
	for _, c := range cmp.Checks {
		if c.Status.Blocking() {
			blocking++
		}
	}
	cmp.Promoted = blocking == 0
	if cmp.Promoted {
		cmp.Verdict = fmt.Sprintf("A (%s) would be promoted over B (%s)", a.Name(), b.Name())
	} else {
		cmp.Verdict = fmt.Sprintf("B (%s) keeps the intent; A fails %d gate(s)", b.Name(), blocking)
	}
	return cmp, nil
}

// pairwiseAgreementCheck turns a precomputed correlation into a gate result.
func pairwiseAgreementCheck(rho float64, note string, rows int) Check {
	const id, name = "rank_agreement", "Spearman rho between the two modules' rankings"
	threshold := fmt.Sprintf(">= %.2f", ThresholdSpearman)
	if math.IsNaN(rho) {
		return Check{ID: id, Name: name, Status: StatusSkip, Threshold: threshold,
			Detail: "rho undefined: " + note}
	}
	status := StatusFail
	if rho >= ThresholdSpearman {
		status = StatusPass
	}
	c := Check{
		ID: id, Name: name, Status: status,
		Observed:  fmt.Sprintf("%.4f over %d answers", rho, rows),
		Threshold: threshold,
	}
	if status == StatusFail {
		c.NodeMessage = fmt.Sprintf("disagreed with the champion on real traffic: your scorer's "+
			"ranking did not match the current champion's (agreement %.4f, need at least %.2f).",
			rho, ThresholdSpearman)
	}
	return c
}
