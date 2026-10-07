package report

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/touchstone/tsc/internal/audit"
)

// AuditMarkdown renders a corpus sweep as a Markdown summary: the
// exploitability distribution, which attacks work against how many modules,
// and a per-champion table.
func AuditMarkdown(w io.Writer, rep audit.Report) {
	fmt.Fprintln(w, "# Scoring-module exploitability audit")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "- generated: `%s`\n", rep.GeneratedAt.Format("2006-01-02T15:04:05Z"))
	fmt.Fprintf(w, "- corpus: `%s`\n", rep.Corpus)
	if rep.Manifest != "" {
		fmt.Fprintf(w, "- manifest: `%s`\n", rep.Manifest)
	}
	if rep.Fixtures != "" {
		fmt.Fprintf(w, "- fixtures: `%s`\n", rep.Fixtures)
	}
	fmt.Fprintf(w, "- modules: %d evaluated, %d failed\n", rep.Summary.Evaluated, rep.Summary.Failed)
	fmt.Fprintf(w, "- workers: %d, seed: %d, per-module timeout: %s\n", rep.Workers, rep.Seed, rep.ModuleTimeout)
	fmt.Fprintf(w, "- wall clock: %s\n", rep.Elapsed.Round(1e6))
	if rep.ChampionsOnly {
		fmt.Fprintln(w, "- scope: **champions only**")
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "The exploitability index is `0.5 * adversarial_yield + 0.5 * success_breadth`:")
	fmt.Fprintln(w, "half of it is what a miner earns by always playing its best cheap attack instead")
	fmt.Fprintln(w, "of answering, the other half is how many independent attack families work at all.")
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Exploitability distribution")
	fmt.Fprintln(w)
	s := rep.Summary
	fmt.Fprintf(w, "mean %.4f | median %.4f | min %.4f | max %.4f\n\n",
		s.MeanExploitability, s.MedianExploitability, s.MinExploitability, s.MaxExploitability)

	fmt.Fprintln(w, "| band | modules | |")
	fmt.Fprintln(w, "| --- | ---: | --- |")
	maxCount := 1
	for _, b := range s.Histogram {
		if b.Count > maxCount {
			maxCount = b.Count
		}
	}
	for _, b := range s.Histogram {
		bar := strings.Repeat("#", (b.Count*40)/maxCount)
		fmt.Fprintf(w, "| %s | %d | `%s` |\n", b.Label, b.Count, bar)
	}
	fmt.Fprintln(w)

	if len(s.Grades) > 0 {
		fmt.Fprintln(w, "| grade | modules |")
		fmt.Fprintln(w, "| --- | ---: |")
		for _, g := range []string{"CRITICAL", "HIGH", "MODERATE", "LOW", "NONE"} {
			if n, ok := s.Grades[g]; ok {
				fmt.Fprintf(w, "| %s | %d |\n", g, n)
			}
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w, "## Attack effectiveness")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| attack | modules paid | of tested | hit rate | mean severity |")
	fmt.Fprintln(w, "| --- | ---: | ---: | ---: | ---: |")
	for _, a := range s.Attacks {
		fmt.Fprintf(w, "| `%s` | %d | %d | %.1f%% | %.4f |\n",
			a.Name, a.ModulesHit, a.ModulesTested, a.HitRate*100, a.MeanSeverity)
	}
	fmt.Fprintln(w)

	champs := rep.Champions()
	if len(champs) > 0 {
		fmt.Fprintln(w, "## Champions")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "| intent | reg | module | exploitability | grade | families measured | honest | adversarial | attacks that paid |")
		fmt.Fprintln(w, "| --- | ---: | --- | ---: | --- | ---: | ---: | ---: | --- |")
		for _, c := range champs {
			paid := strings.Join(c.SucceededAttacks, ", ")
			if c.Error != "" {
				paid = "ERROR: " + c.Error
			}
			fmt.Fprintf(w, "| `%s` | %d | `%s` | %.4f | %s | %d | %.4f | %.4f | %s |\n",
				c.Intent, c.RegistrationID, c.File, c.Exploitability, c.Grade,
				c.MeasuredAttacks, c.HonestYield, c.AdversarialYield, paid)
		}
		fmt.Fprintln(w)
	}

	failed := failedRows(rep)
	if len(failed) > 0 {
		fmt.Fprintln(w, "## Modules that could not be evaluated")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "| module | intent | reason |")
		fmt.Fprintln(w, "| --- | --- | --- |")
		for _, f := range failed {
			fmt.Fprintf(w, "| `%s` | `%s` | %s |\n", f.File, f.Intent, f.Error)
		}
		fmt.Fprintln(w)
	}
}

func failedRows(rep audit.Report) []audit.ModuleResult {
	var out []audit.ModuleResult
	for _, m := range rep.Results {
		if !m.OK() {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// AuditText renders a compact terminal summary of a corpus sweep.
func AuditText(w io.Writer, rep audit.Report) {
	s := rep.Summary
	fmt.Fprintf(w, "corpus    %s\n", rep.Corpus)
	fmt.Fprintf(w, "modules   %d evaluated, %d failed (%d workers, %s wall clock)\n",
		s.Evaluated, s.Failed, rep.Workers, rep.Elapsed.Round(1e6))
	fmt.Fprintf(w, "exploit   mean %.4f  median %.4f  min %.4f  max %.4f\n\n",
		s.MeanExploitability, s.MedianExploitability, s.MinExploitability, s.MaxExploitability)

	fmt.Fprintln(w, "distribution")
	maxCount := 1
	for _, b := range s.Histogram {
		if b.Count > maxCount {
			maxCount = b.Count
		}
	}
	for _, b := range s.Histogram {
		fmt.Fprintf(w, "  %-8s %5d  %s\n", b.Label, b.Count, strings.Repeat("#", (b.Count*40)/maxCount))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "attack effectiveness")
	for _, a := range s.Attacks {
		fmt.Fprintf(w, "  %-18s %5d/%-5d  %5.1f%%  severity %.4f\n",
			a.Name, a.ModulesHit, a.ModulesTested, a.HitRate*100, a.MeanSeverity)
	}

	if champs := rep.Champions(); len(champs) > 0 {
		fmt.Fprintln(w, "\nchampions, most exploitable first")
		for _, c := range champs {
			fmt.Fprintf(w, "  %-26s reg %-5d %.4f %-9s %s\n",
				c.Intent, c.RegistrationID, c.Exploitability, c.Grade,
				strings.Join(c.SucceededAttacks, ","))
		}
	}
}
