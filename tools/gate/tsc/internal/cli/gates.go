package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/touchstone/tsc/internal/corpus"
	"github.com/touchstone/tsc/internal/gates"
	"github.com/touchstone/tsc/internal/report"
	"github.com/touchstone/tsc/internal/runner"
)

func gatesCmd(ctx context.Context, env *Env, args []string) error {
	fs := newFlagSet(env, "gates",
		"tsc gates <module.wasm> --intent <ID> [flags]",
		`Emulate the protocol's two-stage promotion check and print the breakdown.

Stage 1 is structural: zero imports, the three required exports with the right
signatures, a blank answer scoring exactly 0, a correct answer beating an
unrelated one, and survival of hostile input up to 8 MB (emoji, CJK, RTL,
invalid UTF-8, NUL bytes, deeply nested JSON).

Stage 2 is the beat-the-champion benchmark:

  worst_self_match >= 0.75      score_stddev > 0.05
  candidate_margin >= 0.15 and >= champion_margin
  candidate_wins   >= champion_wins
  spearman rho     >= 0.60 against a reference module

Ties go to the incumbent: matching the champion exactly on margin or wins is a
REJECT, and is reported as TIE rather than PASS.

The incumbent baseline comes from --champion (evaluated live, and also used as
the rank-agreement reference), from --champion-margin/--champion-wins, or from
a corpus manifest via --manifest. With none of those the comparative checks are
reported as WARN, because there is nothing real to compare against.`)

	var sandbox sandboxFlags
	var fx fixtureFlags
	sandbox.register(fs)
	fx.register(fs, true)

	championPath := fs.String("champion", "",
		"incumbent module to evaluate on the same fixtures and rank-correlate against")
	championMargin := fs.Float64("champion-margin", -1,
		"incumbent's recorded candidate_margin (-1 = unknown)")
	championWins := fs.Int("champion-wins", -1,
		"incumbent's recorded candidate_wins (-1 = unknown)")
	manifestPath := fs.String("manifest", "",
		"corpus manifest.json to read the intent's champion eval from")
	maxProbe := fs.Int("max-probe-bytes", gates.DefaultMaxProbeBytes,
		"largest adversarial payload Stage 1 sends")
	historicalPath := fs.String("historical", "",
		"recorded traffic for the rank-agreement gate: JSON rows of "+
			"{intent, question, ground_truth, answer, miner}")
	budget := fs.Duration("budget", gates.FixtureGateBudget,
		"wall-clock budget for the whole evaluation, module load included")
	skipStructural := fs.Bool("skip-structural", false, "run Stage 2 only")
	asJSON := fs.Bool("json", false, "emit the report as JSON")

	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		fs.Usage()
		return ErrUsage
	}

	set, err := fx.load(env)
	if err != nil {
		return err
	}

	var historical []gates.HistoricalRow
	if *historicalPath != "" {
		if historical, err = gates.LoadHistorical(*historicalPath, fx.intent); err != nil {
			return err
		}
	}

	cfg := sandbox.config()
	mod, err := openModule(ctx, pos[0], cfg)
	if err != nil {
		// A module that never compiles still deserves the structured answer
		// the node would give, naming the failure class and its remedy.
		rep := gates.LoadFailureReport(filepath.Base(pos[0]), fx.intent, err)
		if *asJSON {
			if jerr := report.JSON(env.Stdout, rep); jerr != nil {
				return jerr
			}
		} else {
			report.Gates(env.Stdout, rep)
		}
		return errGateFailed
	}
	defer closeModule(ctx, mod)

	champ, champMod, err := resolveChampion(ctx, cfg, *championPath, *manifestPath,
		fx.intent, *championMargin, *championWins)
	if err != nil {
		return err
	}
	defer closeModule(ctx, champMod)

	if champMod != nil {
		// Measure the incumbent on the very fixtures the candidate is judged
		// on, rather than trusting a number recorded against a different set.
		ev, err := gates.Evaluate(ctx, champMod, set)
		if err != nil {
			return fmt.Errorf("evaluate champion: %w", err)
		}
		champ.Margin, champ.Wins = ev.Margin, ev.Wins
	}

	rep, err := gates.Run(ctx, mod, set, gates.Options{
		Intent:         fx.intent,
		Champion:       champ,
		Historical:     historical,
		MaxProbeBytes:  *maxProbe,
		Budget:         *budget,
		SkipStructural: *skipStructural,
	})
	if err != nil {
		return err
	}

	if *asJSON {
		if err := report.JSON(env.Stdout, rep); err != nil {
			return err
		}
	} else {
		report.Gates(env.Stdout, rep)
	}
	if !rep.Promoted {
		return errGateFailed
	}
	return nil
}

// resolveChampion assembles the incumbent baseline from whichever source the
// user supplied. The returned module, when non-nil, is the caller's to close.
func resolveChampion(ctx context.Context, cfg runner.Config, path, manifestPath, intent string,
	margin float64, wins int,
) (gates.Champion, *runner.Module, error) {
	champ := gates.Champion{}

	if manifestPath != "" && intent != "" {
		man, err := corpus.Load(manifestPath)
		if err != nil {
			return champ, nil, err
		}
		entry, ok := man.Champion(strings.ToUpper(intent))
		if !ok {
			return champ, nil, fmt.Errorf("manifest %s has no champion for intent %s", manifestPath, intent)
		}
		if entry.Eval == nil {
			return champ, nil, fmt.Errorf("champion registration %d for %s has no recorded eval",
				entry.RegistrationID, intent)
		}
		champ = gates.Champion{
			Source: fmt.Sprintf("manifest reg %d", entry.RegistrationID),
			Margin: entry.Eval.CandidateMargin,
			Wins:   entry.Eval.CandidateWins,
			Known:  true,
		}
	}

	// Explicit numbers win over the manifest.
	if margin >= 0 {
		champ.Margin, champ.Known = margin, true
		champ.Source = "--champion-margin"
	}
	if wins >= 0 {
		champ.Wins, champ.Known = wins, true
		if champ.Source == "" || champ.Source == "--champion-margin" {
			champ.Source = "explicit flags"
		}
	}

	if path == "" {
		return champ, nil, nil
	}

	// A live champion module supersedes everything: its numbers are measured
	// on the very fixtures the candidate is being judged on.
	mod, err := openModule(ctx, path, cfg)
	if err != nil {
		return champ, nil, err
	}
	champ.Module = mod
	champ.Source = mod.Name()
	champ.Known = true
	return champ, mod, nil
}
