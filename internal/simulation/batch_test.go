package simulation

import (
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/strategy"
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestRunReproducibleCounts(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.MovesLimit = 10
	options := Options{Players: 20, Seed: 42, Strategy: "random"}

	first, err := Run(config, options)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Run(config, options)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatal("same inputs produced different statistics")
	}

	var tileCount, rewardCount uint64
	for _, count := range first.MaxTiles {
		tileCount += count
	}
	for _, count := range first.Rewards {
		rewardCount += count
	}

	if tileCount != options.Players || rewardCount != options.Players {
		t.Fatalf("tile count=%d reward count=%d", tileCount, rewardCount)
	}

	if first.MaxRewardPlayers > options.Players || first.MaxScore > first.TotalScore {
		t.Fatal("invalid aggregate bounds")
	}
}

func TestRunDerivesFirstSessionSeed(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.MovesLimit = 1

	seeds := rand.New(rand.NewPCG(42, 0))
	sessionSeed := seeds.Uint64()

	got, err := Run(config, Options{Players: 1, Seed: 42, Strategy: "random"})
	if err != nil {
		t.Fatal(err)
	}

	state, err := Play(config, sessionSeed, strategy.Random)
	if err != nil {
		t.Fatal(err)
	}

	if got.MaxTiles[state.Board.MaxCashback()] != 1 || got.TotalScore != state.Score {
		t.Fatal("batch did not use the documented session seed")
	}
}

func TestWithinLimitBoundaries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		players, winners, allowed uint64
		want                      bool
	}{
		{10, 1, 200000, true},
		{10, 2, 200000, true},
		{10, 3, 200000, false},
		{1, 0, 0, true},
		{1, 1, 0, false},
		{1, 1, 1000000, true},
		{3, 1, 333333, false},
		{3, 1, 333334, true},
		{math.MaxUint64, math.MaxUint64, 1000000, true},
		{math.MaxUint64, math.MaxUint64, 999999, false},
	} {
		result := Result{Players: tc.players, MaxRewardPlayers: tc.winners, MaxRewardAllowedRate: tc.allowed}
		if got := result.WithinLimit(); got != tc.want {
			t.Errorf("case %+v: got %t", tc, got)
		}
	}
}

func TestAddCountsThresholdRatherThanRewardAmount(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	for index := range config.RewardTable {
		config.RewardTable[index].Reward = 2000
	}

	result := Result{MaxTiles: make(map[game.Cashback]uint64), Rewards: make(map[uint64]uint64)}
	for _, maximum := range []game.Cashback{1, 32, 64} {
		board, err := game.NewBoard(2)
		if err != nil {
			t.Fatal(err)
		}

		board, err = board.WithTile(game.Position{Row: 0, Col: 0}, game.Tile{Cashback: maximum})
		if err != nil {
			t.Fatal(err)
		}

		if err := result.add(game.State{Board: board, Score: 12}, config); err != nil {
			t.Fatal(err)
		}
	}

	if result.MaxRewardPlayers != 2 || result.Rewards[2000] != 3 || result.TotalScore != 36 || result.MaxScore != 12 {
		t.Fatalf("incorrect aggregation: %+v", result)
	}
}

func TestAddRejectsScoreOverflowBeforeMutation(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)

	board, err := game.NewBoard(2)
	if err != nil {
		t.Fatal(err)
	}

	board, err = board.WithTile(game.Position{Row: 0, Col: 0}, game.Tile{Cashback: 1})
	if err != nil {
		t.Fatal(err)
	}

	result := Result{TotalScore: math.MaxUint64, MaxTiles: make(map[game.Cashback]uint64), Rewards: make(map[uint64]uint64)}

	if err := result.add(game.State{Board: board, Score: 1}, config); err == nil {
		t.Fatal("overflow accepted")
	}

	if result.TotalScore != math.MaxUint64 || len(result.MaxTiles) != 0 || len(result.Rewards) != 0 {
		t.Fatal("failed aggregation changed statistics")
	}
}

func TestRunRejectsInvalidOptions(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)

	for _, options := range []Options{{Players: 0, Strategy: "random"}, {Players: 1, Strategy: "unknown"}} {
		if _, err := Run(config, options); err == nil {
			t.Fatalf("accepted %+v", options)
		}
	}
}

func TestRunReportsBothLimitOutcomes(t *testing.T) {
	t.Parallel()

	config := exampleConfig(t)
	config.MovesLimit = 1
	config.MaxRewardCashback = 1

	for _, allowed := range []uint64{0, 1000000} {
		config.MaxRewardAllowedRate = allowed

		result, err := Run(config, Options{Players: 3, Seed: 42, Strategy: "random"})
		if err != nil {
			t.Fatal(err)
		}

		if result.MaxRewardPlayers != 3 || result.WithinLimit() != (allowed == 1000000) {
			t.Fatalf("allowed=%d result=%+v", allowed, result)
		}
	}
}
