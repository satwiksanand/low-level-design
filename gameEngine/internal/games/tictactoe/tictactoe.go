package tictactoe

import (
	"fmt"
)

// player definition
type TicTacToe struct {
	cells [3][3]string
}

func (t *TicTacToe) MakeMove(move TicTacToeMove) error {
	fmt.Println("TODO: write the code to validate and make the move on the board")
	return nil
}

func NewTicTacToe() *TicTacToe {
	return &TicTacToe{}
}
