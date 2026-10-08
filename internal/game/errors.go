package game

import (
	"errors"
	"fmt"
)

// ErrCellOccupied means a spawn cannot overwrite an existing tile.
var ErrCellOccupied = errors.New("cell occupied")

// ErrPositionOutOfBounds carries the requested coordinates and board size.
type ErrPositionOutOfBounds struct {
	Position Position
	Size     int
}

// NewErrPositionOutOfBounds constructs a value error for errors.As.
func NewErrPositionOutOfBounds(position Position, size int) error {
	return ErrPositionOutOfBounds{position, size}
}

func (e ErrPositionOutOfBounds) Error() string {
	return fmt.Sprintf("position (%d,%d) is outside %dx%d board", e.Position.Row, e.Position.Col, e.Size, e.Size)
}
