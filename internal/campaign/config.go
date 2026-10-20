// Package campaign loads and checks campaign configuration.
package campaign

import (
	"cashbackmerge/internal/game"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Config contains parsed campaign parameters.
type Config struct {
	BoardSize            int
	MovesLimit           uint64
	SpawnRules           []game.SpawnRule
	RewardTable          []Reward
	MaxRewardCashback    game.Cashback
	MaxRewardAllowedRate uint64
}

// Reward associates one cashback level with a nonnegative reward amount.
type Reward struct {
	Cashback game.Cashback
	Reward   uint64
}

type configJSON struct {
	BoardSize            int             `json:"boardSize"`
	MovesLimit           uint64          `json:"movesLimit"`
	SpawnRules           []spawnRuleJSON `json:"spawnRules"`
	RewardTable          []rewardJSON    `json:"rewardTable"`
	MaxRewardCashback    string          `json:"maxRewardCashback"`
	MaxRewardAllowedRate string          `json:"maxRewardAllowedRate"`
}

type spawnRuleJSON struct {
	Cashback    string `json:"cashback"`
	Probability string `json:"probability"`
}

type rewardJSON struct {
	Cashback string `json:"cashback"`
	Reward   string `json:"reward"`
}

// LoadFile reads JSON and checks campaign parameters.
func LoadFile(path string) (Config, error) {
	// #nosec G304 -- the CLI intentionally reads the file selected with --config.
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read campaign %q: %w", path, err)
	}

	input := configJSON{BoardSize: 4}
	if err := json.Unmarshal(data, &input); err != nil {
		return Config{}, fmt.Errorf("decode campaign %q: %w", path, err)
	}

	return parseConfig(input)
}

func parseConfig(input configJSON) (Config, error) {
	if input.MovesLimit == 0 {
		return Config{}, fmt.Errorf("movesLimit must be positive")
	}

	rules, err := parseSpawnRules(input.SpawnRules)
	if err != nil {
		return Config{}, err
	}

	capValue, err := game.ParseCashback(input.MaxRewardCashback)
	if err != nil {
		return Config{}, fmt.Errorf("maxRewardCashback: %w", err)
	}

	allowedRate, err := parseProbability(input.MaxRewardAllowedRate)
	if err != nil {
		return Config{}, fmt.Errorf("maxRewardAllowedRate: %w", err)
	}

	rewards, err := parseRewards(input.RewardTable)
	if err != nil {
		return Config{}, err
	}

	rewards, err = validateRewards(rewards, capValue)
	if err != nil {
		return Config{}, err
	}

	return Config{
		BoardSize: input.BoardSize, MovesLimit: input.MovesLimit,
		SpawnRules: rules, RewardTable: rewards,
		MaxRewardCashback: capValue, MaxRewardAllowedRate: allowedRate,
	}, nil
}

func parseSpawnRules(input []spawnRuleJSON) ([]game.SpawnRule, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("spawnRules must not be empty")
	}

	rules := make([]game.SpawnRule, 0, len(input))
	var total uint64
	for index, item := range input {
		cashback, err := game.ParseCashback(item.Cashback)
		if err != nil {
			return nil, fmt.Errorf("spawnRules[%d].cashback: %w", index, err)
		}

		weight, err := parseProbability(item.Probability)
		if err != nil {
			return nil, fmt.Errorf("spawnRules[%d].probability: %w", index, err)
		}

		if weight > ProbabilityScale-total {
			return nil, fmt.Errorf("spawnRules probabilities must sum to 1")
		}

		total += weight
		rules = append(rules, game.SpawnRule{Cashback: cashback, Weight: weight})
	}

	if total != ProbabilityScale {
		return nil, fmt.Errorf("spawnRules probabilities must sum to 1")
	}

	return rules, nil
}

func parseRewards(input []rewardJSON) ([]Reward, error) {
	rewards := make([]Reward, 0, len(input))
	for index, item := range input {
		cashback, err := game.ParseCashback(item.Cashback)
		if err != nil {
			return nil, fmt.Errorf("rewardTable[%d].cashback: %w", index, err)
		}

		amount, err := strconv.ParseUint(item.Reward, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("rewardTable[%d].reward: %w", index, err)
		}

		rewards = append(rewards, Reward{Cashback: cashback, Reward: amount})
	}

	return rewards, nil
}

func validateRewards(rewards []Reward, capValue game.Cashback) ([]Reward, error) {
	if len(rewards) == 0 {
		return nil, fmt.Errorf("rewardTable must not be empty")
	}

	seen := make(map[game.Cashback]bool, len(rewards)+1)
	for _, item := range rewards {
		if seen[item.Cashback] {
			return nil, fmt.Errorf("rewardTable: duplicate cashback %d", item.Cashback)
		}
		seen[item.Cashback] = true
	}
	if !seen[1] {
		rewards = append(rewards, Reward{Cashback: 1, Reward: 0})
		seen[1] = true
	}

	for level := game.Cashback(1); ; level *= 2 {
		if !seen[level] {
			return nil, fmt.Errorf("rewardTable: missing cashback %d", level)
		}
		if level == capValue {
			break
		}
	}

	return rewards, nil
}
