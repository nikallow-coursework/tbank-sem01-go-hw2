package play

import (
	"bytes"
	"cashbackmerge/internal/game"
	"errors"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestInitialStateHasTwoTilesAndZeroCounters(t *testing.T) {
	t.Parallel()

	tests := []int{2, 3, 4, 5}
	rules := []game.SpawnRule{{Cashback: 8, Weight: 1000000}}

	for _, size := range tests {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			t.Parallel()

			rng := rand.New(rand.NewPCG(42, 1))

			state, err := NewInitialState(size, 10, rules, rng)
			if err != nil {
				t.Fatal(err)
			}

			if state.Board.Size() != size || state.MovesLimit != 10 {
				t.Fatalf("size/limit = %d/%d", state.Board.Size(), state.MovesLimit)
			}

			if state.MovesUsed != 0 || state.Score != 0 || state.Finished {
				t.Fatalf("wrong counters: %+v", state)
			}

			count := 0
			for _, tile := range state.Board.Cells() {
				if tile.Cashback == 0 {
					continue
				}

				count++
				if tile.Cashback != 8 {
					t.Fatalf("tile = %d; want 8", tile.Cashback)
				}
			}

			if count != 2 {
				t.Fatalf("nonempty cells = %d; want 2", count)
			}
		})
	}
}

func TestInitialStateIsReproducible(t *testing.T) {
	t.Parallel()

	tests := []uint64{0, 42}
	rules := []game.SpawnRule{
		{Cashback: 1, Weight: 850000},
		{Cashback: 2, Weight: 150000},
	}

	for _, seed := range tests {
		first, err := NewInitialState(4, 10, rules, rand.New(rand.NewPCG(seed, 1)))
		if err != nil {
			t.Fatal(err)
		}

		second, err := NewInitialState(4, 10, rules, rand.New(rand.NewPCG(seed, 1)))
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(first, second) {
			t.Fatalf("seed %d gave different states", seed)
		}

		for _, tile := range first.Board.Cells() {
			if tile.Cashback != 0 && tile.Cashback != 1 && tile.Cashback != 2 {
				t.Fatalf("tile %d is outside spawn rules", tile.Cashback)
			}
		}
	}
}

func TestInitialStateRejectsSizeBeforeUsingRNG(t *testing.T) {
	t.Parallel()

	source := rand.NewPCG(42, 1)
	before := sourceBytes(t, source)

	_, err := NewInitialState(1, 10, []game.SpawnRule{{Cashback: 1, Weight: 1000000}}, rand.New(source))
	if err == nil {
		t.Fatal("size 1 accepted")
	}

	if !bytes.Equal(before, sourceBytes(t, source)) {
		t.Fatal("invalid start consumed RNG")
	}
}

func TestInitialStatePropagatesSpawnError(t *testing.T) {
	t.Parallel()

	rules := []game.SpawnRule{{Cashback: 3, Weight: 1_000_000}}
	rng := rand.New(rand.NewPCG(42, 1))

	state, err := NewInitialState(2, 10, rules, rng)
	if err == nil {
		t.Fatal("initial state with an invalid spawn tile accepted")
	}

	if !strings.HasPrefix(err.Error(), "initial tiles: ") {
		t.Fatalf("error = %v; want initial tiles context", err)
	}
	if errors.Unwrap(err) == nil {
		t.Fatalf("error = %v; want wrapped spawn error", err)
	}

	if !reflect.DeepEqual(state, game.State{}) {
		t.Fatalf("state = %+v; want zero state", state)
	}
}
