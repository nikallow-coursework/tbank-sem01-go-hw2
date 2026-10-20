package campaign

import (
	"fmt"
	"math/big"
)

// ProbabilityScale is the number of millionths representing a probability of 1.
const ProbabilityScale uint64 = 1_000_000

func parseProbability(raw string) (uint64, error) {
	value, ok := new(big.Rat).SetString(raw)
	if !ok {
		return 0, fmt.Errorf("probability %q is not a number", raw)
	}

	if value.Sign() < 0 || value.Cmp(big.NewRat(1, 1)) > 0 {
		return 0, fmt.Errorf("probability %q must be between 0 and 1", raw)
	}

	value.Mul(value, big.NewRat(int64(ProbabilityScale), 1))
	if !value.IsInt() {
		return 0, fmt.Errorf("probability %q must be an exact multiple of 0.000001", raw)
	}

	return value.Num().Uint64(), nil
}
