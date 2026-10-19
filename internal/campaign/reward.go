package campaign

import (
	"cashbackmerge/internal/game"
	"fmt"
)

// RewardFor resolves a reward using a config returned by LoadFile
func (c Config) RewardFor(maximum game.Cashback) (uint64, error) {
	if !maximum.IsValid() {
		return 0, fmt.Errorf("maximum cashback %d must be a positive power of two", maximum)
	}
	level := min(maximum, c.MaxRewardCashback)
	for _, item := range c.RewardTable {
		if item.Cashback == level {
			return item.Reward, nil
		}
	}
	return 0, fmt.Errorf("rewardTable: missing cashback %d", level)
}
