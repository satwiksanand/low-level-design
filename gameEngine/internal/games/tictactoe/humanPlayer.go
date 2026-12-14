package tictactoe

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
	return TicTacToeMove{0, 0}, nil
}

func NewHumanPlayer() *HumanPlayer {
	return &HumanPlayer{"satwik"}
}
