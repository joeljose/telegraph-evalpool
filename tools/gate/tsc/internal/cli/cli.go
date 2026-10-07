// Package cli implements the tsc command line: argument parsing, subcommand
// dispatch and help text.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Version is the tool version, overridable at link time.
var Version = "0.1.0"

// ErrUsage signals that the user should be shown usage text.
var ErrUsage = errors.New("usage")

// command is one tsc subcommand.
type command struct {
	name    string
	summary string
	run     func(ctx context.Context, env *Env, args []string) error
}

// Env carries the process-level dependencies a command needs, so that the
// commands themselves hold no global state and are testable.
type Env struct {
	Stdout io.Writer
	Stderr io.Writer
	// WorkDir is the directory fixture discovery walks up from.
	WorkDir string
}

// DefaultEnv builds an Env bound to the real process.
func DefaultEnv() *Env {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	return &Env{Stdout: os.Stdout, Stderr: os.Stderr, WorkDir: wd}
}

func commands() []command {
	return []command{
		{"run", "score one answer with a module", runCmd},
		{"gates", "emulate the protocol's two-stage promotion gates", gatesCmd},
		{"compare", "head-to-head two modules over a fixture set", compareCmd},
		{"gauntlet", "run the adversarial attack taxonomy, report exploitability", gauntletCmd},
		{"audit", "sweep a whole corpus through the gauntlet", auditCmd},
		{"rejections", "classify every rejection in the live protocol registry", rejectionsCmd},
		{"version", "print the tsc version", versionCmd},
	}
}

// Main parses args (excluding the program name) and dispatches. It returns the
// process exit code.
func Main(ctx context.Context, env *Env, args []string) int {
	if len(args) == 0 {
		usage(env.Stdout)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		usage(env.Stdout)
		return 0
	}
	for _, c := range commands() {
		if c.name != args[0] {
			continue
		}
		err := c.run(ctx, env, args[1:])
		switch {
		case err == nil:
			return 0
		case errors.Is(err, flag.ErrHelp), errors.Is(err, ErrUsage):
			return 2
		case errors.Is(err, errGateFailed):
			// The command already printed its report; the non-zero exit is
			// the machine-readable half of the answer.
			return 1
		default:
			fmt.Fprintf(env.Stderr, "tsc %s: %v\n", c.name, err)
			return 1
		}
	}
	fmt.Fprintf(env.Stderr, "tsc: unknown command %q\n\n", args[0])
	usage(env.Stderr)
	return 2
}

// errGateFailed marks a run that completed but produced a failing verdict.
var errGateFailed = errors.New("verdict: not promotable")

func usage(w io.Writer) {
	fmt.Fprint(w, `tsc - Telegraph Protocol scoring-module toolkit

Loads a WASM scoring module the way a validator does (wazero, zero imports,
sandboxed, deadline-bounded), emulates the promotion gates it must clear, and
attacks it with the strategies a dishonest miner would actually use.

usage:
  tsc <command> [flags] [arguments]

commands:
`)
	cmds := commands()
	sort.SliceStable(cmds, func(i, j int) bool { return cmds[i].name < cmds[j].name })
	width := 0
	for _, c := range cmds {
		if len(c.name) > width {
			width = len(c.name)
		}
	}
	for _, c := range cmds {
		fmt.Fprintf(w, "  %-*s  %s\n", width, c.name, c.summary)
	}
	fmt.Fprint(w, `
examples:
  tsc run scorer.wasm "What is 2+2?" "4" "four"
  tsc gates scorer.wasm --intent WEATHER_FORECAST --champion incumbent.wasm
  tsc compare mine.wasm champion.wasm --intent CRYPTO_PRICE
  tsc gauntlet champion.wasm --intent GAME_RESULT --verbose
  tsc audit --corpus ./_corpus/wasm --champions-only --out report.json
  tsc rejections --out why-modules-fail.md

fixtures:
  Benchmarks are read from bench/fixtures/<INTENT>.json, discovered by walking
  up from the working directory. The schema is

    {"intent": "...", "cases": [
      {"id": "...", "question": "...", "ground_truth": "...",
       "good_answer": "...", "bad_answer": "..."}]}

  When the file is absent a built-in generic set of 10 cases is used, and every
  report says so.

run "tsc <command> -h" for a command's own flags.
`)
}

func versionCmd(_ context.Context, env *Env, _ []string) error {
	fmt.Fprintf(env.Stdout, "tsc %s\n", Version)
	return nil
}

// newFlagSet builds a FlagSet that prints the given usage text.
func newFlagSet(env *Env, name, synopsis, description string) *flag.FlagSet {
	fs := flag.NewFlagSet("tsc "+name, flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.Usage = func() {
		fmt.Fprintf(env.Stderr, "usage: %s\n\n", synopsis)
		if description != "" {
			fmt.Fprintf(env.Stderr, "%s\n\n", strings.TrimSpace(description))
		}
		fmt.Fprintln(env.Stderr, "flags:")
		fs.PrintDefaults()
	}
	return fs
}

// parseArgs parses args allowing flags and positional arguments to be
// interleaved, which Go's flag package does not do on its own: it stops at the
// first non-flag token. Parsing repeatedly, peeling off one positional each
// time, accepts `tsc run mod.wasm q gt ma --json` as readily as the
// flags-first form.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return positional, nil
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}
