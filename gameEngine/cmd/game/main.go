package main

import (
	"lowLevelDesign/gameEngine/internal/games/tictactoe"
)

func main() {
	operator := tictactoe.NewTicTacToeOperator()
	operator.Play()
}
