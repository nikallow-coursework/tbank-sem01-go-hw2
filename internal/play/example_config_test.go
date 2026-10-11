package play_test

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/play"
	"math/rand/v2"
	"path/filepath"
	"testing"
)

func TestInitialStateFromExample(t *testing.T) {
	t.Parallel()

	config, err := campaign.LoadFile(filepath.Join("..", "..", "examples", "campaign.json"))
	if err != nil {
		t.Fatalf("load example campaign: %v", err)
	}

	rng := rand.New(rand.NewPCG(42, 1))

	_, err = play.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, rng)
	if err != nil {
		t.Fatalf("create initial state from example: %v", err)
	}
}
