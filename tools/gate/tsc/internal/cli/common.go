package cli

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/runner"
)

// sandboxFlags are the flags every module-executing command shares.
type sandboxFlags struct {
	timeout       time.Duration
	memoryPages   uint
	interpreter   bool
	reuseInstance bool
}

func (s *sandboxFlags) register(fs *flag.FlagSet) {
	fs.DurationVar(&s.timeout, "timeout", runner.DefaultTimeout,
		"per-call deadline for rank_answer, including instantiation")
	fs.UintVar(&s.memoryPages, "memory-pages", uint(runner.DefaultMemoryLimitPages),
		"linear-memory cap in 64 KiB WASM pages")
	fs.BoolVar(&s.interpreter, "interpreter", false,
		"use wazero's interpreter instead of the optimising compiler")
	fs.BoolVar(&s.reuseInstance, "reuse-instance", false,
		"reuse one module instance across calls (faster for multi-MB modules, "+
			"but the protocol promises a module fresh memory per call)")
}

func (s *sandboxFlags) config() runner.Config {
	return runner.Config{
		Timeout:          s.timeout,
		MemoryLimitPages: uint32(s.memoryPages),
		Interpreter:      s.interpreter,
		ReuseInstance:    s.reuseInstance,
	}
}

// fixtureFlags are the flags that select a benchmark set.
type fixtureFlags struct {
	intent   string
	file     string
	dir      string
	maxCases int
}

func (f *fixtureFlags) register(fs *flag.FlagSet, withIntent bool) {
	if withIntent {
		fs.StringVar(&f.intent, "intent", "",
			"canonical intent id, e.g. WEATHER_FORECAST; selects bench/fixtures/<INTENT>.json")
	}
	fs.StringVar(&f.file, "fixtures", "",
		"explicit fixture file, overriding intent-based lookup")
	fs.StringVar(&f.dir, "fixtures-dir", "",
		"directory holding <INTENT>.json fixture files (default: nearest bench/fixtures)")
	fs.IntVar(&f.maxCases, "cases", 0,
		"cap the number of fixture cases used (0 = all)")
}

// load resolves the fixture set, falling back to the built-in generic cases.
func (f *fixtureFlags) load(env *Env) (fixtures.Set, error) {
	dir := f.dir
	if dir == "" {
		dir = fixtures.FindDir(env.WorkDir)
	}
	set, err := fixtures.Load(dir, f.intent, f.file)
	if err != nil {
		return fixtures.Set{}, err
	}
	if f.intent != "" {
		set.Intent = f.intent
	}
	if set.IsBuiltin() && f.intent != "" {
		// Silently scoring a module against generic fixtures while labelling
		// the output with its intent is how a report ends up making a claim
		// about a module it never tested properly.
		fmt.Fprintln(env.Stderr,
			"warning: no fixture file for "+f.intent+" (looked in "+orNone(dir)+");")
		fmt.Fprintln(env.Stderr,
			"         using the built-in generic set. Findings below are NOT specific to "+
				f.intent+";")
		fmt.Fprintln(env.Stderr,
			"         pass --fixtures <file> for a verdict that describes this intent.")
	}
	return set.Limit(f.maxCases), nil
}

// orNone renders an empty search path readably.
func orNone(dir string) string {
	if dir == "" {
		return "no bench/fixtures directory found"
	}
	return dir
}

// openModule compiles a module, wrapping the error with the path.
func openModule(ctx context.Context, path string, cfg runner.Config) (*runner.Module, error) {
	mod, err := runner.Open(ctx, path, cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return mod, nil
}

// closeModule releases a module, ignoring a cancelled parent context so that
// cleanup still runs after an interrupt.
func closeModule(ctx context.Context, mod *runner.Module) {
	if mod != nil {
		_ = mod.Close(context.WithoutCancel(ctx))
	}
}
