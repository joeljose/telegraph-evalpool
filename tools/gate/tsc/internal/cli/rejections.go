package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/touchstone/tsc/internal/registry"
	"github.com/touchstone/tsc/internal/report"
)

// DefaultRegistryCache is where a fetched registry snapshot is kept, relative
// to the working directory.
const DefaultRegistryCache = ".cache/registry.json"

func rejectionsCmd(ctx context.Context, env *Env, args []string) error {
	fs := newFlagSet(env, "rejections",
		"tsc rejections [flags]",
		`Classify every rejection in the protocol's public scoring-module registry.

The registry carries, for every registration ever submitted, the eval
breakdown the node computed and the verbatim rejection_reason it emitted. That
makes it the ground truth for what the promotion gate really enforces - in
several places stricter than the published documentation - and a dataset in
its own right: it says which intents are contestable and which are locked.

The snapshot is cached on first fetch and reused afterwards, so repeat runs
touch no network. Use --refresh to re-download, --registry to point at a file
you already have, or --offline to fail rather than fetch.

The report ends with the count that matters most to a candidate author: how
many registrations cleared every published numeric criterion and were still
rejected, by the undocumented rank-agreement gate on real traffic.`)

	url := fs.String("url", registry.DefaultURL, "registry endpoint")
	path := fs.String("registry", "", "read a registry snapshot from this file instead of fetching")
	cache := fs.String("cache", DefaultRegistryCache, "where to cache a fetched snapshot")
	refresh := fs.Bool("refresh", false, "re-download even when the cache is present")
	offline := fs.Bool("offline", false, "never fetch; fail if no cached snapshot exists")
	out := fs.String("out", "", "write the Markdown report to this path")
	asJSON := fs.Bool("json", false, "emit the analysis as JSON")

	if _, err := parseArgs(fs, args); err != nil {
		return err
	}

	reg, err := loadRegistry(ctx, env, *path, *cache, *url, *refresh, *offline)
	if err != nil {
		return err
	}
	analysis := registry.Analyse(reg)

	if *out != "" {
		if err := writeFile(*out, func(f *os.File) error {
			report.RejectionsMarkdown(f, analysis)
			return nil
		}); err != nil {
			return err
		}
		fmt.Fprintf(env.Stderr, "wrote %s\n", *out)
	}
	if *asJSON {
		return report.JSON(env.Stdout, analysis)
	}
	report.RejectionsText(env.Stdout, analysis)
	return nil
}

// loadRegistry resolves a registry snapshot from an explicit file, the cache,
// or the network, in that order.
func loadRegistry(ctx context.Context, env *Env, path, cache, url string, refresh, offline bool) (*registry.Registry, error) {
	if path != "" {
		return registry.LoadFile(path)
	}
	if !refresh && cache != "" {
		if reg, err := registry.LoadFile(cache); err == nil {
			fmt.Fprintf(env.Stderr, "using cached registry %s (pass --refresh to re-download)\n", cache)
			return reg, nil
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(env.Stderr, "cached registry unusable (%v); re-fetching\n", err)
		}
	}
	if offline {
		return nil, fmt.Errorf("no usable registry snapshot at %s and --offline was set", cache)
	}
	fmt.Fprintf(env.Stderr, "fetching %s\n", url)
	return registry.Fetch(ctx, url, cache)
}
