package campaign

import (
	"cashbackmerge/internal/game"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadExample(t *testing.T) {
	t.Parallel()

	if _, err := LoadFile(filepath.Join("..", "..", "examples", "campaign.json")); err != nil {
		t.Fatal(err)
	}
}

func TestParseConfig(t *testing.T) {
	t.Parallel()

	config, err := parseConfig(validInput())
	if err != nil {
		t.Fatal(err)
	}

	if config.BoardSize != 4 || config.MovesLimit != 100 {
		t.Fatalf("wrong board size or moves limit: %+v", config)
	}

	wantRules := []game.SpawnRule{
		{Cashback: 1, Weight: 850_000},
		{Cashback: 2, Weight: 150_000},
	}
	if !slices.Equal(config.SpawnRules, wantRules) {
		t.Fatalf("spawn rules = %v; want %v", config.SpawnRules, wantRules)
	}

	if config.MaxRewardCashback != 32 ||
		config.MaxRewardAllowedRate != 200_000 {
		t.Fatalf("wrong reward parameters: %+v", config)
	}

	wantRewards := []Reward{
		{Cashback: 2, Reward: 0},
		{Cashback: 4, Reward: 50},
		{Cashback: 8, Reward: 150},
		{Cashback: 16, Reward: 500},
		{Cashback: 32, Reward: 2000},
		{Cashback: 1, Reward: 0},
	}
	if !slices.Equal(config.RewardTable, wantRewards) {
		t.Fatalf("reward table = %v; want %v", config.RewardTable, wantRewards)
	}
}

func TestParseConfigRejectsInvalidParameters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(*configJSON)
		field  string
	}{
		{"zero limit", func(c *configJSON) { c.MovesLimit = 0 }, "movesLimit"},
		{"empty spawn", func(c *configJSON) { c.SpawnRules = nil }, "spawnRules must not be empty"},
		{"invalid cap", func(c *configJSON) { c.MaxRewardCashback = "3" }, "maxRewardCashback"},
		{"invalid rate", func(c *configJSON) { c.MaxRewardAllowedRate = "1.1" }, "maxRewardAllowedRate"},
		{"negative reward", func(c *configJSON) { c.RewardTable[0].Reward = "-1" }, "rewardTable[0].reward"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			input := validInput()
			test.change(&input)

			_, err := parseConfig(input)
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("error = %v; want error containing %q", err, test.field)
			}
		})
	}
}

func TestParseSpawnRulesRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		rules []spawnRuleJSON
		field string
	}{
		{"empty", nil, "spawnRules must not be empty"},
		{"negative probability", []spawnRuleJSON{{Cashback: "1", Probability: "-0.1"}}, "spawnRules[0].probability"},
		{"sum below one", []spawnRuleJSON{{Cashback: "1", Probability: "0.9"}}, "probabilities must sum to 1"},
		{"sum above one", []spawnRuleJSON{
			{Cashback: "1", Probability: "0.6"},
			{Cashback: "2", Probability: "0.6"},
		}, "probabilities must sum to 1"},
		{"invalid cashback", []spawnRuleJSON{{Cashback: "3", Probability: "1"}}, "spawnRules[0].cashback"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := parseSpawnRules(test.rules)
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("error = %v; want error containing %q", err, test.field)
			}
		})
	}
}

func TestParseSpawnRulesAllowsZeroProbability(t *testing.T) {
	t.Parallel()

	input := []spawnRuleJSON{
		{Cashback: "1", Probability: "0"},
		{Cashback: "2", Probability: "1"},
	}
	got, err := parseSpawnRules(input)
	if err != nil {
		t.Fatal(err)
	}
	want := []game.SpawnRule{
		{Cashback: 1, Weight: 0},
		{Cashback: 2, Weight: 1_000_000},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("spawn rules = %v; want %v", got, want)
	}
}

func TestParseSpawnRulesAllowsRepeatedCashback(t *testing.T) {
	t.Parallel()

	input := []spawnRuleJSON{
		{Cashback: "1", Probability: "0.85"},
		{Cashback: "1", Probability: "0.15"},
	}
	got, err := parseSpawnRules(input)
	if err != nil {
		t.Fatal(err)
	}
	want := []game.SpawnRule{
		{Cashback: 1, Weight: 850_000},
		{Cashback: 1, Weight: 150_000},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("spawn rules = %v; want %v", got, want)
	}
}

func TestLoadFileBoardSize(t *testing.T) {
	t.Parallel()

	const fields = `"movesLimit":100,
		"spawnRules":[{"cashback":"1","probability":"1"}],
		"rewardTable":[{"cashback":"2","reward":"0"}],
		"maxRewardCashback":"2","maxRewardAllowedRate":"0.20"}`

	tests := []struct {
		name  string
		field string
		want  int
	}{
		{"default", "", 4},
		{"explicit", `"boardSize":3,`, 3},
		{"zero parsed before board validation", `"boardSize":0,`, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			data := []byte("{" + test.field + fields)
			config, err := LoadFile(writeJSON(t, data))
			if err != nil {
				t.Fatal(err)
			}
			if config.BoardSize != test.want {
				t.Fatalf("boardSize = %d; want %d", config.BoardSize, test.want)
			}
		})
	}
}

func TestLoadFileReportsMissingFile(t *testing.T) {
	t.Parallel()

	_, err := LoadFile(filepath.Join(t.TempDir(), "missing.json"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v; want fs.ErrNotExist", err)
	}
}

func TestLoadFileRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
	}{
		{"malformed JSON", "{"},
		{"multiple JSON values", "{} {}"},
		{"negative unsigned limit", `{"movesLimit":-1}`},
		{"fractional limit", `{"movesLimit":1.5}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := LoadFile(writeJSON(t, []byte(test.data)))
			if err == nil || !strings.Contains(err.Error(), "decode campaign") {
				t.Fatalf("error = %v; want JSON decoding error", err)
			}
		})
	}
}

func TestLoadFileRejectsInvalidParameters(t *testing.T) {
	t.Parallel()

	_, err := LoadFile(writeJSON(t, []byte("{}")))
	if err == nil || !strings.Contains(err.Error(), "movesLimit must be positive") {
		t.Fatalf("error = %v; want movesLimit validation error", err)
	}
}
