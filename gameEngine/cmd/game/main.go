package gameengine

import (
	"lowLevelDesign/gameEngine/internal/board"
	"lowLevelDesign/gameEngine/internal/games/tictactoe"
	"lowLevelDesign/gameEngine/internal/player"
)

func main() {
	var game board.Board[tictactoe.TicTacToeMove] = tictactoe.NewTicTacToe()

	var pl player.Player[tictactoe.TicTacToe, tictactoe.TicTacToeMove] = tictactoe.NewHumanPlayer()
}
