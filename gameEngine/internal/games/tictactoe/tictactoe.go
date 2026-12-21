package tictactoe

import (
	"errors"
	"fmt"
	"strings"
)

type GameResult int

const (
	X_WON GameResult = iota
	O_WON
	DRAW
)

var InvalidCoordinate = errors.New("Invalid Board Co-ordinate")
var InvalidMove = errors.New("Unknown Sign (only X and O are allowed)")
var InvalidCell = errors.New("Cell is already occupied")
var GameInconclusive = errors.New("Game is not finished yet")

// player definition
type TicTacToe struct {
	cells [3][3]string
}

func (t *TicTacToe) MakeMove(move TicTacToeMove) error {
	fmt.Println("TODO: write the code to validate and make the move on the board")
	// validation
	if move.Row < 0 || move.Row > 2 || move.Col < 0 || move.Col > 2 {
		return InvalidCoordinate
	}
	if move.Sign != "X" && move.Sign != "O" {
		return InvalidMove
	}
	if t.cells[move.Row][move.Col] != "" {
		return InvalidCell
	}
	t.cells[move.Row][move.Col] = move.Sign
	return nil
}

func NewTicTacToe() *TicTacToe {
	return &TicTacToe{}
}

func (t TicTacToe) String() string {
	var sb strings.Builder

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			cell := t.cells[i][j]
			if cell == "" { // Use `cell == ""` if your grid stores strings
				sb.WriteString("   ")
			} else {
				sb.WriteString(" ")
				sb.WriteString(cell) // Use `sb.WriteString(cell)` if storing strings
				sb.WriteString(" ")
			}

			if j < 2 {
				sb.WriteString("|")
			}
		}
		sb.WriteString("\n")

		if i < 2 {
			sb.WriteString("---+---+---\n")
		}
	}
	return sb.String()
}

func (t *TicTacToe) IsComplete() bool {
	for i := 0; i < 3; i++ {
		if isWinningLine(t.cells[i][0], t.cells[i][1], t.cells[i][2]) ||
			isWinningLine(t.cells[0][i], t.cells[1][i], t.cells[2][i]) {
			return true
		}
	}

	if isWinningLine(t.cells[0][0], t.cells[1][1], t.cells[2][2]) ||
		isWinningLine(t.cells[0][2], t.cells[1][1], t.cells[2][0]) {
		return true
	}

	for i := range t.cells {
		for j := range t.cells[i] {
			if t.cells[i][j] == "" {
				return false
			}
		}
	}

	return true
}

func isWinningLine(a, b, c string) bool {
	return a != "" && a == b && b == c
}

func (t *TicTacToe) FindGameResult() (GameResult, error) {
	for i := 0; i < 3; i++ {
		if isWinningLine(t.cells[i][0], t.cells[i][1], t.cells[i][2]) ||
			isWinningLine(t.cells[0][i], t.cells[1][i], t.cells[2][i]) {
			if isWinningLine(t.cells[i][0], t.cells[i][1], t.cells[i][2]) {
				if t.cells[i][0] == "X" {
					return X_WON, nil
				} else {
					return O_WON, nil
				}
			} else {
				if t.cells[0][i] == "X" {
					return X_WON, nil
				} else {
					return O_WON, nil
				}
			}
		}
	}

	if isWinningLine(t.cells[0][0], t.cells[1][1], t.cells[2][2]) ||
		isWinningLine(t.cells[0][2], t.cells[1][1], t.cells[2][0]) {
		if isWinningLine(t.cells[0][0], t.cells[1][1], t.cells[2][2]) {
			if t.cells[0][0] == "X" {
				return X_WON, nil
			} else {
				return O_WON, nil
			}
		} else {
			if t.cells[0][2] == "X" {
				return X_WON, nil
			} else {
				return O_WON, nil
			}
		}
	}

	for i := range t.cells {
		for j := range t.cells[i] {
			if t.cells[i][j] == "" {
				return DRAW, GameInconclusive
			}
		}
	}

	return DRAW, nil
}
