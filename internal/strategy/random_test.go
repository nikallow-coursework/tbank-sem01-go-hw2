package strategy

import (
	"cashbackmerge/internal/game"
	"math/rand/v2"
	"reflect"
	"testing"
)

func boardFrom(t *testing.T, values ...game.Cashback) game.Board {
	t.Helper()

	if len(values) != 4 {
		t.Fatal("fixture must contain four cells")
	}

	board, err := game.NewBoard(2)
	if err != nil {
		t.Fatal(err)
	}

	for index, value := range values {
		if value != 0 {
			board, err = board.WithTile(game.Position{Row: index / 2, Col: index % 2}, game.Tile{Cashback: value})
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	return board
}

func TestRandomUsesOnlyAvailableDirections(t *testing.T) {
	t.Parallel()

	board := boardFrom(t, 1, 0, 0, 0)
	before := board.Cells()
	rng := rand.New(rand.NewPCG(42, 2))
	control := rand.New(rand.NewPCG(42, 2))

	// On this fixture only DOWN and RIGHT change the board
	for range 20 {
		want := []game.Move{game.Down, game.Right}[control.IntN(2)]
		got, ok, err := Random(board, rng)
		if err != nil || !ok || got != want {
			t.Fatalf("move=%q available=%t error=%v, want %q", got, ok, err, want)
		}
	}

	if !reflect.DeepEqual(board.Cells(), before) {
		t.Fatal("strategy modified board")
	}
}

func TestRandomWithoutMovesDoesNotConsumeRNG(t *testing.T) {
	t.Parallel()

	board := boardFrom(t, 1, 2, 4, 8)

	rng := rand.New(rand.NewPCG(42, 2))
	control := rand.New(rand.NewPCG(42, 2))

	_, ok, err := Random(board, rng)
	if err != nil || ok {
		t.Fatalf("available=%t error=%v", ok, err)
	}

	if rng.Uint64() != control.Uint64() {
		t.Fatal("RNG consumed without available moves")
	}
}

func TestRandomReturnsShiftError(t *testing.T) {
	t.Parallel()

	board := boardFrom(t, 1<<63, 1<<63, 0, 0)

	if _, _, err := Random(board, rand.New(rand.NewPCG(1, 2))); err == nil {
		t.Fatal("overflow ignored")
	}
}
