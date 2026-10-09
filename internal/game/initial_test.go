package game_test

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"path/filepath"
	"slices"
	"testing"
)

func TestInitialStateFromExample(t *testing.T) {
	t.Parallel()

	config, err := campaign.LoadFile(filepath.Join("..", "..", "examples", "campaign.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, seed := range []uint64{0, 42} {
		first, err := game.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, seed)
		if err != nil {
			t.Fatal(err)
		}

		second, err := game.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, seed)
		if err != nil {
			t.Fatal(err)
		}

		if first.Board.Size() != 4 || first.MovesLimit != 100 || first.MovesUsed != 0 ||
			first.Score != 0 || first.Finished {
			t.Fatalf("wrong initial state: %+v", first)
		}

		if first.Board.Size() != second.Board.Size() ||
			!slices.Equal(first.Board.Cells(), second.Board.Cells()) ||
			first.MovesLimit != second.MovesLimit || first.MovesUsed != second.MovesUsed ||
			first.Score != second.Score || first.Finished != second.Finished {
			t.Fatal("same config and seed produced different states")
		}

		count := 0
		for _, tile := range first.Board.Cells() {
			if tile.Cashback == 0 {
				continue
			}
			count++
			if tile.Cashback != 1 && tile.Cashback != 2 {
				t.Fatalf("tile %d is not in spawn rules", tile.Cashback)
			}
		}
		if count != 2 {
			t.Fatalf("nonempty cells = %d; want 2", count)
		}
	}
}

func TestInitialStateUsesConfiguredSizeAndValue(t *testing.T) {
	t.Parallel()

	rules := []game.SpawnRule{{Cashback: 8, Weight: 1_000_000}}
	for _, size := range []int{2, 3, 5} {
		state, err := game.NewInitialState(size, 10, rules, 42)
		if err != nil {
			t.Fatal(err)
		}
		if state.Board.Size() != size || state.MovesLimit != 10 {
			t.Fatalf("size %d: state = %+v", size, state)
		}
		count := 0
		for _, tile := range state.Board.Cells() {
			if tile.Cashback != 0 {
				count++
				if tile.Cashback != 8 {
					t.Fatalf("unexpected cashback %d", tile.Cashback)
				}
			}
		}
		if count != 2 {
			t.Fatalf("nonempty cells = %d; want 2", count)
		}
	}
}
