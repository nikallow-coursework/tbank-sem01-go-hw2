// Package main implements the Cashback Merge CLI application.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
)

func main() {
	configPath := flag.String("config", "", "campaign JSON file")
	seed := flag.Uint64("seed", 42, "seed for reproducible games (random if omitted)")
	moves := flag.String("moves", "", "replay comma-separated UP,DOWN,LEFT,RIGHT instead of interactive play")
	flag.Parse()

	seedProvided := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedProvided = true
		}
	})
	if !seedProvided {
		*seed = rand.Uint64()
	}
	_, _ = fmt.Fprintf(os.Stderr, "seed=%d\n", *seed)

	if err := run(*configPath, *seed, *moves, os.Stdin, os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
