package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBoardWithTile(t *testing.T) {
	t.Parallel()

	board, err := NewBoard(4)
	if err != nil {
		t.Fatal(err)
	}

	position := Position{Row: 2, Col: 3}
	updated, err := board.WithTile(position, Tile{Cashback: 2})
	if err != nil {
		t.Fatal(err)
	}

	got, err := updated.At(position)
	if err != nil || got.Cashback != 2 {
		t.Fatalf("updated tile = %+v, %v", got, err)
	}

	original, err := board.At(position)
	if err != nil || original.Cashback != 0 {
		t.Fatalf("original board changed: %+v, %v", original, err)
	}

	if _, err := updated.WithTile(position, Tile{Cashback: 1}); !errors.Is(err, ErrCellOccupied) {
		t.Fatalf("error = %v; want ErrCellOccupied", err)
	}

	var bounds ErrPositionOutOfBounds
	if _, err := board.WithTile(Position{Row: 4, Col: 0}, Tile{Cashback: 1}); !errors.As(err, &bounds) {
		t.Fatalf("error = %v; want ErrPositionOutOfBounds", err)
	}
	for _, cashback := range []Cashback{0, 3} {
		if _, err := board.WithTile(position, Tile{Cashback: cashback}); err == nil {
			t.Fatalf("invalid cashback %d accepted", cashback)
		}
	}
}

func TestPickCashbackIntervals(t *testing.T) {
	t.Parallel()

	rules := []SpawnRule{
		{Cashback: 1, Weight: 850_000},
		{Cashback: 4, Weight: 0},
		{Cashback: 2, Weight: 150_000},
	}
	for _, test := range []struct {
		ticket uint64
		want   Cashback
	}{
		{ticket: 0, want: 1},
		{ticket: 849_999, want: 1},
		{ticket: 850_000, want: 2},
		{ticket: 999_999, want: 2},
	} {
		if got := pickCashback(rules, test.ticket); got != test.want {
			t.Fatalf("ticket %d: cashback = %d; want %d", test.ticket, got, test.want)
		}
	}
}

func TestSpawnUsesTheOnlyEmptyCell(t *testing.T) {
	t.Parallel()

	board := Board{size: 2, cells: []Tile{{Cashback: 1}, {Cashback: 2}, {}, {Cashback: 4}}}
	before := board.Cells()
	rules := []SpawnRule{{Cashback: 2, Weight: 1_000_000}}
	rng := rand.New(rand.NewPCG(42, 1))

	updated, err := spawnTile(board, rules, rng)
	if err != nil {
		t.Fatal(err)
	}

	want := []Tile{{Cashback: 1}, {Cashback: 2}, {Cashback: 2}, {Cashback: 4}}
	if !slices.Equal(updated.Cells(), want) {
		t.Fatalf("cells = %+v; want %+v", updated.Cells(), want)
	}
	if !slices.Equal(board.Cells(), before) {
		t.Fatal("spawn changed the original board")
	}
}

func TestFullBoardDoesNotConsumeRandomness(t *testing.T) {
	t.Parallel()

	board := Board{size: 2, cells: []Tile{{Cashback: 1}, {Cashback: 2}, {Cashback: 4}, {Cashback: 8}}}
	rng := rand.New(rand.NewPCG(42, 1))
	control := rand.New(rand.NewPCG(42, 1))

	if _, err := spawnTile(board, []SpawnRule{{Cashback: 1, Weight: 1_000_000}}, rng); err == nil {
		t.Fatal("spawn on a full board accepted")
	}

	if rng.Uint64() != control.Uint64() {
		t.Fatal("failed spawn consumed RNG")
	}
}
