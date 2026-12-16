package tictactoe

import "testing"

func TestIsComplete(t *testing.T) {
	tests := []struct {
		name  string
		cells [3][3]string
		want  bool
	}{
		{
			name: "empty board is incomplete",
			want: false,
		},
		{
			name: "winning row is complete",
			cells: [3][3]string{
				{"X", "X", "X"},
				{"O", "O", ""},
				{"", "", ""},
			},
			want: true,
		},
		{
			name: "winning column is complete",
			cells: [3][3]string{
				{"O", "X", ""},
				{"O", "X", ""},
				{"", "X", "O"},
			},
			want: true,
		},
		{
			name: "winning diagonal is complete",
			cells: [3][3]string{
				{"X", "O", ""},
				{"O", "X", ""},
				{"", "", "X"},
			},
			want: true,
		},
		{
			name: "full board without winner is complete",
			cells: [3][3]string{
				{"X", "O", "X"},
				{"X", "O", "O"},
				{"O", "X", "X"},
			},
			want: true,
		},
		{
			name: "partial board without winner is incomplete",
			cells: [3][3]string{
				{"X", "O", "X"},
				{"", "O", ""},
				{"", "X", ""},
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
