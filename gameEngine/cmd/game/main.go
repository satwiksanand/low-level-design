package main

import (
	"fmt"
	"lowLevelDesign/gameEngine/internal/games/tictactoe"
	"lowLevelDesign/gameEngine/internal/player"
)

func main() {
	operator := tictactoe.NewTicTacToeOperator()
	err := operator.Play()
	if err != nil {
		fmt.Print(err)
	}
	//type check if the HumanPlayer implements the Player interface.
	var _ player.Player[tictactoe.TicTacToe, tictactoe.TicTacToeMove] = (*tictactoe.HumanPlayer)(nil)
}
