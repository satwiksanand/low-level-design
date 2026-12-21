package main

import (
	"fmt"
	"lowLevelDesign/gameEngine/internal/games/tictactoe"
)

func main() {
	operator := tictactoe.NewTicTacToeOperator()
	err := operator.Play()
	if err != nil {
		fmt.Print(err)
	}
}
