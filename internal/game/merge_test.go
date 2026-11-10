package game

import (
	"slices"
	"testing"
)

func tiles(values ...Cashback) []Tile {
	res := make([]Tile, len(values))

	for idx, value := range values {
		res[idx] = Tile{Cashback: value}
	}

	return res
}

func TestMergeLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input, want []Tile
		score       uint64
	}{
		{"pair", tiles(1, 1, 0, 0), tiles(2, 0, 0, 0), 2},
		{"triple", tiles(1, 1, 1, 0), tiles(2, 1, 0, 0), 2},
		{"two equal pairs", tiles(1, 1, 1, 1), tiles(2, 2, 0, 0), 4},
		{"two different pairs", tiles(2, 2, 4, 4), tiles(4, 8, 0, 0), 12},
		{"no double merge", tiles(1, 1, 2, 0), tiles(2, 2, 0, 0), 2},
		{"merge across gaps", tiles(1, 0, 1, 0), tiles(2, 0, 0, 0), 2},
		{"shift without merge", tiles(0, 1, 0, 2), tiles(1, 2, 0, 0), 0},
		{"unchanged", tiles(1, 2, 4, 8), tiles(1, 2, 4, 8), 0},
		{"empty", tiles(0, 0, 0, 0), tiles(0, 0, 0, 0), 0},
		{"size two", tiles(2, 2), tiles(4, 0), 4},
		{"size three", tiles(1, 1, 1), tiles(2, 1, 0), 2},
		{"size five", tiles(1, 1, 2, 2, 2), tiles(2, 4, 2, 0, 0), 6},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			before := slices.Clone(tc.input)
			got, score, err := mergeLine(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("line = %v, want %v", got, tc.want)
			}
			if score != tc.score {
				t.Errorf("score = %d, want %d", score, tc.score)
			}
			if !slices.Equal(tc.input, before) {
				t.Fatal("merge changed the input")
			}
		})
	}
}

func TestMergeLineRejectsOverflow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []Tile
	}{
		{"tile", tiles(1<<63, 1<<63)},
		{"score", tiles(1<<62, 1<<62, 1<<62, 1<<62)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			before := slices.Clone(tc.in)
			if _, _, err := mergeLine(tc.in); err == nil {
				t.Fatal("overflow accepted")
			}
			if !slices.Equal(tc.in, before) {
				t.Fatal("failed merge changed input")
			}
		})
	}
}
