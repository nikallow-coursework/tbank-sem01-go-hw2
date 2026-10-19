package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/strategy"
	"math/rand/v2"
	"reflect"
	"testing"
)

func exampleConfig(t *testing.T) campaign.Config {
	t.Helper()

	config, err := campaign.LoadFile("../../examples/campaign.json")
	if err != nil {
		t.Fatal(err)
	}

	return config
}

func TestPlayIsReproducibleAndFinishes(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.MovesLimit = 10

	first, err := Play(config, 42, strategy.Random)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Play(config, 42, strategy.Random)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) || !first.Finished || first.MovesUsed != 10 {
		t.Fatalf("unexpected final state: %+v", first)
	}
}

func TestPlaySeparatesMoveAndSpawnRNG(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.MovesLimit = 5

	choose := func(board game.Board, _ *rand.Rand) (game.Move, bool, error) {
		for _, move := range []game.Move{game.Left, game.Up, game.Right, game.Down} {
			_, _, changed, err := board.Shift(move)
			if err != nil || changed {
				return move, changed, err
			}
		}

		return "", false, nil
	}

	withExtraDraws := func(board game.Board, rng *rand.Rand) (game.Move, bool, error) {
		_ = rng.Uint64()

		return choose(board, rng)
	}

	first, err := Play(config, 42, choose)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Play(config, 42, withExtraDraws)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatal("strategy draws changed tile spawning")
	}
}

func TestPlayRejectsInvalidBoardSize(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.BoardSize = 1

	if _, err := Play(config, 42, strategy.Random); err == nil {
		t.Fatal("invalid board size accepted")
	}
}

func TestPlayStopsOnBlockedBoardBeforeLimit(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.BoardSize = 2
	config.MovesLimit = 100

	state, err := Play(config, 42, strategy.Random)
	if err != nil {
		t.Fatal(err)
	}

	if !state.Finished || state.MovesUsed >= config.MovesLimit || state.Board.HasMoves() {
		t.Fatalf("game did not stop on a blocked board: %+v", state)
	}
}
