package tictactoe

import (
	"errors"
	"fmt"
)

var InvalidInput = errors.New("Invalid Input")

type HumanPlayer struct {
	name string
}

func (h *HumanPlayer) SetName(nm string) {
	h.name = nm
}

func (h *HumanPlayer) GetName() string {
	return h.name
}

func (h *HumanPlayer) PlayMove(state TicTacToe) (TicTacToeMove, error) {
	//read the move from the human player.
	fmt.Print(state)

	var row int
	var col int

	_, err := fmt.Scan(&row, &col)
	if err != nil {
		return TicTacToeMove{0, 0, EmptyCell}, InvalidInput
	}
	return TicTacToeMove{row, col, EmptyCell}, nil // temporary data is being sent here, so that operator can fix it.
}

func NewHumanPlayer() *HumanPlayer {
	//the logic to let the user enter their name before playing.
	var name string
	fmt.Print("Please enter your name: ")
	fmt.Scan(&name)
	return &HumanPlayer{name}
}
