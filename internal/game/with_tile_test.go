package game

import (
	"errors"
	"slices"
	"testing"
)

func TestBoardWithTilePreservesSource(t *testing.T) {
	t.Parallel()

	b, err := NewBoard(2)
	if err != nil {
		t.Fatal(err)
	}

	before := b.Cells()

	got, err := b.WithTile(Position{Row: 1, Col: 0}, Tile{Cashback: 2})
	if err != nil {
		t.Fatal(err)
	}

	want := tiles(0, 0, 2, 0)
	if !slices.Equal(got.Cells(), want) {
		t.Fatalf("board = %v; want %v", got.Cells(), want)
	}

	if !slices.Equal(b.Cells(), before) {
		t.Fatal("WithTile changed source")
	}
}

func TestBoardWithTileRejectsOccupiedCell(t *testing.T) {
	t.Parallel()

	b := Board{size: 2, cells: tiles(1, 0, 0, 0)}
	before := b.Cells()

	_, err := b.WithTile(Position{Row: 0, Col: 0}, Tile{Cashback: 2})
	if !errors.Is(err, ErrCellOccupied) {
		t.Fatalf("error = %v; want ErrCellOccupied", err)
	}

	if !slices.Equal(b.Cells(), before) {
		t.Fatal("failed insertion changed source")
	}
}

func TestBoardWithTileRejectsInvalidPosition(t *testing.T) {
	t.Parallel()

	b := Board{size: 2, cells: tiles(0, 0, 0, 0)}

	_, err := b.WithTile(Position{Row: 2, Col: 0}, Tile{Cashback: 1})
	if _, ok := errors.AsType[ErrPositionOutOfBounds](err); !ok {
		t.Fatalf("error = %v; want ErrPositionOutOfBounds", err)
	}
}

func TestBoardWithTileRejectsInvalidTile(t *testing.T) {
	t.Parallel()

	tests := []Cashback{0, 3}

	for _, value := range tests {
		b := Board{size: 2, cells: tiles(0, 0, 0, 0)}

		if _, err := b.WithTile(Position{}, Tile{Cashback: value}); err == nil {
			t.Fatalf("tile %d accepted", value)
		}
	}
}
