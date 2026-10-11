// Package main implements the Cashback Merge CLI application.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	configPath := flag.String("config", "", "campaign JSON file")
	seed := flag.Uint64("seed", 42, "seed for reproducible games")
	moves := flag.String("moves", "", "replay comma-separated UP,DOWN,LEFT,RIGHT instead of interactive play")
	flag.Parse()

	if err := run(*configPath, *seed, *moves, os.Stdin, os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
