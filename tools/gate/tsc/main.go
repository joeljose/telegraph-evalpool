// Command tsc is a toolkit for Telegraph Protocol scoring modules.
//
// It loads a module the way a validator does - wazero, zero imports,
// sandboxed, deadline-bounded - emulates the two-stage promotion gates the
// protocol runs before a module may take an intent, and attacks it with the
// strategies a dishonest miner would actually deploy, reporting how much
// cheating pays.
//
// Run `tsc --help` for the command list.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/touchstone/tsc/internal/cli"
)

func main() {
	// A corpus sweep can run for a long time; Ctrl-C must unwind the worker
	// pool and still emit whatever has been measured.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	os.Exit(cli.Main(ctx, cli.DefaultEnv(), os.Args[1:]))
}
