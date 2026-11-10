package campaign

import (
	"strconv"
	"strings"
	"testing"
)

func TestLoadRejectsIncompleteOrAmbiguousRewards(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		change func(*configJSON)
		field  string
	}{
		{"empty", func(c *configJSON) { c.RewardTable = nil }, "empty"},
		{"missing 16", func(c *configJSON) {
			c.RewardTable = append(c.RewardTable[:3], c.RewardTable[4:]...)
		}, "missing cashback 16"},
		{"missing cap", func(c *configJSON) {
			c.RewardTable = c.RewardTable[:4]
		}, "missing cashback 32"},
		{"duplicate", func(c *configJSON) {
			c.RewardTable = append(c.RewardTable, c.RewardTable[1])
		}, "duplicate cashback 4"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			input := exampleInput(t)
			test.change(&input)
			_, err := LoadFile(writeCampaign(t, input))
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("error = %v; want %q", err, test.field)
			}
		})
	}
}

func TestLoadDefaultsOnlyMissingRewardOne(t *testing.T) {
	t.Parallel()

	for _, explicit := range []bool{false, true} {
		input := exampleInput(t)
		var want uint64
		if explicit {
			input.RewardTable = append(input.RewardTable, rewardJSON{Cashback: "1", Reward: "7"})
			want = 7
		}
		config, err := LoadFile(writeCampaign(t, input))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, reward := range config.RewardTable {
			if reward.Cashback == 1 {
				found = true
				if reward.Reward != want {
					t.Fatalf("reward for 1 = %d; want %d", reward.Reward, want)
				}
			}
		}
		if !found {
			t.Fatal("reward for 1 missing")
		}
	}
}

func TestLoadAllowsEqualRewardsAndLevelsAboveCap(t *testing.T) {
	t.Parallel()

	input := exampleInput(t)
	input.RewardTable[2].Reward = input.RewardTable[1].Reward
	input.RewardTable = append(input.RewardTable, rewardJSON{Cashback: "64", Reward: "2000"})
	if _, err := LoadFile(writeCampaign(t, input)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadLargestCashbackCap(t *testing.T) {
	t.Parallel()

	input := exampleInput(t)
	input.MaxRewardCashback = strconv.FormatUint(1<<63, 10)
	input.RewardTable = nil
	for level := uint64(1); ; level *= 2 {
		input.RewardTable = append(input.RewardTable, rewardJSON{
			Cashback: strconv.FormatUint(level, 10), Reward: "0",
		})
		if level == 1<<63 {
			break
		}
	}
	if _, err := LoadFile(writeCampaign(t, input)); err != nil {
		t.Fatal(err)
	}
}
