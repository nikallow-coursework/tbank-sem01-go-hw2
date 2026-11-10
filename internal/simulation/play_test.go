package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/play"
	"cashbackmerge/internal/strategy"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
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

func TestPlayStopsWhenStrategyHasNoMove(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	want, err := play.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, rand.New(rand.NewPCG(42, 1)))
	if err != nil {
		t.Fatal(err)
	}
	want.Finished = true

	calls := 0
	state, err := Play(config, 42, func(game.Board, *rand.Rand) (game.Move, bool, error) {
		calls++
		return "", false, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("strategy calls = %d; want 1", calls)
	}
	if !reflect.DeepEqual(state, want) {
		t.Fatalf("state = %+v; want %+v", state, want)
	}
}

func TestPlayWrapsStrategyError(t *testing.T) {
	t.Parallel()

	chooseErr := errors.New("strategy failed")
	state, err := Play(exampleConfig(t), 42, func(game.Board, *rand.Rand) (game.Move, bool, error) {
		return "", false, chooseErr
	})
	if !errors.Is(err, chooseErr) {
		t.Fatalf("error = %v; want wrapped %v", err, chooseErr)
	}
	if err.Error() != "choose move: strategy failed" {
		t.Fatalf("error = %v; want choose move context", err)
	}
	if !reflect.DeepEqual(state, game.State{}) {
		t.Fatalf("failed game returned a state: %+v", state)
	}
}

func TestPlayRejectsUnknownMove(t *testing.T) {
	t.Parallel()

	state, err := Play(exampleConfig(t), 42, func(game.Board, *rand.Rand) (game.Move, bool, error) {
		return "JUMP", true, nil
	})
	if err == nil {
		t.Fatal("unknown move accepted")
	}
	if !strings.Contains(err.Error(), `unknown move "JUMP"`) {
		t.Fatalf("error = %v; want unknown move", err)
	}
	if !reflect.DeepEqual(state, game.State{}) {
		t.Fatalf("failed game returned a state: %+v", state)
	}
}

func TestPlayRejectsUnchangedMove(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.BoardSize = 2
	config.SpawnRules = []game.SpawnRule{{Cashback: 1, Weight: campaign.ProbabilityScale}}

	var selected game.Move
	state, err := Play(config, 42, func(board game.Board, _ *rand.Rand) (game.Move, bool, error) {
		for _, move := range []game.Move{game.Left, game.Up, game.Right, game.Down} {
			_, _, changed, err := board.Shift(move)
			if err != nil {
				t.Fatal(err)
			}
			if !changed {
				selected = move
				return move, true, nil
			}
		}
		t.Fatal("test board has no unchanged move")
		return "", false, nil
	})
	if err == nil {
		t.Fatal("unchanged move accepted")
	}
	if err.Error() != fmt.Sprintf("strategy selected unavailable move %q", selected) {
		t.Fatalf("error = %v; want unavailable move %q", err, selected)
	}
	if !reflect.DeepEqual(state, game.State{}) {
		t.Fatalf("failed game returned a state: %+v", state)
	}
}
