package campaign

import "testing"

func TestParseProbability(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		raw  string
		want uint64
	}{
		{raw: "0", want: 0},
		{raw: "1", want: 1_000_000},
		{raw: "0.85", want: 850_000},
		{raw: "0.15", want: 150_000},
		{raw: "0.20", want: 200_000},
		{raw: "0.000001", want: 1},
	} {
		t.Run(test.raw, func(t *testing.T) {
			t.Parallel()
			got, err := parseProbability(test.raw)
			if err != nil || got != test.want {
				t.Fatalf("parseProbability(%q) = %d, %v; want %d", test.raw, got, err, test.want)
			}
		})
	}
}

func TestParseProbabilityRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "abc", "-0.1", "1.1", "0.0000001"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			if _, err := parseProbability(raw); err == nil {
				t.Fatalf("invalid probability %q accepted", raw)
			}
		})
	}
}
