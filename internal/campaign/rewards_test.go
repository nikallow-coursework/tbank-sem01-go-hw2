package campaign

import (
	"cashbackmerge/internal/game"
	"slices"
	"strings"
	"testing"
)

func TestValidateRewardsRejectsIncompleteOrAmbiguousMapping(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		rewards  []Reward
		capValue game.Cashback
		field    string
	}{
		{"empty", nil, 32, "rewardTable must not be empty"},
		{"missing 16", []Reward{{Cashback: 2}, {Cashback: 4}, {Cashback: 8}, {Cashback: 32}}, 32, "missing cashback 16"},
		{"missing cap", []Reward{{Cashback: 2}, {Cashback: 4}, {Cashback: 8}, {Cashback: 16}}, 32, "missing cashback 32"},
		{"duplicate", []Reward{{Cashback: 2}, {Cashback: 4, Reward: 50}, {Cashback: 4, Reward: 100}}, 4, "duplicate cashback 4"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := validateRewards(test.rewards, test.capValue)
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("error = %v; want %q", err, test.field)
			}
		})
	}
}

func TestValidateRewardsDefaultsOne(t *testing.T) {
	t.Parallel()

	got, err := validateRewards([]Reward{{Cashback: 2, Reward: 50}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []Reward{{Cashback: 2, Reward: 50}, {Cashback: 1, Reward: 0}}
	if !slices.Equal(got, want) {
		t.Fatalf("rewards = %v; want %v", got, want)
	}
}

func TestValidateRewardsPreservesExplicitOne(t *testing.T) {
	t.Parallel()

	input := []Reward{{Cashback: 1, Reward: 7}, {Cashback: 2, Reward: 50}}
	got, err := validateRewards(input, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []Reward{{Cashback: 1, Reward: 7}, {Cashback: 2, Reward: 50}}
	if !slices.Equal(got, want) {
		t.Fatalf("rewards = %v; want %v", got, want)
	}
}

func TestValidateRewardsAllowsEqualRewardsAndLevelsAboveCap(t *testing.T) {
	t.Parallel()

	input := []Reward{{Cashback: 1, Reward: 0}, {Cashback: 2, Reward: 50}, {Cashback: 4, Reward: 50}}
	if _, err := validateRewards(input, 2); err != nil {
		t.Fatal(err)
	}
}

func TestParseRewardsRejectsInvalidNumbers(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		cashback string
		reward   string
		field    string
	}{
		{"invalid cashback", "3", "0", "rewardTable[0].cashback"},
		{"negative reward", "2", "-1", "rewardTable[0].reward"},
		{"malformed reward", "2", "abc", "rewardTable[0].reward"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := parseRewards([]rewardJSON{{Cashback: test.cashback, Reward: test.reward}})
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("error = %v; want error containing %q", err, test.field)
			}
		})
	}
}

func TestParseConfigRejectsIncompleteRewards(t *testing.T) {
	t.Parallel()

	input := validInput()
	input.RewardTable = []rewardJSON{{Cashback: "2", Reward: "0"}}
	_, err := parseConfig(input)
	if err == nil || !strings.Contains(err.Error(), "missing cashback 4") {
		t.Fatalf("error = %v; want missing cashback 4", err)
	}
}

func TestValidateRewardsLargestCashbackCap(t *testing.T) {
	t.Parallel()

	var rewards []Reward
	for level := game.Cashback(1); ; level *= 2 {
		rewards = append(rewards, Reward{Cashback: level, Reward: 0})
		if level == 1<<63 {
			break
		}
	}
	if _, err := validateRewards(rewards, 1<<63); err != nil {
		t.Fatal(err)
	}
}
