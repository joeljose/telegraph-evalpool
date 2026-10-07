package report

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/touchstone/tsc/internal/registry"
)

// RejectionsText renders a registry analysis for the terminal.
func RejectionsText(w io.Writer, a registry.Analysis) {
	fmt.Fprintf(w, "source          %s\n", a.Source)
	fmt.Fprintf(w, "registrations   %d, of which %d carry a rejection reason\n", a.Registrations, a.Rejected)
	fmt.Fprint(w, "status          ")
	first := true
	for _, s := range []string{"active", "superseded", "rejected", "deregistered", "pending"} {
		if n, ok := a.ByStatus[s]; ok {
			if !first {
				fmt.Fprint(w, ", ")
			}
			first = false
			fmt.Fprintf(w, "%s %d", s, n)
		}
	}
	fmt.Fprint(w, "\n\n")

	fmt.Fprintln(w, "rejection taxonomy")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  CATEGORY\tSTAGE\tCOUNT\tSHARE\tWHAT IT MEANS")
	for _, c := range a.Categories {
		fmt.Fprintf(tw, "  %s\t%s\t%d\t%.1f%%\t%s\n",
			c.Category, c.Stage, c.Count, c.Share*100, c.Category.Description())
	}
	tw.Flush()
	fmt.Fprintln(w)

	fmt.Fprintln(w, "verbatim examples")
	for _, c := range a.Categories {
		if c.Example == "" {
			continue
		}
		fmt.Fprintf(w, "  %s (reg %d)\n      %s\n", c.Category, c.ExampleRegistration,
			wrap(c.Example, 92, "      "))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "intent contestability, least headroom first")
	fmt.Fprintln(w, "  (headroom = champion margin - best rejected challenger's margin; negative means")
	fmt.Fprintln(w, "   a challenger already out-separated the incumbent and was stopped by another gate.")
	fmt.Fprintln(w, "   Challengers are compared against today's champion, not the one they faced.)")
	itw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(itw, "  INTENT\tREGS\tREJECTED AUTHORS\tCHAMP MARGIN\tBEST CHALLENGER\tHEADROOM")
	for _, s := range a.Intents {
		best := "-"
		if s.ClosestChallenger >= 0 {
			best = fmt.Sprintf("%.4f", s.ClosestChallenger)
		}
		note := ""
		if s.Locked {
			note = "  LOCKED"
		}
		fmt.Fprintf(itw, "  %s\t%d\t%d of %d\t%.4f\t%s\t%.4f%s\n",
			s.Intent, s.Registrations, s.RejectedAuthors, s.DistinctAuthors,
			s.ChampionMargin, best, s.Headroom, note)
	}
	itw.Flush()
	fmt.Fprintln(w)

	fmt.Fprintf(w, "cleared every published criterion and were still rejected on rank agreement: %d\n",
		len(a.BlockedOnlyByAgreement))
	for _, e := range a.BlockedOnlyByAgreement {
		fmt.Fprintf(w, "  reg %-6d %-26s margin %.6f vs champion %.6f, wins %d/%d\n",
			e.RegistrationID, e.IntentID, e.Eval.CandidateMargin, e.Eval.ChampionMargin,
			e.Eval.CandidateWins, e.Eval.ComparableCases)
	}
}

// RejectionsMarkdown renders a registry analysis as a Markdown report.
func RejectionsMarkdown(w io.Writer, a registry.Analysis) {
	fmt.Fprintln(w, "# Why scoring modules get rejected")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Source: `%s`\n\n", a.Source)
	fmt.Fprintf(w, "%d registrations; %d carry a verbatim `rejection_reason`.\n\n", a.Registrations, a.Rejected)

	fmt.Fprintln(w, "| status | registrations |")
	fmt.Fprintln(w, "| --- | ---: |")
	for _, s := range []string{"active", "superseded", "rejected", "deregistered", "pending"} {
		if n, ok := a.ByStatus[s]; ok {
			fmt.Fprintf(w, "| %s | %d |\n", s, n)
		}
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Rejection taxonomy")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| category | gate stage | count | share | what it means |")
	fmt.Fprintln(w, "| --- | --- | ---: | ---: | --- |")
	for _, c := range a.Categories {
		fmt.Fprintf(w, "| `%s` | %s | %d | %.1f%% | %s |\n",
			c.Category, c.Stage, c.Count, c.Share*100, c.Category.Description())
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "### Verbatim examples")
	fmt.Fprintln(w)
	for _, c := range a.Categories {
		if c.Example == "" {
			continue
		}
		fmt.Fprintf(w, "**`%s`** (registration %d)\n\n", c.Category, c.ExampleRegistration)
		fmt.Fprintf(w, "> %s\n\n", strings.ReplaceAll(c.Example, "\n", " "))
	}

	fmt.Fprintln(w, "## Which intents are contestable")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "`headroom` is the champion's margin minus the best rejected challenger's. A")
	fmt.Fprintln(w, "negative value means a challenger already out-separated the incumbent and was")
	fmt.Fprintln(w, "stopped by a different gate. Challengers are compared against today's champion,")
	fmt.Fprintln(w, "not necessarily the one they actually faced.")
	fmt.Fprintln(w, "A small headroom means someone has already come close; a champion margin of")
	fmt.Fprintln(w, "1.0000 means no separation improvement is arithmetically possible, so the")
	fmt.Fprintln(w, "intent cannot be taken on separation at all.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| intent | registrations | rejected authors | champion | champion margin | best challenger | headroom |")
	fmt.Fprintln(w, "| --- | ---: | ---: | ---: | ---: | ---: | ---: |")
	for _, s := range a.Intents {
		best := "-"
		if s.ClosestChallenger >= 0 {
			best = fmt.Sprintf("%.4f", s.ClosestChallenger)
		}
		locked := ""
		if s.Locked {
			locked = " **locked**"
		}
		fmt.Fprintf(w, "| `%s` | %d | %d of %d | %d | %.4f | %s | %.4f%s |\n",
			s.Intent, s.Registrations, s.RejectedAuthors, s.DistinctAuthors,
			s.ChampionID, s.ChampionMargin, best, s.Headroom, locked)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Cleared every published criterion, rejected anyway")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "%d registration(s) beat the champion on separation, matched or beat it on\n",
		len(a.BlockedOnlyByAgreement))
	fmt.Fprintln(w, "ordering, and cleared the self-match, spread and absolute-margin floors - and")
	fmt.Fprintln(w, "were still rejected, by the rank-agreement gate on real traffic. That gate is")
	fmt.Fprintln(w, "not in the published criteria, and it is the one that decides these cases.")
	fmt.Fprintln(w)
	if len(a.BlockedOnlyByAgreement) > 0 {
		fmt.Fprintln(w, "| registration | intent | margin | champion margin | wins | cases | reason |")
		fmt.Fprintln(w, "| ---: | --- | ---: | ---: | ---: | ---: | --- |")
		for _, e := range a.BlockedOnlyByAgreement {
			fmt.Fprintf(w, "| %d | `%s` | %.6f | %.6f | %d | %d | %s |\n",
				e.RegistrationID, e.IntentID, e.Eval.CandidateMargin, e.Eval.ChampionMargin,
				e.Eval.CandidateWins, e.Eval.ComparableCases,
				strings.ReplaceAll(e.RejectionReason, "\n", " "))
		}
		fmt.Fprintln(w)
	}
}
