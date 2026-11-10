package game

import (
	"fmt"
	"math"
)

func mergeLine(line []Tile) ([]Tile, uint64, error) {
	compact := make([]Tile, 0, len(line))
	for _, tile := range line {
		if tile.Cashback != 0 {
			compact = append(compact, tile)
		}
	}

	res := make([]Tile, len(line))
	write := 0
	var score uint64

	for read := 0; read < len(compact); read++ {
		value := compact[read].Cashback
		if read+1 < len(compact) && compact[read+1].Cashback == value {
			if uint64(value) > math.MaxUint64/2 {
				return nil, 0, fmt.Errorf("merged cashback overflows uint64")
			}

			value *= 2
			if score > math.MaxUint64-uint64(value) {
				return nil, 0, fmt.Errorf("merge score overflows uint64")
			}

			score += uint64(value)
			read++
		}

		res[write] = Tile{Cashback: value}
		write++
	}

	return res, score, nil
}
