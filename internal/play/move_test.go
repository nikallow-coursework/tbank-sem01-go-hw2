package play

import (
	"bytes"
	"cashbackmerge/internal/game"
	"errors"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestNoOpPreservesStateAndRNG(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 1, 2, 0, 0), MovesLimit: 10, Score: 7}
	beforeCells := state.Board.Cells()
	source := rand.NewPCG(42, 1)
	beforeRNG := sourceBytes(t, source)

	next, changed, err := ApplyMove(state, game.Up, []game.SpawnRule{{Cashback: 8, Weight: 1000000}}, rand.New(source))
	if err != nil {
		t.Fatal(err)
	}

	if changed {
		t.Fatal("no-op was accepted as a move")
	}
	if !reflect.DeepEqual(next, state) {
		t.Fatalf("state changed: %+v", next)
	}

	if !slices.Equal(state.Board.Cells(), beforeCells) {
		t.Fatal("source board changed")
	}

	if !bytes.Equal(beforeRNG, sourceBytes(t, source)) {
		t.Fatal("no-op consumed RNG")
	}
}

func TestValidMoveSpawnsExactlyOneTile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values []game.Cashback
		score  uint64
	}{
		{"shift", []game.Cashback{0, 2, 0, 0}, 7},
		{"merge", []game.Cashback{2, 2, 0, 0}, 11},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			state := game.State{Board: testBoard(t, 2, test.values...), MovesLimit: 10, Score: 7}
			before := state.Board.Cells()

			shifted, _, _, err := state.Board.Shift(game.Left)
			if err != nil {
				t.Fatal(err)
			}

			mergeCells := shifted.Cells()

			next, changed, err := ApplyMove(state, game.Left, []game.SpawnRule{{Cashback: 8, Weight: 1000000}}, rand.New(rand.NewPCG(42, 1)))
			if err != nil {
				t.Fatal(err)
			}

			if !changed || next.MovesUsed != 1 || next.MovesLimit != 10 || next.Finished {
				t.Fatalf("wrong counters: %+v", next)
			}

			if next.Score != test.score {
				t.Fatalf("score = %d; want %d", next.Score, test.score)
			}

			differences := 0
			for index, tile := range next.Board.Cells() {
				if tile == mergeCells[index] {
					continue
				}

				differences++
				if mergeCells[index].Cashback != 0 || tile.Cashback != 8 {
					t.Fatalf("incorrect spawn at cell %d", index)
				}
			}

			if differences != 1 {
				t.Fatalf("spawn changed %d cells; want 1", differences)
			}

			if !slices.Equal(state.Board.Cells(), before) {
				t.Fatal("source state changed")
			}
		})
	}
}

func TestLastMoveIncludesSpawn(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 2, 2, 0, 0), MovesLimit: 1}

	next, changed, err := ApplyMove(state, game.Left, []game.SpawnRule{{Cashback: 8, Weight: 1000000}}, rand.New(rand.NewPCG(42, 1)))
	if err != nil {
		t.Fatal(err)
	}

	if !changed || next.MovesUsed != 1 || next.Score != 4 || !next.Finished {
		t.Fatalf("wrong final state: %+v", next)
	}

	spawned := 0
	for _, tile := range next.Board.Cells() {
		if tile.Cashback == 8 {
			spawned++
		}
	}

	if spawned != 1 {
		t.Fatalf("last move spawned %d tiles; want 1", spawned)
	}
}

func TestFinishedGamePreservesStateAndRNG(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 2, 2, 0, 0), MovesLimit: 1, MovesUsed: 1, Score: 4, Finished: true}
	beforeCells := state.Board.Cells()
	source := rand.NewPCG(42, 1)
	beforeRNG := sourceBytes(t, source)

	next, changed, err := ApplyMove(state, game.Left, []game.SpawnRule{{Cashback: 8, Weight: 1000000}}, rand.New(source))
	if err != nil || changed || !reflect.DeepEqual(state, next) {
		t.Fatalf("finished game changed: %+v, %v", next, err)
	}

	if !slices.Equal(state.Board.Cells(), beforeCells) {
		t.Fatal("source board changed")
	}

	if !bytes.Equal(beforeRNG, sourceBytes(t, source)) {
		t.Fatal("finished game consumed RNG")
	}
}

func TestSpawnCanFinishGameBeforeLimit(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 1, 1, 4, 16), MovesLimit: 10}

	next, changed, err := ApplyMove(state, game.Left, []game.SpawnRule{{Cashback: 8, Weight: 1000000}}, rand.New(rand.NewPCG(42, 1)))
	if err != nil {
		t.Fatal(err)
	}

	if !changed || !next.Finished || next.MovesUsed != 1 {
		t.Fatalf("wrong final counters: %+v", next)
	}

	want := testBoard(t, 2, 2, 8, 4, 16)
	if !slices.Equal(next.Board.Cells(), want.Cells()) {
		t.Fatalf("board = %v; want %v", next.Board.Cells(), want.Cells())
	}
}

func Test32DoesNotFinishGame(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 16, 16, 0, 0), MovesLimit: 10}

	next, changed, err := ApplyMove(state, game.Left, []game.SpawnRule{{Cashback: 1, Weight: 1000000}}, rand.New(rand.NewPCG(42, 1)))
	if err != nil {
		t.Fatal(err)
	}

	if !changed || next.Finished || next.Score != 32 {
		t.Fatalf("wrong state after 32: %+v", next)
	}

	if next.Board.Cells()[0].Cashback != 32 {
		t.Fatal("merged tile is not 32")
	}
}

func TestUnknownMovePreservesStateAndRNG(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 1, 1, 0, 0), MovesLimit: 10}
	beforeCells := state.Board.Cells()
	source := rand.NewPCG(42, 1)
	beforeRNG := sourceBytes(t, source)

	next, changed, err := ApplyMove(state, "JUMP", []game.SpawnRule{{Cashback: 1, Weight: 1000000}}, rand.New(source))
	if err == nil {
		t.Fatal("unknown move accepted")
	}

	if changed || !reflect.DeepEqual(next, state) || !slices.Equal(state.Board.Cells(), beforeCells) {
		t.Fatal("failed move changed state")
	}

	if !bytes.Equal(beforeRNG, sourceBytes(t, source)) {
		t.Fatal("unknown move consumed RNG")
	}
}

func TestScoreOverflowPreservesStateAndRNG(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 1, 1, 0, 0), MovesLimit: 10, Score: math.MaxUint64}
	beforeCells := state.Board.Cells()
	source := rand.NewPCG(42, 1)
	beforeRNG := sourceBytes(t, source)

	next, changed, err := ApplyMove(state, game.Left, []game.SpawnRule{{Cashback: 1, Weight: 1000000}}, rand.New(source))
	if err == nil {
		t.Fatal("overflow accepted")
	}

	if changed || !reflect.DeepEqual(state, next) || !slices.Equal(state.Board.Cells(), beforeCells) {
		t.Fatal("overflow changed state")
	}

	if !bytes.Equal(beforeRNG, sourceBytes(t, source)) {
		t.Fatal("overflow consumed RNG")
	}
}

func TestMovePropagatesSpawnError(t *testing.T) {
	t.Parallel()

	state := game.State{Board: testBoard(t, 2, 2, 2, 0, 0), MovesLimit: 10, MovesUsed: 1, Score: 7}
	beforeCells := state.Board.Cells()
	rules := []game.SpawnRule{{Cashback: 3, Weight: 1_000_000}}
	rng := rand.New(rand.NewPCG(42, 1))

	next, changed, err := ApplyMove(state, game.Left, rules, rng)
	if err == nil {
		t.Fatal("move with an invalid spawn tile accepted")
	}

	if !strings.HasPrefix(err.Error(), "spawn after move: ") {
		t.Fatalf("error = %v; want spawn after move context", err)
	}
	if errors.Unwrap(err) == nil {
		t.Fatalf("error = %v; want wrapped spawn error", err)
	}

	if changed {
		t.Fatal("failed spawn was accepted as a move")
	}
	if !reflect.DeepEqual(next, state) {
		t.Fatalf("state changed after failed spawn: %+v", next)
	}

	if !slices.Equal(state.Board.Cells(), beforeCells) {
		t.Fatal("failed spawn changed source board")
	}
}

func TestStartAndMovesAreReproducible(t *testing.T) {
	t.Parallel()

	moves := []game.Move{game.Left, game.Up, game.Right, game.Down}
	rules := []game.SpawnRule{
		{Cashback: 1, Weight: 850000},
		{Cashback: 2, Weight: 150000},
	}
	firstRNG := rand.New(rand.NewPCG(42, 1))
	secondRNG := rand.New(rand.NewPCG(42, 1))

	first, err := NewInitialState(4, 10, rules, firstRNG)
	if err != nil {
		t.Fatal(err)
	}

	second, err := NewInitialState(4, 10, rules, secondRNG)
	if err != nil {
		t.Fatal(err)
	}

	for _, move := range moves {
		first, _, err = ApplyMove(first, move, rules, firstRNG)
		if err != nil {
			t.Fatal(err)
		}

		second, _, err = ApplyMove(second, move, rules, secondRNG)
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(first, second) {
			t.Fatalf("states differ after %s", move)
		}
	}
}
