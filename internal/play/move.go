package play

import (
	"cashbackmerge/internal/game"
	"fmt"
	"math"
	"math/rand/v2"
)

// ApplyMove applies a direction and spawns one tile only after a changed board.
// State must come from NewInitialState or a previous ApplyMove (rules must be validated).
func ApplyMove(state game.State, move game.Move, rules []game.SpawnRule, rng *rand.Rand) (game.State, bool, error) {
	if state.Finished || state.MovesUsed >= state.MovesLimit {
		return state, false, nil
	}

	board, gainedScore, changed, err := state.Board.Shift(move)
	if err != nil {
		return state, false, err
	}
	if !changed {
		return state, false, nil
	}

	if state.Score > math.MaxUint64-gainedScore {
		return state, false, fmt.Errorf("game score overflows uint64")
	}

	board, err = spawnTile(board, rules, rng)
	if err != nil {
		return state, false, fmt.Errorf("spawn after move: %w", err)
	}

	nextState := state
	nextState.Board = board
	nextState.Score += gainedScore
	nextState.MovesUsed++
	nextState.Finished = nextState.MovesUsed >= nextState.MovesLimit || !board.HasMoves()

	return nextState, true, nil
}
