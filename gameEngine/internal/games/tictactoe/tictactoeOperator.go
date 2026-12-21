package tictactoe

import (
	"fmt"
	"lowLevelDesign/gameEngine/internal/player"
)

type TicTacToeOperator struct {
	State   TicTacToe
	Player1 player.Player[TicTacToe, TicTacToeMove]
	Player2 player.Player[TicTacToe, TicTacToeMove]
}

func NewTicTacToeOperator() *TicTacToeOperator {
	return &TicTacToeOperator{*NewTicTacToe(), NewHumanPlayer(), NewHumanPlayer()}
}

func (t *TicTacToeOperator) Play() {
	fmt.Println("First Person to go choses X")
	turn := 1 // turn being 1 means first person is playing and 0 means otherwise
	for t.State.IsComplete() == false {
		if turn == 1 {
			move, err := t.Player1.PlayMove(t.State)
			if err != nil {
				fmt.Print(err.Error())
				return
			}
			move.Sign = "X"
			err = t.State.MakeMove(move)
			if err != nil {
				fmt.Print(err)
				return
			}
		} else {
			move, err := t.Player2.PlayMove(t.State)
			if err != nil {
				fmt.Print(err.Error())
				return
			}
			move.Sign = "O"
			err = t.State.MakeMove(move)
			if err != nil {
				fmt.Print(err)
				return
			}
		}
		turn = 1 - turn
	}
	gameResult, err := t.State.FindGameResult()
	if err != nil {
		fmt.Print(err)
		return
	}
	switch gameResult {
	case X_WON:
		fmt.Print("X Won")
	case O_WON:
		fmt.Print("O Won")
	case DRAW:
		fmt.Print("Game Drawn")
	}
}
