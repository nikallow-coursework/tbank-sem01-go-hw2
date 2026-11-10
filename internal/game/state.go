package game

// State stores the board and the game counters.
type State struct {
	Board      Board
	MovesLimit uint64
	MovesUsed  uint64
	Score      uint64
	Finished   bool
}
