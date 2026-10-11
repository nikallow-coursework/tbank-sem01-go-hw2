package play

import (
	"cashbackmerge/internal/game"
	"fmt"
	"math/rand/v2"
)

func spawnTile(board game.Board, rules []game.SpawnRule, rng *rand.Rand) (game.Board, error) {
	var empty []game.Position
	for index, tile := range board.Cells() {
		if tile.Cashback == 0 {
			empty = append(empty, game.Position{Row: index / board.Size(), Col: index % board.Size()})
		}
	}
	if len(empty) == 0 {
		return game.Board{}, fmt.Errorf("cannot spawn a tile: board is full")
	}

	var total uint64
	for _, rule := range rules {
		total += rule.Weight
	}
	position := empty[rng.IntN(len(empty))]
	cashback := pickCashback(rules, rng.Uint64N(total))

	return board.WithTile(position, game.Tile{Cashback: cashback})
}

func pickCashback(rules []game.SpawnRule, ticket uint64) game.Cashback {
	var cashback game.Cashback

	for _, rule := range rules {
		if ticket < rule.Weight {
			cashback = rule.Cashback
			break
		}
		ticket -= rule.Weight
	}

	return cashback
}
