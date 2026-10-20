package main

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/report"
	"cashbackmerge/internal/simulation"
	"flag"
	"fmt"
	"os"
)

func runSimulation(args []string) error {
	flags := flag.NewFlagSet("simulate", flag.ContinueOnError)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage: cashback-merge simulate --config <file> --players <count> [flags]\n\nSimulate multiple players and write a Markdown report.\n\nFlags:")
		flags.PrintDefaults()
	}
	configPath := flags.String("config", "", "campaign JSON file (required)")
	players := flags.Uint64("players", 0, "number of players (required, positive)")
	strategy := flags.String("strategy", "random", "move selection strategy (supported: random)")
	seed := flags.Uint64("seed", 0, "master seed (random if omitted)")
	output := flags.String("output", "report.md", "Markdown report file (overwritten if it exists)")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}

	if *configPath == "" {
		return fmt.Errorf("config is required")
	}

	if *output == "" {
		return fmt.Errorf("output must not be empty")
	}

	config, err := campaign.LoadFile(*configPath)
	if err != nil {
		return err
	}

	resolveSeed(flags, seed)
	result, err := simulation.Run(config, simulation.Options{Players: *players, Seed: *seed, Strategy: *strategy})
	if err != nil {
		return err
	}

	if writeErr := os.WriteFile(*output, []byte(report.Markdown(result)), 0o600); writeErr != nil {
		return fmt.Errorf("write report %q: %w", *output, writeErr)
	}

	_, err = fmt.Fprintf(os.Stdout, "report=%s\n", *output)
	return err
}
