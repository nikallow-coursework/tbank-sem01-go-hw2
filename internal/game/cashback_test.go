package game_test

import (
	"cashbackmerge/internal/game"
	"testing"
)

func TestParseCashback(t *testing.T) {
	t.Parallel()

	valid := []struct {
		raw  string
		want game.Cashback
	}{
		{"1", 1},
		{"2", 2},
		{"32", 32},
		{"9223372036854775808", 1 << 63},
	}

	for _, tt := range valid {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()

			value, err := game.ParseCashback(tt.raw)
			if err != nil || value != tt.want || !value.IsValid() {
				t.Fatalf("ParseCashback(%q) = %d, %v; want %d", tt.raw, value, err, tt.want)
			}
		})
	}

	invalid := []string{
		"", "0", "3", "-1", "+1", "1.5", "1%", "1e2", " 2",
		"18446744073709551616",
	}

	for _, raw := range invalid {
		t.Run("invalid/"+raw, func(t *testing.T) {
			t.Parallel()

			if _, err := game.ParseCashback(raw); err == nil {
				t.Fatalf("ParseCashback(%q) unexpectedly succeeded", raw)
			}
		})
	}
}
