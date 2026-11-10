package game

import (
	"fmt"
	"math"
	"slices"
)

// Position identifies a cell using zero-based coordinates.
type Position struct {
	Row int
	Col int
}

// Board is an immutable square board stored in row-major order.
type Board struct {
	size  int
	cells []Tile
}

// NewBoard constructs an empty board with validating input size.
func NewBoard(size int) (Board, error) {
	if size < 2 || size > math.MaxInt/size {
		return Board{}, fmt.Errorf("board size %d must be at least 2 and its square must fit int", size)
	}
	return Board{size: size, cells: make([]Tile, size*size)}, nil
}

// Size returns the number of rows and columns.
func (b Board) Size() int { return b.size }

// At returns a tile after checking both coordinates.
func (b Board) At(position Position) (Tile, error) {
	if position.Row < 0 || position.Col < 0 || position.Row >= b.size || position.Col >= b.size {
		return Tile{}, NewErrPositionOutOfBounds(position, b.size)
	}

	return b.cells[position.Row*b.size+position.Col], nil
}

// Cells returns a defensive copy in row-major order.
func (b Board) Cells() []Tile { return slices.Clone(b.cells) }

// WithTile returns a new board with a tile in a previously empty cell.
func (b Board) WithTile(position Position, tile Tile) (Board, error) {
	current, err := b.At(position)
	if err != nil {
		return Board{}, err
	}
	if !tile.Cashback.IsValid() {
		return Board{}, fmt.Errorf("tile cashback %d must be a positive power of two", tile.Cashback)
	}
	if current.Cashback != 0 {
		return Board{}, ErrCellOccupied
	}

	cells := b.Cells()
	cells[position.Row*b.size+position.Col] = tile

	return Board{size: b.size, cells: cells}, nil
}
