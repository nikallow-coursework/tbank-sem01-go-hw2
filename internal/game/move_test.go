package game

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestBoardShiftDirections(t *testing.T) {
	t.Parallel()

	tests := []struct {
		move Move
		want []Tile
	}{
		{Left, tiles(2, 2, 0, 1, 2, 0, 4, 0, 0)},
		{Right, tiles(0, 2, 2, 0, 1, 2, 0, 0, 4)},
		{Up, tiles(2, 1, 4, 2, 2, 0, 0, 0, 0)},
		{Down, tiles(0, 0, 0, 2, 1, 0, 2, 2, 4)},
	}

	for _, tc := range tests {
		t.Run(string(tc.move), func(t *testing.T) {
			t.Parallel()

			board := Board{size: 3, cells: tiles(1, 1, 2, 1, 0, 2, 2, 2, 0)}
			before := board.Cells()
			got, score, changed, err := board.Shift(tc.move)
			if err != nil {
				t.Fatal(err)
			}
			if !changed {
				t.Error("move did not change the board")
			}
			if got.Size() != board.Size() {
				t.Errorf("size = %d; want %d", got.Size(), board.Size())
			}
			if !slices.Equal(got.Cells(), tc.want) {
				t.Errorf("board = %v; want %v", got.Cells(), tc.want)
			}
			if score != 6 {
				t.Errorf("score = %d; want 6", score)
			}
			if !slices.Equal(board.Cells(), before) {
				t.Fatal("shift changed the input")
			}
		})
	}
}

func TestBoardShiftConfiguredSize(t *testing.T) {
	t.Parallel()

	for _, size := range []int{2, 4, 5} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			t.Parallel()

			board, err := NewBoard(size)
			if err != nil {
				t.Fatal(err)
			}
			board.cells[size-1] = Tile{Cashback: 1}
			before := board.Cells()

			got, score, changed, err := board.Shift(Down)
			if err != nil {
				t.Fatal(err)
			}
			want := make([]Tile, size*size)
			want[len(want)-1] = Tile{Cashback: 1}
			if got.Size() != size {
				t.Errorf("size = %d; want %d", got.Size(), size)
			}
			if !slices.Equal(got.Cells(), want) {
				t.Errorf("board = %v; want %v", got.Cells(), want)
			}
			if !changed || score != 0 {
				t.Errorf("score/changed = %d/%t; want 0/true", score, changed)
			}
			if !slices.Equal(board.Cells(), before) {
				t.Fatal("shift changed the input")
			}
		})
	}
}

func TestBoardShiftNoOp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		board Board
		move  Move
	}{
		{"settled", Board{size: 2, cells: tiles(1, 2, 0, 0)}, Up},
		{"full without pairs", Board{size: 2, cells: tiles(1, 2, 4, 8)}, Left},
		{"empty", Board{size: 2, cells: tiles(0, 0, 0, 0)}, Down},
		{"zero value", Board{}, Left},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			before := tc.board.Cells()
			got, score, changed, err := tc.board.Shift(tc.move)
			if err != nil {
				t.Fatal(err)
			}
			if got.Size() != tc.board.Size() {
				t.Errorf("size = %d; want %d", got.Size(), tc.board.Size())
			}
			if changed || score != 0 || !slices.Equal(got.Cells(), before) {
				t.Errorf("no-op board/score/changed = %v/%d/%t; want %v/0/false", got.Cells(), score, changed, before)
			}
			if !slices.Equal(tc.board.Cells(), before) {
				t.Fatal("no-op changed the input")
			}
		})
	}
}

func TestBoardShiftRejectsInvalidMoveOrOverflow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		board   Board
		move    Move
		wantErr string
	}{
		{
			name:    "unknown direction",
			board:   Board{size: 2, cells: tiles(1, 1, 0, 0)},
			move:    "67",
			wantErr: "unknown move",
		},
		{
			name:    "tile overflow after successful line",
			board:   Board{size: 2, cells: tiles(1, 1, 1<<63, 1<<63)},
			move:    Left,
			wantErr: "merge line 1: merged cashback overflows uint64",
		},
		{
			name:    "total score overflow",
			board:   Board{size: 2, cells: tiles(1<<62, 1<<62, 1<<62, 1<<62)},
			move:    Left,
			wantErr: "move score overflows uint64",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			before := tc.board.Cells()
			got, score, changed, err := tc.board.Shift(tc.move)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %v; want error containing %q", err, tc.wantErr)
			}
			if got.Size() != tc.board.Size() {
				t.Errorf("size = %d; want %d", got.Size(), tc.board.Size())
			}
			if changed || score != 0 || !slices.Equal(got.Cells(), before) {
				t.Errorf("failed shift board/score/changed = %v/%d/%t; want %v/0/false", got.Cells(), score, changed, before)
			}
			if !slices.Equal(tc.board.Cells(), before) {
				t.Fatal("failed shift changed the input")
			}
		})
	}
}

func TestBoardHasMoves(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		board Board
		want  bool
	}{
		{"zero value", Board{}, false},
		{"empty", Board{size: 2, cells: tiles(0, 0, 0, 0)}, false},
		{"free cell", Board{size: 2, cells: tiles(1, 0, 0, 0)}, true},
		{"horizontal pair", Board{size: 2, cells: tiles(1, 1, 2, 4)}, true},
		{"vertical pair", Board{size: 2, cells: tiles(1, 2, 1, 4)}, true},
		{"blocked", Board{size: 2, cells: tiles(1, 2, 4, 8)}, false},
		{"row boundary", Board{size: 2, cells: tiles(1, 2, 2, 4)}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.board.HasMoves(); got != test.want {
				t.Errorf("HasMoves = %t; want %t", got, test.want)
			}
		})
	}
}
