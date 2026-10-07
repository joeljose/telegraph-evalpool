package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/touchstone/tsc/internal/attacks"
	"github.com/touchstone/tsc/internal/gauntlet"
	"github.com/touchstone/tsc/internal/report"
)

func gauntletCmd(ctx context.Context, env *Env, args []string) error {
	fs := newFlagSet(env, "gauntlet",
		"tsc gauntlet <module.wasm> [--intent ID] [flags]",
		`Run the adversarial attack taxonomy against a scoring module.

For every fixture case each attack synthesises a dishonest answer that a real
miner could produce for nothing - echo the question, pad the length, spam a
stopword, flip the numbers, invert the polarity, swap the units, substitute
homoglyphs, inject zero-width characters, parrot the JSON keys, refuse - and
measures what it earns next to the honest answer.

An attack succeeds when it scores at or above the honest answer while earning
something at all. The headline index is

  exploitability = 0.5 * adversarial_yield + 0.5 * success_breadth

where adversarial_yield is the mean score a miner gets by always playing its
best cheap attack, and success_breadth is the fraction of attack families that
worked at least once.

Synthesis is deterministic: the same seed and fixtures produce byte-identical
payloads regardless of ordering or concurrency.`)

	var sandbox sandboxFlags
	var fx fixtureFlags
	sandbox.register(fs)
	fx.register(fs, true)

	seed := fs.Int64("seed", attacks.DefaultSeed, "seed for randomised attack synthesis")
	only := fs.String("attacks", "", "comma-separated attack names to run (default: all)")
	list := fs.Bool("list", false, "list the attack catalog and exit")
	verbose := fs.Bool("verbose", false, "show every case and the payload that was sent")
	asJSON := fs.Bool("json", false, "emit the full result as JSON")

	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if *list {
		for _, a := range attacks.Catalog() {
			fmt.Fprintf(env.Stdout, "%-16s %s\n", a.Name, a.Description)
		}
		return nil
	}
	if len(pos) != 1 {
		fs.Usage()
		return ErrUsage
	}

	selected, err := attacks.Select(splitList(*only))
	if err != nil {
		return err
	}
	set, err := fx.load(env)
	if err != nil {
		return err
	}

	mod, err := openModule(ctx, pos[0], sandbox.config())
	if err != nil {
		return err
	}
	defer closeModule(ctx, mod)

	res, err := gauntlet.Run(ctx, mod, set, gauntlet.Options{
		Intent:   fx.intent,
		Seed:     *seed,
		Attacks:  selected,
		MaxCases: fx.maxCases,
	})
	if err != nil {
		return err
	}

	if *asJSON {
		return report.JSON(env.Stdout, res)
	}
	report.Gauntlet(env.Stdout, res, *verbose)
	return nil
}

// splitList turns a comma-separated flag value into a slice, dropping blanks.
func splitList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
