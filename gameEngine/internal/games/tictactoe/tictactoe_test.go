package tictactoe

import "testing"

func TestIsComplete(t *testing.T) {
	tests := []struct {
		name  string
		cells [3][3]Mark
		want  bool
	}{
		{
			name: "empty board is incomplete",
			want: false,
		},
		{
			name: "winning row is complete",
			cells: [3][3]Mark{
				{MarkX, MarkX, MarkX},
				{MarkO, MarkO, EmptyCell},
				{EmptyCell, EmptyCell, EmptyCell},
			},
			want: true,
		},
		{
			name: "winning column is complete",
			cells: [3][3]Mark{
				{MarkO, MarkX, EmptyCell},
				{MarkO, MarkX, EmptyCell},
				{EmptyCell, MarkX, MarkO},
			},
			want: true,
		},
		{
			name: "winning diagonal is complete",
			cells: [3][3]Mark{
				{MarkX, MarkO, EmptyCell},
				{MarkO, MarkX, EmptyCell},
				{EmptyCell, EmptyCell, MarkX},
			},
			want: true,
		},
		{
			name: "full board without winner is complete",
			cells: [3][3]Mark{
				{MarkX, MarkO, MarkX},
				{MarkX, MarkO, MarkO},
				{MarkO, MarkX, MarkX},
			},
			want: true,
		},
		{
			name: "partial board without winner is incomplete",
			cells: [3][3]Mark{
				{MarkX, MarkO, MarkX},
				{EmptyCell, MarkO, EmptyCell},
				{EmptyCell, MarkX, EmptyCell},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := &TicTacToe{cells: tt.cells}
			if got := game.IsComplete(); got != tt.want {
				t.Errorf("IsComplete() = %v, want %v", got, tt.want)
			}
		})
	}
}
