// Package main provides the command-line entry point for Cashback Merge.
package main

import (
	"bufio"
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/play"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"
)

// run starts one seeded game in interactive or replay mode.
func run(configPath string, seed uint64, moves string, in io.Reader, out io.Writer) error {
	if configPath == "" {
		return fmt.Errorf("config is required")
	}

	config, err := campaign.LoadFile(configPath)
	if err != nil {
		return err
	}

	rng := rand.New(rand.NewPCG(seed, 1))
	state, err := play.NewInitialState(config.BoardSize, config.MovesLimit, config.SpawnRules, rng)
	if err != nil {
		return err
	}

	if moves != "" {
		state, err = runReplay(state, config.SpawnRules, rng, moves, out)
	} else {
		state, err = runInteractive(state, config.SpawnRules, rng, in, out)
	}
	if err != nil {
		return err
	}

	if !state.Finished {
		return nil
	}

	maximum := state.Board.MaxCashback()
	reward, err := config.RewardFor(maximum)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(out, "maxTile=%d%% reward=%d\n", maximum, reward); err != nil {
		return fmt.Errorf("print result: %w", err)
	}

	return nil
}

// parseMove translates console commands into game directions
func parseMove(command string) (game.Move, error) {
	switch strings.ToUpper(strings.TrimSpace(command)) {
	case "W", "UP":
		return game.Up, nil
	case "S", "DOWN":
		return game.Down, nil
	case "A", "LEFT":
		return game.Left, nil
	case "D", "RIGHT":
		return game.Right, nil
	default:
		return "", fmt.Errorf("unknown move %q", command)
	}
}

// runReplay validates the move list and prints the final state without reading input.
func runReplay(state game.State, rules []game.SpawnRule, rng *rand.Rand, rawMoves string, out io.Writer) (game.State, error) {
	commands := strings.Split(rawMoves, ",")
	moves := make([]game.Move, len(commands))
	for index, command := range commands {
		move, err := parseMove(command)
		if err != nil {
			return state, fmt.Errorf("move %d: %w", index+1, err)
		}

		moves[index] = move
	}

	for _, move := range moves {
		if state.Finished {
			break
		}

		nextState, _, err := play.ApplyMove(state, move, rules, rng)
		if err != nil {
			return state, err
		}

		state = nextState
	}

	if err := printState(state, out); err != nil {
		return state, err
	}

	if _, err := fmt.Fprintf(out, "finished=%t\n", state.Finished); err != nil {
		return state, fmt.Errorf("print replay status: %w", err)
	}

	return state, nil
}

// runInteractive reads one command per line until quit, EOF or game completion.
func runInteractive(state game.State, rules []game.SpawnRule, rng *rand.Rand, in io.Reader, out io.Writer) (game.State, error) {
	if err := printState(state, out); err != nil {
		return state, err
	}

	if _, err := fmt.Fprintln(out, "w=UP a=LEFT s=DOWN d=RIGHT, q=quit (Enter)"); err != nil {
		return state, fmt.Errorf("print controls: %w", err)
	}

	scanner := bufio.NewScanner(in)
	for !state.Finished {
		if _, err := fmt.Fprint(out, "move: "); err != nil {
			return state, fmt.Errorf("print prompt: %w", err)
		}

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return state, fmt.Errorf("read command: %w", err)
			}

			return state, nil
		}

		command := strings.TrimSpace(scanner.Text())
		if strings.EqualFold(command, "q") {
			return state, nil
		}

		move, err := parseMove(command)
		if err != nil {
			if _, writeErr := fmt.Fprintln(out, "unknown command; use w/a/s/d or q"); writeErr != nil {
				return state, fmt.Errorf("print command hint: %w", writeErr)
			}

			continue
		}

		nextState, changed, err := play.ApplyMove(state, move, rules, rng)
		if err != nil {
			return state, err
		}

		state = nextState

		if !changed {
			if _, err := fmt.Fprintln(out, "board did not change"); err != nil {
				return state, fmt.Errorf("print unchanged move: %w", err)
			}

			continue
		}

		if err := printState(state, out); err != nil {
			return state, err
		}
	}

	return state, nil
}

// printState prints the board and counters for both console modes.
func printState(state game.State, out io.Writer) error {
	if err := printBoard(state.Board, out); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(out, "moves=%d/%d score=%d\n", state.MovesUsed, state.MovesLimit, state.Score); err != nil {
		return fmt.Errorf("print state: %w", err)
	}

	return nil
}

// printBoard prints empty cells as dots and tiles as cashback percentages.
func printBoard(board game.Board, out io.Writer) error {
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

	if _, err := fmt.Fprintln(out, strings.Join(lines, "\n")); err != nil {
		return fmt.Errorf("print board: %w", err)
	}

	return nil
}
