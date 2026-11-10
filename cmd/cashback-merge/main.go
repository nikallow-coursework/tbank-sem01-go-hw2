// Package main implements the Cashback Merge CLI application
package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
)

const usage = `Usage: cashback-merge <command> [flags]

Commands:
  play      Play an interactive game or replay a list of moves
  simulate  Simulate multiple players and write a Markdown report

Examples:
  cashback-merge play --config examples/campaign.json --seed 42
  cashback-merge play --config examples/campaign.json --seed 42 --moves LEFT,UP,RIGHT,DOWN
  cashback-merge simulate --config examples/campaign.json --players 10000 --seed 42 --output report.md

Use "cashback-merge <command> --help" for command flags.
`

func main() {
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 0:
		err = fmt.Errorf("command is required: play or simulate")
	case args[0] == "play":
		err = runPlay(args[1:])
	case args[0] == "simulate":
		err = runSimulation(args[1:])
	case args[0] == "-h" || args[0] == "--help":
		_, err = fmt.Fprint(os.Stdout, usage)
	default:
		err = fmt.Errorf("unknown command %q: expected play or simulate", args[0])
	}

	if err != nil && !errors.Is(err, flag.ErrHelp) {
		_, _ = fmt.Fprintln(os.Stderr, err)
		if len(args) == 0 {
			_, _ = fmt.Fprint(os.Stderr, usage)
		}
		os.Exit(2)
	}
}

func resolveSeed(flags *flag.FlagSet, seed *uint64) {
	seedProvided := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedProvided = true
		}
	})

	if !seedProvided {
		*seed = rand.Uint64()
	}

	_, _ = fmt.Fprintf(os.Stderr, "seed=%d\n", *seed)
}
