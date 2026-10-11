package game

import (
	"fmt"
	"math"
)

// Move is a direction supplied to the engine.
type Move string

// Supported move directionsL
const (
	Left  Move = "LEFT"
	Right Move = "RIGHT"
	Up    Move = "UP"
	Down  Move = "DOWN"
)

// Shift returns the moved board, score gain and whether the board changed.
func (b Board) Shift(move Move) (Board, uint64, bool, error) {
	size := b.size

	var firstLineIndex, lineStep, cellStep int

	switch move {
	case Left:
		firstLineIndex, lineStep, cellStep = 0, size, 1
	case Right:
		firstLineIndex, lineStep, cellStep = size-1, size, -1
	case Up:
		firstLineIndex, lineStep, cellStep = 0, 1, size
	case Down:
		firstLineIndex, lineStep, cellStep = (size-1)*size, 1, -size
	default:
		return b, 0, false, fmt.Errorf("unknown move %q", move)
	}

	nextBoard := Board{
		size:  size,
		cells: make([]Tile, len(b.cells)),
	}
	lineTiles := make([]Tile, size)

	var totalScore uint64
	changed := false

	for lineIndex := range size {
		lineStartIndex := firstLineIndex + lineIndex*lineStep

		// Read cells starting from the movement direction
		for cellIndex := range size {
			boardIndex := lineStartIndex + cellIndex*cellStep
			lineTiles[cellIndex] = b.cells[boardIndex]
		}

		mergedLine, gainedScore, err := mergeLine(lineTiles)
		if err != nil {
			return b, 0, false, fmt.Errorf("merge line %d: %w", lineIndex, err)
		}

		if totalScore > math.MaxUint64-gainedScore {
			return b, 0, false, fmt.Errorf("move score overflows uint64")
		}
		totalScore += gainedScore

		// Write merged cells back in the same direction
		for cellIndex, tile := range mergedLine {
			boardIndex := lineStartIndex + cellIndex*cellStep
			nextBoard.cells[boardIndex] = tile

			if tile != b.cells[boardIndex] {
				changed = true
			}
		}
	}

	if !changed {
		return b, 0, false, nil
	}

	return nextBoard, totalScore, true, nil
}

// HasMoves reports whether a shift or a merge is possible.
func (b Board) HasMoves() bool {
	size := b.size
	hasEmpty, hasTile := false, false

	for boardIndex, tile := range b.cells {
		if tile.Cashback == 0 {
			hasEmpty = true
			continue
		}

		hasTile = true
		if boardIndex%size+1 < size && tile == b.cells[boardIndex+1] {
			return true
		}
		if boardIndex/size+1 < size && tile == b.cells[boardIndex+size] {
			return true
		}
	}

	return hasEmpty && hasTile
}
