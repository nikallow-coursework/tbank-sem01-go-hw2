// Package strategy chooses moves without spawning tiles.
package strategy

import (
	"cashbackmerge/internal/game"
	"math/rand/v2"
)

// Random selects uniformly among directions that change the board.
func Random(board game.Board, rng *rand.Rand) (game.Move, bool, error) {
	var available []game.Move
	for _, move := range []game.Move{game.Up, game.Down, game.Left, game.Right} {
		_, _, changed, err := board.Shift(move)
		if err != nil {
			return "", false, err
		}

		if changed {
			available = append(available, move)
		}
	}

	if len(available) == 0 {
		return "", false, nil
	}

	return available[rng.IntN(len(available))], true, nil
}
