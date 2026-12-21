package tictactoe

import "fmt"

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
		fmt.Println("Invalid Input")
		return TicTacToeMove{0, 0, "-"}, fmt.Errorf("")
	}
	return TicTacToeMove{row, col, "-"}, nil // temporary data is being sent here, so that operator can fix it.
}

func NewHumanPlayer() *HumanPlayer {
	return &HumanPlayer{"satwik"}
}
