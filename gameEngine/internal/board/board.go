package board

type Board[M any] interface {
	MakeMove(move M) error
	IsComplete() bool
}
