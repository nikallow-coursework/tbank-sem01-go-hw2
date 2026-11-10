package game

// MaxCashback returns the largest tile value, or zero for an empty board.
func (b Board) MaxCashback() Cashback {
	var maximum Cashback
	for _, tile := range b.cells {
		maximum = max(maximum, tile.Cashback)
	}
	return maximum
}
