// Package simulation runs automatic games and aggregates their results.
package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/play"
	"fmt"
	"math/rand/v2"
)

// Play runs one game using a validated config and a move selection function
func Play(config campaign.Config, seed uint64, choose func(game.Board, *rand.Rand) (game.Move, bool, error)) (game.State, error) {
	// Strategy draws must not advance the tile spawning sequence.
	spawnRNG := rand.New(rand.NewPCG(seed, 1))
	moveRNG := rand.New(rand.NewPCG(seed, 2))

	state, err := play.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, spawnRNG)
	if err != nil {
		return game.State{}, err
	}

	for !state.Finished {
		move, available, err := choose(state.Board, moveRNG)
		if err != nil {
			return game.State{}, fmt.Errorf("choose move: %w", err)
		}
		if !available {
			state.Finished = true
			break
		}

		next, changed, err := play.ApplyMove(state, move, config.SpawnRules, spawnRNG)
		if err != nil {
			return game.State{}, err
		}
		if !changed {
			return game.State{}, fmt.Errorf("strategy selected unavailable move %q", move)
		}

		state = next
	}

	return state, nil
}
