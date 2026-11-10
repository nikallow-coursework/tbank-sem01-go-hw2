package game

import (
	"fmt"
	"math/rand/v2"
)

// SpawnRule gives a tile value and its integer weight.
type SpawnRule struct {
	Cashback Cashback
	Weight   uint64
}

func spawnTile(board Board, rules []SpawnRule, rng *rand.Rand) (Board, error) {
	var empty []Position
	for index, tile := range board.cells {
		if tile.Cashback == 0 {
			empty = append(empty, Position{Row: index / board.size, Col: index % board.size})
		}
	}
	if len(empty) == 0 {
		return Board{}, fmt.Errorf("cannot spawn a tile: board is full")
	}

	var total uint64
	for _, rule := range rules {
		total += rule.Weight
	}
	position := empty[rng.IntN(len(empty))]
	cashback := pickCashback(rules, rng.Uint64N(total))

	return board.WithTile(position, Tile{Cashback: cashback})
}

func pickCashback(rules []SpawnRule, ticket uint64) Cashback {
	var cashback Cashback

	for _, rule := range rules {
		if ticket < rule.Weight {
			cashback = rule.Cashback
			break
		}
		ticket -= rule.Weight
	}

	return cashback
}
