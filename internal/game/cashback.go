package game

import (
	"fmt"
	"strconv"
)

type Cashback uint64

type Tile struct {
	Cashback Cashback
}

func (c Cashback) IsValid() bool {
	return c > 0 && c&(c-1) == 0
}

func ParseCashback(raw string) (Cashback, error) {
	if raw == "" {
		return 0, fmt.Errorf("cashback must not be empty")
	}

	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("cashback %q must contain only decimal digits", raw)
		}
	}

	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse cashback %q: %w", raw, err)
	}

	cashback := Cashback(value)
	if !cashback.IsValid() {
		return 0, fmt.Errorf("cashback %q must be a positive power of two", raw)
	}

	return cashback, nil
}
