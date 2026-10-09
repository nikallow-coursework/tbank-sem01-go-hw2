package campaign

import (
	"encoding/json"
	"os"
	"path/filepath"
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
