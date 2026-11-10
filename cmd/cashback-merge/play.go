package main

import (
	"flag"
	"fmt"
	"os"
)

func runPlay(args []string) error {
	flags := flag.NewFlagSet("play", flag.ContinueOnError)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage: cashback-merge play --config <file> [flags]\n\nPlay an interactive game, or use --moves to replay a list of moves.\n\nFlags:")
		flags.PrintDefaults()
	}
	configPath := flags.String("config", "", "campaign JSON file (required)")
	seed := flags.Uint64("seed", 0, "seed for reproducible games (random if omitted; printed to stderr)")
	moves := flags.String("moves", "", "replay comma-separated UP,DOWN,LEFT,RIGHT instead of interactive play")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}

	resolveSeed(flags, seed)
	return run(*configPath, *seed, *moves, os.Stdin, os.Stdout)
}
