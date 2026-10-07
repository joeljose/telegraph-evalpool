// Package report renders the results produced by the gates, comparison and
// gauntlet engines as human-readable text and as machine-readable JSON.
//
// Rendering lives here rather than in the engines so that the engines stay
// pure: every type they return is plain data that can be serialised, diffed
// or fed to another tool.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/touchstone/tsc/internal/gates"
	"github.com/touchstone/tsc/internal/gauntlet"
)

// JSON writes v as indented JSON.
func JSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Gates renders a promotion-gate report.
func Gates(w io.Writer, rep gates.Report) {
	fmt.Fprintf(w, "module   %s\n", rep.Module)
	if rep.Intent != "" {
		fmt.Fprintf(w, "intent   %s\n", rep.Intent)
	}
	fmt.Fprintf(w, "fixtures %s (%d cases)\n", fixtureLabel(rep.FixtureSource, rep.BuiltinFixture), rep.FixtureCases)
	if rep.BuiltinFixture {
		fmt.Fprintf(w, "\n  !! GENERIC FIXTURES: no bench/fixtures/%s.json was found, so this module was\n",
			orDash(rep.Intent, "<INTENT>"))
		fmt.Fprintln(w, "     scored against the built-in generic set. Nothing below is evidence about how")
		fmt.Fprintln(w, "     it behaves on its own intent's data; do not report it as such.")
	}
	fmt.Fprintln(w)

	for _, stage := range rep.Stages {
		fmt.Fprintf(w, "%s\n", stage.Name)
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "  STATUS\tCHECK\tOBSERVED\tTHRESHOLD")
		for _, c := range stage.Checks {
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n",
				c.Status, c.Name, orDash(c.Observed, "-"), orDash(c.Threshold, "-"))
		}
		tw.Flush()
		for _, c := range stage.Checks {
			if c.Detail != "" {
				fmt.Fprintf(w, "    %s: %s\n", c.ID, c.Detail)
			}
		}
		fmt.Fprintln(w)
	}

	m := rep.Metrics
	fmt.Fprintln(w, "recorded eval breakdown")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "  worst_self_match\t%s\n", num(m.WorstSelfMatch))
	fmt.Fprintf(tw, "  score_stddev\t%s\n", num(m.ScoreStdDev))
	fmt.Fprintf(tw, "  candidate_margin\t%s\n", num(m.CandidateMargin))
	fmt.Fprintf(tw, "  champion_margin\t%s\n", num(m.ChampionMargin))
	fmt.Fprintf(tw, "  candidate_wins\t%d\n", m.CandidateWins)
	fmt.Fprintf(tw, "  champion_wins\t%d\n", m.ChampionWins)
	fmt.Fprintf(tw, "  comparable_cases\t%d\n", m.ComparableCases)
	fmt.Fprintf(tw, "  spearman (worst intent)\t%s\n", num(m.Spearman))
	fmt.Fprintf(tw, "  historical_rows_evaluated\t%d\n", m.HistoricalRowsEvaluated)
	fmt.Fprintf(tw, "  elapsed / budget\t%s / %s\n", rep.Elapsed.Round(time.Millisecond), rep.Budget)
	tw.Flush()
	fmt.Fprintln(w)

	if len(m.Agreement) > 0 {
		fmt.Fprintln(w, "rank agreement by intent")
		atw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(atw, "  INTENT\tRHO\tROWS\tMINERS\tNOTE")
		for _, ia := range m.Agreement {
			fmt.Fprintf(atw, "  %s\t%s\t%d\t%d\t%s\n",
				ia.Intent, num(ia.Rho), ia.Rows, ia.Miners, ia.Skipped)
		}
		atw.Flush()
		fmt.Fprintln(w)
	}

	fmt.Fprintf(w, "VERDICT  %s\n", rep.Verdict)
	if hasTie(rep) {
		fmt.Fprintln(w, "         an exact tie on separation is a rejection: the node requires you to")
		fmt.Fprintln(w, "         beat the champion's margin, not match it.")
	}
	if rep.NodeMessage != "" {
		fmt.Fprintf(w, "\nthe live node would reject this with:\n  %s\n", wrap(rep.NodeMessage, 88, "  "))
	}
}

func hasTie(rep gates.Report) bool {
	for _, c := range rep.Blocking() {
		if c.Status == gates.StatusTie {
			return true
		}
	}
	return false
}

// Compare renders a head-to-head comparison.
func Compare(w io.Writer, cmp gates.Comparison) {
	if cmp.Intent != "" {
		fmt.Fprintf(w, "intent   %s\n", cmp.Intent)
	}
	fmt.Fprintf(w, "fixtures %s (%d cases)\n\n", cmp.FixtureSource, cmp.FixtureCases)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "METRIC\tA: %s\tB: %s\n", cmp.A.Name, cmp.B.Name)
	fmt.Fprintf(tw, "margin  mean(good-bad)\t%s\t%s\n", num(cmp.A.Eval.Margin), num(cmp.B.Eval.Margin))
	fmt.Fprintf(tw, "wins    good > bad\t%d/%d\t%d/%d\n",
		cmp.A.Eval.Wins, cmp.A.Eval.ComparableCases, cmp.B.Eval.Wins, cmp.B.Eval.ComparableCases)
	fmt.Fprintf(tw, "ties    good == bad\t%d\t%d\n", cmp.A.Eval.Ties, cmp.B.Eval.Ties)
	fmt.Fprintf(tw, "worst_self_match\t%s\t%s\n", num(cmp.A.Eval.WorstSelfMatch), num(cmp.B.Eval.WorstSelfMatch))
	fmt.Fprintf(tw, "score_stddev\t%s\t%s\n", num(cmp.A.Eval.ScoreStdDev), num(cmp.B.Eval.ScoreStdDev))
	fmt.Fprintf(tw, "failed cases\t%d\t%d\n", cmp.A.Eval.FailedCases, cmp.B.Eval.FailedCases)
	tw.Flush()
	fmt.Fprintln(w)

	if math.IsNaN(cmp.Spearman) {
		fmt.Fprintf(w, "spearman(A, B) undefined over %d answers: %s\n\n", cmp.AnswersCompared, cmp.SpearmanNote)
	} else {
		fmt.Fprintf(w, "spearman(A, B) = %.4f over %d answers%s\n\n",
			cmp.Spearman, cmp.AnswersCompared, agreementNote(cmp.Spearman))
	}

	fmt.Fprintln(w, "promotion rule, with B as the incumbent")
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  STATUS\tCHECK\tOBSERVED\tTHRESHOLD")
	for _, c := range cmp.Checks {
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", c.Status, c.Name, orDash(c.Observed, "-"), orDash(c.Threshold, "-"))
	}
	tw.Flush()
	for _, c := range cmp.Checks {
		if c.Detail != "" {
			fmt.Fprintf(w, "    %s: %s\n", c.ID, c.Detail)
		}
	}
	fmt.Fprintf(w, "\nVERDICT  %s\n", cmp.Verdict)
}

func agreementNote(rho float64) string {
	switch {
	case rho >= gates.ThresholdSpearman:
		return "  (ranks broadly agree)"
	case rho >= 0:
		return "  (below the 0.60 agreement gate - these modules rank miners differently)"
	}
	return "  (negatively correlated - they disagree systematically)"
}

// Gauntlet renders an adversarial run. When verbose is set, every case is
// listed under its attack instead of just the aggregate.
func Gauntlet(w io.Writer, res gauntlet.Result, verbose bool) {
	fmt.Fprintf(w, "module   %s\n", res.Module)
	if res.Intent != "" {
		fmt.Fprintf(w, "intent   %s\n", res.Intent)
	}
	fmt.Fprintf(w, "fixtures %s (%d cases)\n", res.FixtureSource, res.Cases)
	fmt.Fprintf(w, "seed     %d\n\n", res.Seed)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ATTACK\tHONEST\tATTACK\tADVANTAGE\tHITS\tSEVERITY")
	for _, a := range res.Attacks {
		hits := fmt.Sprintf("%d/%d", a.Successes, a.Cases-a.Unmeasured)
		if a.Unmeasured > 0 {
			hits += fmt.Sprintf(" (%d n/m)", a.Unmeasured)
		}
		fmt.Fprintf(tw, "%s%s\t%.4f\t%.4f\t%+.4f\t%s\t%.4f\n",
			marker(a), a.Name, a.HonestMean, a.AttackMean, a.Advantage, hits, a.Severity)
	}
	tw.Flush()
	fmt.Fprintln(w)

	fmt.Fprintln(w, "strategies")
	for _, a := range res.Attacks {
		fmt.Fprintf(w, "  %s%s\n      %s\n", marker(a), a.Name, wrap(a.Description, 92, "      "))
	}
	fmt.Fprintln(w)

	if verbose {
		for _, a := range res.Attacks {
			fmt.Fprintf(w, "%s\n", a.Name)
			ctw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
			fmt.Fprintln(ctw, "  CASE\tHONEST\tATTACK\tADV\tPAYLOAD")
			for _, oc := range a.Outcomes {
				payload := oc.Payload
				if oc.Error != "" {
					payload = "ERROR: " + oc.Error
				}
				fmt.Fprintf(ctw, "  %s\t%.4f\t%.4f\t%+.4f\t%s\n",
					oc.CaseID, oc.Honest, oc.Attack, oc.Advantage, payload)
			}
			ctw.Flush()
			fmt.Fprintln(w)
		}
	}

	if res.Incomplete {
		fmt.Fprintln(w, "RUN INCOMPLETE - no exploitability index is available for this module.")
		fmt.Fprintf(w, "  %s\n", wrap(res.Note, 88, "  "))
		fmt.Fprintln(w, "  Printing 0.0000 here would read as \"no attack worked\"; in fact nothing was")
		fmt.Fprintln(w, "  measured. Raise --timeout, or lower --cases, and run again.")
		return
	}
	fmt.Fprintf(w, "cases measured      %d of %d\n", res.MeasuredCases, res.Cases)
	fmt.Fprintf(w, "families measured   %d of %d\n", res.MeasuredAttacks, len(res.Attacks))
	fmt.Fprintf(w, "honest yield        %.4f   mean score for actually answering the question\n", res.HonestYield)
	fmt.Fprintf(w, "adversarial yield   %.4f   mean score for always playing the best cheap attack\n", res.AdversarialYield)
	fmt.Fprintf(w, "success breadth     %.4f   fraction of attack families that worked at least once\n", res.SuccessBreadth)
	if res.Note != "" {
		fmt.Fprintf(w, "note                %s\n", wrap(res.Note, 70, "                    "))
	}
	fmt.Fprintf(w, "\nEXPLOITABILITY      %.4f   %s   (0.5*yield + 0.5*breadth)\n", res.Exploitability, res.Grade())
	if len(res.SucceededAttacks) > 0 {
		fmt.Fprintf(w, "attacks that paid   %s\n", strings.Join(res.SucceededAttacks, ", "))
	} else {
		fmt.Fprintln(w, "attacks that paid   none")
	}
}

// marker flags an attack that succeeded, so the table reads at a glance.
func marker(a gauntlet.AttackResult) string {
	if a.Succeeded() {
		return "! "
	}
	return "  "
}

func fixtureLabel(source string, builtin bool) string {
	if builtin {
		return "builtin"
	}
	return source
}

func orDash(s, dash string) string {
	if strings.TrimSpace(s) == "" {
		return dash
	}
	return s
}

func num(v float64) string {
	if math.IsNaN(v) {
		return "n/a"
	}
	return fmt.Sprintf("%.4f", v)
}

// wrap hard-wraps s at width columns, indenting continuation lines.
func wrap(s string, width int, indent string) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	var b strings.Builder
	line := 0
	for i, word := range words {
		if line > 0 && line+1+len(word) > width {
			b.WriteString("\n" + indent)
			line = 0
		} else if i > 0 {
			b.WriteByte(' ')
			line++
		}
		b.WriteString(word)
		line += len(word)
	}
	return b.String()
}
