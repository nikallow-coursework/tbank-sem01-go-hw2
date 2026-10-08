package game

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestNewBoard(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		size      int
		wantCells int
	}{
		{name: "2x2", size: 2, wantCells: 4},
		{name: "4x4", size: 4, wantCells: 16},
		{name: "5x5", size: 5, wantCells: 25},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			board, err := NewBoard(tc.size)
			if err != nil {
				t.Fatal(err)
			}

			if board.size != tc.size {
				t.Fatalf("size = %d; want %d", board.size, tc.size)
			}
			if len(board.cells) != tc.wantCells {
				t.Fatalf(
					"cell count = %d; want %d",
					len(board.cells), tc.wantCells,
				)
			}

			for index, tile := range board.cells {
				if tile.Cashback != 0 {
					t.Fatalf(
						"cell %d is not empty: cashback = %d",
						index, tile.Cashback,
					)
				}
			}
		})
	}
}

func TestNewBoardRejectsInvalidSize(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		size int
	}{
		{name: "negative", size: -1},
		{name: "zero", size: 0},
		{name: "one cell", size: 1},
		{name: "square overflows int", size: math.MaxInt},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			board, err := NewBoard(tc.size)
			if err == nil {
				t.Fatalf("size %d accepted", tc.size)
			}

			if board.size != 0 || board.cells != nil {
				t.Fatal("constructor returned a partial board on error")
			}
		})
	}
}

func TestNewBoardsHaveIndependentStorage(t *testing.T) {
	t.Parallel()

	first, err := NewBoard(4)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewBoard(4)
	if err != nil {
		t.Fatal(err)
	}

	first.cells[0] = Tile{Cashback: 2}

	if second.cells[0].Cashback != 0 {
		t.Fatal("separately constructed boards share cell storage")
	}
}

func TestBoardSize(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		size int
	}{
		{name: "zero value", size: 0},
		{name: "2x2", size: 2},
		{name: "4x4", size: 4},
		{name: "5x5", size: 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var board Board
			if tc.size != 0 {
				var err error
				board, err = NewBoard(tc.size)
				if err != nil {
					t.Fatal(err)
				}
			}

			if got := board.Size(); got != tc.size {
				t.Fatalf("Size() = %d; want %d", got, tc.size)
			}
		})
	}
}

func TestBoardAt(t *testing.T) {
	t.Parallel()

	board := Board{size: 3, cells: []Tile{
		{Cashback: 1},
		{Cashback: 2},
		{Cashback: 4},
		{Cashback: 8},
	}}
	cases := []struct {
		position Position
		want     Tile
	}{
		{position: Position{Row: 0, Col: 0}, want: Tile{Cashback: 1}},
		{position: Position{Row: 0, Col: 1}, want: Tile{Cashback: 2}},
		{position: Position{Row: 0, Col: 2}, want: Tile{Cashback: 4}},
		{position: Position{Row: 1, Col: 0}, want: Tile{Cashback: 8}},
	}

	for _, tc := range cases {
		got, err := board.At(tc.position)
		if err != nil {
			t.Fatalf("At(%+v): %v", tc.position, err)
		}
		if got != tc.want {
			t.Fatalf("At(%+v) = %+v; want %+v", tc.position, got, tc.want)
		}
	}
}

func TestBoardAtRejectsOutOfBounds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		size     int
		position Position
	}{
		{name: "negative row", size: 3, position: Position{Row: -1, Col: 1}},
		{name: "negative column", size: 3, position: Position{Row: 1, Col: -1}},
		{name: "row equals size", size: 3, position: Position{Row: 3, Col: 0}},
		{name: "column equals size", size: 3, position: Position{Row: 0, Col: 3}},
		{name: "row exceeds size", size: 3, position: Position{Row: math.MaxInt, Col: 0}},
		{name: "column exceeds size", size: 3, position: Position{Row: 0, Col: math.MaxInt}},
		{name: "zero value board", size: 0, position: Position{Row: 0, Col: 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var board Board
			if tc.size != 0 {
				board = Board{size: tc.size, cells: make([]Tile, tc.size*tc.size)}
			}

			got, err := board.At(tc.position)

			var bounds ErrPositionOutOfBounds
			if !errors.As(err, &bounds) {
				t.Fatalf("At(%+v) error = %v; want ErrPositionOutOfBounds", tc.position, err)
			}
			if bounds.Position != tc.position || bounds.Size != tc.size {
				t.Fatalf("incorrect error context: %+v", bounds)
			}
			if got != (Tile{}) {
				t.Fatalf("At(%+v) = %+v; want empty tile on error", tc.position, got)
			}
		})
	}
}

func TestBoardCells(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		board Board
		want  []Tile
	}{
		{name: "zero value", board: Board{}, want: nil},
		{
			name:  "empty board",
			board: Board{size: 2, cells: make([]Tile, 4)},
			want:  []Tile{{}, {}, {}, {}},
		},
		{
			name:  "row-major order",
			board: Board{size: 2, cells: []Tile{{Cashback: 1}, {Cashback: 2}, {}, {Cashback: 4}}},
			want:  []Tile{{Cashback: 1}, {Cashback: 2}, {}, {Cashback: 4}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.board.Cells(); !slices.Equal(got, tc.want) {
				t.Fatalf("Cells() = %+v; want %+v", got, tc.want)
			}
		})
	}
}

func TestBoardCellsReturnsIndependentCopies(t *testing.T) {
	t.Parallel()

	board := Board{size: 2, cells: []Tile{{Cashback: 1}, {Cashback: 2}, {}, {Cashback: 4}}}
	first := board.Cells()
	second := board.Cells()

	first[0] = Tile{Cashback: 8}
	if board.cells[0] != (Tile{Cashback: 1}) {
		t.Fatal("changing Cells() result modified the board")
	}
	if second[0] != (Tile{Cashback: 1}) {
		t.Fatal("separate Cells() results share storage")
	}

	board.cells[1] = Tile{Cashback: 16}
	if first[1] != (Tile{Cashback: 2}) || second[1] != (Tile{Cashback: 2}) {
		t.Fatal("changing the board modified a Cells() result")
	}
}
