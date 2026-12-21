package tictactoe

import (
	"errors"
	"fmt"
	"lowLevelDesign/gameEngine/internal/player"
)

var MoveExhausted = errors.New("Move Invalid, Retry's Exhausted!")

var NUM_RETRY = 3

type TicTacToeOperator struct {
	State   TicTacToe
	Player1 player.Player[TicTacToe, TicTacToeMove]
	Player2 player.Player[TicTacToe, TicTacToeMove]
}

func NewTicTacToeOperator() *TicTacToeOperator {
	return &TicTacToeOperator{*NewTicTacToe(), NewHumanPlayer(), NewHumanPlayer()}
}

func (t *TicTacToeOperator) Play() error {
	fmt.Println("First Person to go choses X")
	turn := 1 // turn being 1 means first person is playing and 0 means otherwise
	for t.State.IsComplete() == false {
		if turn == 1 {
			for ind := 1; ind <= NUM_RETRY; ind += 1 {
				message := fmt.Sprintf("Num of retry left: %d", NUM_RETRY-ind)
				errorResolved := true
				move, err := t.Player1.PlayMove(t.State)
				if err != nil {
					fmt.Println(err)
					fmt.Println(message)
					errorResolved = false
				} else {
					move.Sign = "X"
					err = t.State.MakeMove(move)
					if err != nil {
						fmt.Println(err)
						fmt.Println(message)
						errorResolved = false
					}
				}
				if errorResolved {
					break
				} else if ind == NUM_RETRY {
					return MoveExhausted
				}
			}
		} else {
			for ind := 1; ind <= NUM_RETRY; ind += 1 {
				message := fmt.Sprintf("Num of retry left: %d", NUM_RETRY-ind)
				errorResolved := true
				move, err := t.Player2.PlayMove(t.State)
				if err != nil {
					fmt.Println(err.Error())
					fmt.Println(message)
					errorResolved = false
				} else {
					move.Sign = "O"
					err = t.State.MakeMove(move)
					if err != nil {
						fmt.Println(err)
						fmt.Println(message)
						errorResolved = false
					}
				}
				if errorResolved {
					break
				} else if ind == NUM_RETRY {
					return MoveExhausted
				}
			}
		}
		turn = 1 - turn
	}
	gameResult, err := t.State.FindGameResult()
	if err != nil {
		return err
	}
	switch gameResult {
	case X_WON:
		fmt.Print("X Won")
	case O_WON:
		fmt.Print("O Won")
	case DRAW:
		fmt.Print("Game Drawn")
	}
	return nil
}
