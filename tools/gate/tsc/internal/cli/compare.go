package cli

import (
	"context"

	"github.com/touchstone/tsc/internal/gates"
	"github.com/touchstone/tsc/internal/report"
)

func compareCmd(ctx context.Context, env *Env, args []string) error {
	fs := newFlagSet(env, "compare",
		"tsc compare <a.wasm> <b.wasm> --intent <ID> [flags]",
		`Run two scoring modules head to head over the same fixture set.

Reports each module's margin, wins, ties, worst self-match and score spread,
the Spearman correlation between their score vectors over the same answers,
and then applies the promotion rule with B as the incumbent: would A take the
intent from B? Ties go to the incumbent, so an exact match on margin or wins
is reported as TIE and blocks promotion.

Exit status is 0 when A would be promoted, 1 when B keeps the intent.`)

	var sandbox sandboxFlags
	var fx fixtureFlags
	sandbox.register(fs)
	fx.register(fs, true)
	asJSON := fs.Bool("json", false, "emit the comparison as JSON")

	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		fs.Usage()
		return ErrUsage
	}

	set, err := fx.load(env)
	if err != nil {
		return err
	}
	cfg := sandbox.config()

	a, err := openModule(ctx, pos[0], cfg)
	if err != nil {
		return err
	}
	defer closeModule(ctx, a)

	b, err := openModule(ctx, pos[1], cfg)
	if err != nil {
		return err
	}
	defer closeModule(ctx, b)

	cmp, err := gates.Compare(ctx, a, b, set, fx.intent)
	if err != nil {
		return err
	}

	if *asJSON {
		if err := report.JSON(env.Stdout, cmp); err != nil {
			return err
		}
	} else {
		report.Compare(env.Stdout, cmp)
	}
	if !cmp.Promoted {
		return errGateFailed
	}
	return nil
}
