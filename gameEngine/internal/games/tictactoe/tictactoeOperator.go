package tictactoe

import (
	"errors"
	"fmt"
	"lowLevelDesign/gameEngine/internal/player"
)

var MoveExhausted = errors.New("Move Invalid, Retry's Exhausted!")

const NUM_RETRY = 3

type TicTacToeOperator struct {
	State   TicTacToe
	Player1 player.Player[TicTacToe, TicTacToeMove]
	Player2 player.Player[TicTacToe, TicTacToeMove]
}

func NewTicTacToeOperator() *TicTacToeOperator {
	return &TicTacToeOperator{*NewTicTacToe(), NewHumanPlayer(), NewHumanPlayer()}
}

func (t *TicTacToeOperator) PlayTurn(p player.Player[TicTacToe, TicTacToeMove], sign Mark) error {
	for attempt := 0; attempt <= NUM_RETRY; attempt++ {
		move, err := p.PlayMove(t.State)
		if err == nil {
			move.Sign = sign
			err = t.State.MakeMove(move)
		}
		if err == nil {
			return nil // Move succeeded; don't ask for another one.
		}

		retriesLeft := NUM_RETRY - attempt
		fmt.Printf("%v. Retries left: %d\n", err, retriesLeft)
	}

	return MoveExhausted
}

func (t *TicTacToeOperator) Play() error {
	fmt.Println("First Person to go choses X")
	turn := 1 // turn being 1 means first person is playing and 0 means otherwise
	for t.State.IsComplete() == false {
		if turn == 1 {
			t.PlayTurn(t.Player1, MarkX)
		} else {
			t.PlayTurn(t.Player2, MarkO)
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
