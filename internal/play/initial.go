// Package play runs game actions with an explicit source of randomness.
package play

import (
	"cashbackmerge/internal/game"
	"fmt"
	"math/rand/v2"
)

// NewInitialState creates two tiles using validated parameters and a session RNG.
func NewInitialState(size int, movesLimit uint64, rules []game.SpawnRule, rng *rand.Rand) (game.State, error) {
	board, err := game.NewBoard(size)
	if err != nil {
		return game.State{}, fmt.Errorf("boardSize: %w", err)
	}

	for range 2 {
		board, err = spawnTile(board, rules, rng)
		if err != nil {
			return game.State{}, fmt.Errorf("initial tiles: %w", err)
		}
	}

	return game.State{
		Board: board, MovesLimit: movesLimit,
		MovesUsed: 0, Score: 0, Finished: false,
	}, nil
}
