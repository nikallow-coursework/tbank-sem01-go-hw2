package game

import "testing"

func TestMaxCashback(t *testing.T) {
	t.Parallel()
	board, err := NewBoard(2)
	if err != nil {
		t.Fatal(err)
	}
	if got := board.MaxCashback(); got != 0 {
		t.Fatalf("empty maximum = %d", got)
	}
	for index, value := range []Cashback{2, 16, 4, 8} {
		board, err = board.WithTile(Position{Row: index / 2, Col: index % 2}, Tile{Cashback: value})
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := board.MaxCashback(); got != 16 {
		t.Fatalf("maximum = %d, want 16", got)
	}
}
