// ? In GO, by default attributes are copied by value unless the struct contains an attribute which is reference typed(slices, map, pointers or channels) in which case they will be shallow copied.

package creationaldesignpatterns

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
)

type Board struct {
	N    int
	mu   sync.Mutex
	Grid [][]int
	Turn int
}

func NewBoard() *Board {
	var board Board
	board.N = 3
	board.Grid = make([][]int, board.N)
	for i := range board.Grid {
		board.Grid[i] = make([]int, board.N)
	}
	for i := range board.Grid {
		for j := range board.Grid[i] {
			board.Grid[i][j] = rand.Intn(30)
			fmt.Print(board.Grid[i][j], " ")
		}
		fmt.Println()
	}
	return &board
}

func (b *Board) Clone() *Board {
	b.mu.Lock()
	defer b.mu.Unlock()

	gridCopy := make([][]int, len(b.Grid))
	for i := range b.Grid {
		fmt.Println(i)
		gridCopy[i] = slices.Clone(b.Grid[i])
	}
	return &Board{
		N:    b.N,
		Grid: gridCopy,
		Turn: 1 - b.Turn,
	}
}
