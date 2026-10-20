package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/strategy"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
)

// Options describes one reproducible batch.
type Options struct {
	Players  uint64
	Seed     uint64
	Strategy string
}

// Result contains aggregate statistics.
type Result struct {
	BoardSize            int
	Players              uint64
	MovesLimit           uint64
	Seed                 uint64
	Strategy             string
	MaxRewardCashback    game.Cashback
	MaxRewardAllowedRate uint64                   // Millionths, using campaign.ProbabilityScale
	MaxTiles             map[game.Cashback]uint64 // Actual final maximum -> player count
	Rewards              map[uint64]uint64        // Reward amount -> player count
	TotalScore           uint64
	MaxScore             uint64
	MaxRewardPlayers     uint64 // Players whose maximum tile reached MaxRewardCashback
}

// Run simulates a positive number of players using a config returned by LoadFile.
func Run(config campaign.Config, options Options) (Result, error) {
	if options.Players == 0 {
		return Result{}, fmt.Errorf("players must be positive")
	}

	if options.Strategy != "random" {
		return Result{}, fmt.Errorf("unknown strategy %q", options.Strategy)
	}

	result := Result{
		BoardSize: config.BoardSize, Players: options.Players, MovesLimit: config.MovesLimit,
		Seed: options.Seed, Strategy: options.Strategy,

		MaxRewardCashback:    config.MaxRewardCashback,
		MaxRewardAllowedRate: config.MaxRewardAllowedRate,

		MaxTiles: make(map[game.Cashback]uint64), Rewards: make(map[uint64]uint64),
	}

	// Only this generator assigns session seeds, so game length cannot affect the next player
	seeds := rand.New(rand.NewPCG(options.Seed, 0))
	for player := uint64(0); player < options.Players; player++ {
		sessionSeed := seeds.Uint64()
		state, err := Play(config, sessionSeed, strategy.Random)
		if err != nil {
			return Result{}, fmt.Errorf("player %d, seed %d: %w", player+1, sessionSeed, err)
		}

		if err := result.add(state, config); err != nil {
			return Result{}, fmt.Errorf("player %d: %w", player+1, err)
		}
	}

	return result, nil
}

func (r *Result) add(state game.State, config campaign.Config) error {
	maximum := state.Board.MaxCashback()
	reward, err := config.RewardFor(maximum)
	if err != nil {
		return err
	}

	if r.TotalScore > math.MaxUint64-state.Score {
		return fmt.Errorf("total score overflows uint64")
	}

	r.TotalScore += state.Score
	r.MaxScore = max(r.MaxScore, state.Score)
	r.MaxTiles[maximum]++
	r.Rewards[reward]++

	if maximum >= config.MaxRewardCashback {
		// Equal reward amounts at different levels do not imply reaching the threshold
		r.MaxRewardPlayers++
	}

	return nil
}

// WithinLimit compares exact rates for a result returned by Run
// winners/players <= allowed/scale is checked as winners*scale <= players*allowed
// big.Int keeps both products exact even when uint64 multiplication would overflow
func (r *Result) WithinLimit() bool {
	var winners, players, scale, allowed big.Int
	winners.SetUint64(r.MaxRewardPlayers)
	players.SetUint64(r.Players)
	scale.SetUint64(campaign.ProbabilityScale)
	allowed.SetUint64(r.MaxRewardAllowedRate)

	winners.Mul(&winners, &scale)
	players.Mul(&players, &allowed)

	return winners.Cmp(&players) <= 0
}
