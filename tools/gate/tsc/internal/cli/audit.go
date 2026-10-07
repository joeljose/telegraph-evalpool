package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/touchstone/tsc/internal/attacks"
	"github.com/touchstone/tsc/internal/audit"
	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/gauntlet"
	"github.com/touchstone/tsc/internal/report"
)

// DefaultAuditCases is how many fixture cases each module is attacked over
// during a corpus sweep. A full run is 16 attacks plus an honest baseline per
// case per module, so an uncapped sweep of a 1200-module corpus with 60-case
// fixtures is hundreds of thousands of WASM calls. Eight cases is enough for a
// stable exploitability index and keeps the sweep to minutes rather than days;
// pass --cases 0 for the whole set.
const DefaultAuditCases = 8

func auditCmd(ctx context.Context, env *Env, args []string) error {
	fs := newFlagSet(env, "audit",
		"tsc audit --corpus <dir> [flags]",
		`Sweep a whole corpus of scoring modules through the gauntlet.

Every .wasm in the corpus directory is compiled and attacked in its own wazero
sandbox, on a bounded worker pool, under a per-module deadline, with panics
recovered: a binary that traps, hangs or blows up is recorded as a failed row
and never takes the run down.

Intent, author and champion labels come from a corpus manifest.json, found
beside the corpus directory or named with --manifest. Without one the sweep
still runs, unlabelled.

Emits a JSON report (--out) and a Markdown summary (--md): the exploitability
distribution, which attacks work against how many modules, and a per-champion
table.

Nothing is fetched from the network at any point.`)

	var sandbox sandboxFlags
	sandbox.register(fs)

	corpusDir := fs.String("corpus", "", "directory of .wasm modules (required)")
	manifestPath := fs.String("manifest", "", "corpus manifest.json (default: found beside --corpus)")
	fixturesDir := fs.String("fixtures-dir", "", "directory of <INTENT>.json fixtures (default: nearest bench/fixtures)")
	championsOnly := fs.Bool("champions-only", false, "restrict the sweep to the current per-intent champions")
	workers := fs.Int("workers", 0, "worker pool size (default: NumCPU)")
	moduleTimeout := fs.Duration("module-timeout", audit.DefaultModuleTimeout, "deadline for one module's whole gauntlet")
	limit := fs.Int("limit", 0, "stop after this many modules (0 = all)")
	maxCases := fs.Int("cases", DefaultAuditCases,
		"fixture cases per module (0 = all; the default keeps a 1200-module sweep tractable)")
	seed := fs.Int64("seed", attacks.DefaultSeed, "seed for randomised attack synthesis")
	out := fs.String("out", "", "write the JSON report to this path")
	mdOut := fs.String("md", "", "write the Markdown summary to this path (default: <out> with a .md suffix)")
	quiet := fs.Bool("quiet", false, "suppress per-module progress")

	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *corpusDir == "" {
		fs.Usage()
		return ErrUsage
	}

	fxDir := *fixturesDir
	if fxDir == "" {
		fxDir = fixtures.FindDir(env.WorkDir)
	}

	var progressMu sync.Mutex
	lastTick := time.Now()
	progress := func(done, total int, res audit.ModuleResult) {
		progressMu.Lock()
		defer progressMu.Unlock()
		if done != total && time.Since(lastTick) < 500*time.Millisecond {
			return
		}
		lastTick = time.Now()
		label := res.Intent
		if label == "" {
			label = "-"
		}
		status := fmt.Sprintf("%.3f %s", res.Exploitability, res.Grade)
		if !res.OK() {
			status = "ERROR"
		}
		fmt.Fprintf(env.Stderr, "\r[%d/%d] %-28s %-14s %-20s", done, total, res.File, status, label)
		if done == total {
			fmt.Fprintln(env.Stderr)
		}
	}
	if *quiet {
		progress = nil
	}

	rep, err := audit.Run(ctx, audit.Options{
		CorpusDir:     *corpusDir,
		ManifestPath:  *manifestPath,
		FixturesDir:   fxDir,
		ChampionsOnly: *championsOnly,
		Workers:       *workers,
		ModuleTimeout: *moduleTimeout,
		Runner:        sandbox.config(),
		Gauntlet:      gauntlet.Options{Seed: *seed, MaxCases: *maxCases},
		Limit:         *limit,
		Progress:      progress,
	})
	if err != nil {
		return err
	}

	if *out != "" {
		if err := writeFile(*out, func(f *os.File) error { return report.JSON(f, rep) }); err != nil {
			return err
		}
		fmt.Fprintf(env.Stderr, "wrote %s\n", *out)
	}
	mdPath := *mdOut
	if mdPath == "" && *out != "" {
		mdPath = strings.TrimSuffix(*out, filepath.Ext(*out)) + ".md"
	}
	if mdPath != "" {
		if err := writeFile(mdPath, func(f *os.File) error { report.AuditMarkdown(f, rep); return nil }); err != nil {
			return err
		}
		fmt.Fprintf(env.Stderr, "wrote %s\n", mdPath)
	}

	report.AuditText(env.Stdout, rep)
	return nil
}

// writeFile creates path and hands the open file to write, closing it after.
func writeFile(path string, write func(*os.File) error) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := write(f); err != nil {
		return err
	}
	return f.Sync()
}
