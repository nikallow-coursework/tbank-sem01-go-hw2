package main

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"fmt"
	"strings"
)

// run loads the campaign and prints the initial board.
func run(configPath string, seed uint64) error {
	if configPath == "" {
		return fmt.Errorf("config is required")
	}

	config, err := campaign.LoadFile(configPath)
	if err != nil {
		return err
	}
	state, err := game.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, seed)
	if err != nil {
		return err
	}
	return printBoard(state.Board)
}

// printBoard prints empty cells as dots and tiles as cashback percentages.
func printBoard(board game.Board) error {
	cells := board.Cells()
	labels := make([]string, len(cells))
	width := 1
	for index, tile := range cells {
		labels[index] = "."
		if tile.Cashback != 0 {
			labels[index] = fmt.Sprintf("%d%%", tile.Cashback)
		}
		width = max(width, len(labels[index]))
	}
	for index, label := range labels {
		labels[index] = fmt.Sprintf("%*s", width, label)
	}

	size := board.Size()
	lines := make([]string, size)
	for row := range size {
		lines[row] = strings.Join(labels[row*size:(row+1)*size], " ")
	}
	if _, err := fmt.Println(strings.Join(lines, "\n")); err != nil {
		return fmt.Errorf("print board: %w", err)
	}

	return nil
}
