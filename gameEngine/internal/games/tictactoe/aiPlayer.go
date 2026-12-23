package tictactoe

import "errors"

var InvalidGameState = errors.New("No Possible Move")

type AiPlayer struct {
	modelName string
}

func (ai *AiPlayer) SetName(name string) {
	ai.modelName = name
}

func (ai *AiPlayer) GetName() string {
	return ai.modelName
}

func (ai *AiPlayer) PlayMove(state TicTacToe) (TicTacToeMove, error) {
	//just chose the first empty cell and select it
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			if state.cells[row][col] == EmptyCell {
				return TicTacToeMove{row, col, EmptyCell}, nil
			}
		}
	}
	return TicTacToeMove{-1, -1, EmptyCell}, InvalidGameState
}

func NewAiPlayer() *AiPlayer {
	return &AiPlayer{"Default AI"}
}
