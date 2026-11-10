package play

import (
	"cashbackmerge/internal/game"
	"math/rand/v2"
	"testing"
)

func testBoard(t *testing.T, size int, values ...game.Cashback) game.Board {
	t.Helper()

	b, err := game.NewBoard(size)
	if err != nil {
		t.Fatal(err)
	}

	if len(values) != size*size {
		t.Fatalf("test board has %d cells; want %d", len(values), size*size)
	}

	for index, value := range values {
		if value == 0 {
			continue
		}

		b, err = b.WithTile(game.Position{Row: index / size, Col: index % size}, game.Tile{Cashback: value})
		if err != nil {
			t.Fatal(err)
		}
	}

	return b
}

func sourceBytes(t *testing.T, source *rand.PCG) []byte {
	t.Helper()

	data, err := source.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	return data
}
