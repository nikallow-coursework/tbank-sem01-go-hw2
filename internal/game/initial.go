package game

import (
	"fmt"
	"math/rand/v2"
)

// NewInitialState creates two tiles from a seed and validated campaign parameters.
func NewInitialState(size int, movesLimit uint64, rules []SpawnRule, seed uint64) (State, error) {
	board, err := NewBoard(size)
	if err != nil {
		return State{}, fmt.Errorf("boardSize: %w", err)
	}

	rng := rand.New(rand.NewPCG(seed, 1))
	for range 2 {
		board, err = spawnTile(board, rules, rng)
		if err != nil {
			return State{}, fmt.Errorf("initial tiles: %w", err)
		}
	}

	return State{
		Board: board, MovesLimit: movesLimit,
		MovesUsed: 0, Score: 0, Finished: false,
	}, nil
}
