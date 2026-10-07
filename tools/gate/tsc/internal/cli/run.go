package cli

import (
	"context"
	"fmt"

	"github.com/touchstone/tsc/internal/report"
)

func runCmd(ctx context.Context, env *Env, args []string) error {
	fs := newFlagSet(env, "run",
		"tsc run <module.wasm> <question> <ground_truth> <miner_answer> [flags]",
		`Load a scoring module the way a validator does and call rank_answer once.

For each of the three strings tsc calls the module's own alloc, writes the
UTF-8 bytes into its exported memory at the returned offset, then calls
rank_answer with the six integers. The call runs under a deadline and a memory
cap; a trap, a hang or a NaN is reported, never silently swallowed.`)

	var sandbox sandboxFlags
	sandbox.register(fs)
	asJSON := fs.Bool("json", false, "emit the result as JSON")
	showExports := fs.Bool("exports", false, "also list the module's exports and imports")

	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 4 {
		fs.Usage()
		return ErrUsage
	}
	path, question, groundTruth, minerAnswer := pos[0], pos[1], pos[2], pos[3]

	mod, err := openModule(ctx, path, sandbox.config())
	if err != nil {
		return err
	}
	defer closeModule(ctx, mod)

	res, err := mod.Score(ctx, question, groundTruth, minerAnswer)
	if err != nil {
		return err
	}

	if *asJSON {
		payload := map[string]any{
			"module":     mod.Name(),
			"score":      res.Raw,
			"violation":  string(res.Violation),
			"elapsed_ns": res.Elapsed.Nanoseconds(),
		}
		if *showExports {
			payload["exports"] = mod.Exports()
			payload["imports"] = mod.Imports()
		}
		return report.JSON(env.Stdout, payload)
	}

	fmt.Fprintf(env.Stdout, "%.6f\n", res.Raw)
	if !res.Valid() {
		fmt.Fprintf(env.Stderr, "warning: %s - the protocol requires an f32 in [0, 1]\n", res.Violation)
	}
	if *showExports {
		fmt.Fprintf(env.Stdout, "\nmodule   %s (%d bytes)\n", mod.Name(), mod.Size())
		fmt.Fprintf(env.Stdout, "elapsed  %s\n", res.Elapsed.Round(1e3))
		fmt.Fprintln(env.Stdout, "exports")
		for _, e := range mod.Exports() {
			fmt.Fprintf(env.Stdout, "  %-22s %-7s %s\n", e.Name, e.Kind, e.Signature)
		}
		imports := mod.Imports()
		if len(imports) == 0 {
			fmt.Fprintln(env.Stdout, "imports  none (as the protocol requires)")
		} else {
			fmt.Fprintln(env.Stdout, "imports")
			for _, im := range imports {
				fmt.Fprintf(env.Stdout, "  %s\n", im)
			}
		}
	}
	return nil
}
