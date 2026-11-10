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
	}{
		{maximum: 1, want: 0},
		{maximum: 2, want: 0},
		{maximum: 4, want: 50},
		{maximum: 8, want: 150},
		{maximum: 16, want: 500},
		{maximum: 32, want: 2000},
		{maximum: 64, want: 2000},
		{maximum: 1 << 63, want: 2000},
	} {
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

	config := Config{
		MaxRewardCashback: 2,
		RewardTable: []Reward{
			{Cashback: 1, Reward: 999},
			{Cashback: 2, Reward: 50},
			{Cashback: 4, Reward: 1000},
		},
	}

	got, err := config.RewardFor(4)
	if err != nil || got != 50 {
		t.Fatalf("reward=%d, error=%v, want threshold reward 50", got, err)
	}

	config.RewardTable = nil
	if _, err := config.RewardFor(2); err == nil {
		t.Fatal("missing reward silently accepted")
	}
}
