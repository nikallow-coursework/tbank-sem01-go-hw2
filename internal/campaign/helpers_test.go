package campaign

import (
	"os"
	"path/filepath"
	"testing"
)

func validInput() configJSON {
	return configJSON{
		BoardSize:  4,
		MovesLimit: 100,
		SpawnRules: []spawnRuleJSON{
			{Cashback: "1", Probability: "0.85"},
			{Cashback: "2", Probability: "0.15"},
		},
		RewardTable: []rewardJSON{
			{Cashback: "2", Reward: "0"},
			{Cashback: "4", Reward: "50"},
			{Cashback: "8", Reward: "150"},
			{Cashback: "16", Reward: "500"},
			{Cashback: "32", Reward: "2000"},
		},
		MaxRewardCashback:    "32",
		MaxRewardAllowedRate: "0.20",
	}
}

func writeJSON(t *testing.T, data []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
