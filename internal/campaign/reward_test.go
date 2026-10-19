package campaign

import (
	"cashbackmerge/internal/game"
	"testing"
)

func TestRewardFor(t *testing.T) {
	t.Parallel()
	config, err := LoadFile("../../examples/campaign.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		maximum game.Cashback
		want    uint64
	}{{1, 0}, {2, 0}, {4, 50}, {8, 150}, {16, 500}, {32, 2000}, {64, 2000}, {1 << 63, 2000}} {
		got, err := config.RewardFor(tc.maximum)
		if err != nil || got != tc.want {
			t.Errorf("maximum %d: reward=%d, error=%v, want %d", tc.maximum, got, err, tc.want)
		}
	}
	for _, value := range []game.Cashback{0, 3} {
		if _, err := config.RewardFor(value); err == nil {
			t.Errorf("accepted invalid maximum %d", value)
		}
	}
}

func TestRewardForUsesThresholdRow(t *testing.T) {
	t.Parallel()
	config := Config{MaxRewardCashback: 2, RewardTable: []Reward{{1, 999}, {2, 50}, {4, 1000}}}
	got, err := config.RewardFor(4)
	if err != nil || got != 50 {
		t.Fatalf("reward=%d, error=%v, want threshold reward 50", got, err)
	}
	config.RewardTable = nil
	if _, err := config.RewardFor(2); err == nil {
		t.Fatal("missing reward silently accepted")
	}
}
