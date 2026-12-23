package player

type Player[S, M any] interface {
	SetName(name string)
	GetName() string
	PlayMove(state S) (M, error)
}
