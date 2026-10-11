package play

import (
	"bytes"
	"cashbackmerge/internal/game"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestPickCashbackIntervals(t *testing.T) {
	t.Parallel()

	rules := []game.SpawnRule{
		{Cashback: 1, Weight: 850000},
		{Cashback: 4, Weight: 0},
		{Cashback: 2, Weight: 150000},
	}
	tests := []struct {
		ticket uint64
		want   game.Cashback
	}{
		{0, 1},
		{849999, 1},
		{850000, 2},
		{999999, 2},
	}

	for _, test := range tests {
		if got := pickCashback(rules, test.ticket); got != test.want {
			t.Fatalf("ticket %d gave %d; want %d", test.ticket, got, test.want)
		}
	}
}

func TestSpawnUsesOnlyEmptyCell(t *testing.T) {
	t.Parallel()

	b := testBoard(t, 2, 1, 2, 0, 4)
	before := b.Cells()

	got, err := spawnTile(b, []game.SpawnRule{{Cashback: 2, Weight: 1000000}}, rand.New(rand.NewPCG(42, 1)))
	if err != nil {
		t.Fatal(err)
	}

	want := []game.Tile{{Cashback: 1}, {Cashback: 2}, {Cashback: 2}, {Cashback: 4}}
	if !slices.Equal(got.Cells(), want) {
		t.Fatalf("board = %v; want %v", got.Cells(), want)
	}

	if !slices.Equal(b.Cells(), before) {
		t.Fatal("spawn changed source")
	}
}

func TestFullBoardDoesNotConsumeRNG(t *testing.T) {
	t.Parallel()

	b := testBoard(t, 2, 1, 2, 4, 8)
	source := rand.NewPCG(42, 1)
	before := sourceBytes(t, source)

	if _, err := spawnTile(b, []game.SpawnRule{{Cashback: 1, Weight: 1000000}}, rand.New(source)); err == nil {
		t.Fatal("full board accepted")
	}

	if !bytes.Equal(before, sourceBytes(t, source)) {
		t.Fatal("failed spawn consumed RNG")
	}
}
