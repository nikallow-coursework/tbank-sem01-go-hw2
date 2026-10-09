package campaign

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readExample(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "campaign.json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func exampleInput(t *testing.T) configJSON {
	t.Helper()

	var input configJSON
	if err := json.Unmarshal(readExample(t), &input); err != nil {
		t.Fatal(err)
	}
	return input
}

func writeJSON(t *testing.T, data []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeCampaign(t *testing.T, input configJSON) string {
	t.Helper()

	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	return writeJSON(t, data)
}

func TestLoadExample(t *testing.T) {
	t.Parallel()

	config, err := LoadFile(filepath.Join("..", "..", "examples", "campaign.json"))
	if err != nil {
		t.Fatal(err)
	}

	if config.BoardSize != 4 || config.MovesLimit != 100 {
		t.Fatalf("wrong board size or moves limit: %+v", config)
	}

	if len(config.SpawnRules) != 2 ||
		config.SpawnRules[0].Weight != 850_000 ||
		config.SpawnRules[1].Weight != 150_000 {
		t.Fatalf("wrong spawn rules: %+v", config.SpawnRules)
	}

	if config.MaxRewardCashback != 32 ||
		config.MaxRewardAllowedRate != 200_000 {
		t.Fatalf("wrong reward parameters: %+v", config)
	}

	if len(config.RewardTable) < 5 ||
		config.RewardTable[3].Cashback != 16 ||
		config.RewardTable[3].Reward != 500 {
		t.Fatalf("wrong reward table: %+v", config.RewardTable)
	}
}

func TestLoadRejectsInvalidParameters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(*configJSON)
		field  string
	}{
		{"zero limit", func(c *configJSON) { c.MovesLimit = 0 }, "movesLimit"},
		{"empty spawn", func(c *configJSON) { c.SpawnRules = nil }, "spawnRules"},
		{"negative probability", func(c *configJSON) { c.SpawnRules[0].Probability = "-0.1" }, "probability"},
		{"probability above one", func(c *configJSON) { c.SpawnRules[0].Probability = "1.1" }, "probability"},
		{"sum below one", func(c *configJSON) { c.SpawnRules[0].Probability = "0.80" }, "sum"},
		{"sum above one", func(c *configJSON) { c.SpawnRules[0].Probability = "0.90" }, "sum"},
		{"invalid spawn cashback", func(c *configJSON) { c.SpawnRules[0].Cashback = "3" }, "cashback"},
		{"missing cap", func(c *configJSON) { c.MaxRewardCashback = "" }, "maxRewardCashback"},
		{"invalid cap", func(c *configJSON) { c.MaxRewardCashback = "3" }, "maxRewardCashback"},
		{"missing rate", func(c *configJSON) { c.MaxRewardAllowedRate = "" }, "maxRewardAllowedRate"},
		{"invalid rate", func(c *configJSON) { c.MaxRewardAllowedRate = "1.1" }, "maxRewardAllowedRate"},
		{"invalid reward cashback", func(c *configJSON) { c.RewardTable[0].Cashback = "3" }, "cashback"},
		{"negative reward", func(c *configJSON) { c.RewardTable[0].Reward = "-1" }, "reward"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := exampleInput(t)
			test.change(&input)

			_, err := LoadFile(writeCampaign(t, input))
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("error = %v; want error containing %q", err, test.field)
			}
		})
	}
}

func TestLoadAllowsZeroProbability(t *testing.T) {
	t.Parallel()

	input := exampleInput(t)
	input.SpawnRules[0].Probability = "0"
	input.SpawnRules[1].Probability = "1"

	if _, err := LoadFile(writeCampaign(t, input)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAllowsRepeatedSpawnCashback(t *testing.T) {
	t.Parallel()

	input := exampleInput(t)
	input.SpawnRules[1].Cashback = input.SpawnRules[0].Cashback

	if _, err := LoadFile(writeCampaign(t, input)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadBoardSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  int
	}{
		{"default", "", 4},
		{"three", "3", 3},
		{"five", "5", 5},
		{"zero", "0", 0},
	}

	data := readExample(t)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}

			if test.value == "" {
				delete(fields, "boardSize")
			} else {
				fields["boardSize"] = json.RawMessage(test.value)
			}

			changed, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}

			config, err := LoadFile(writeJSON(t, changed))
			if err != nil {
				t.Fatal(err)
			}
			if config.BoardSize != test.want {
				t.Fatalf("boardSize = %d; want %d", config.BoardSize, test.want)
			}
		})
	}
}

func TestLoadFileErrors(t *testing.T) {
	t.Parallel()

	_, err := LoadFile(filepath.Join(t.TempDir(), "missing.json"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v; want fs.ErrNotExist", err)
	}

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
			_, err := LoadFile(writeJSON(t, []byte(test.data)))
			if err == nil || !strings.Contains(err.Error(), "decode campaign") {
				t.Fatalf("error = %v; want JSON decoding error", err)
			}
		})
	}
}
