package main

import "testing"

type Board [][]string

type TestCase struct {
	name         string
	board        Board
	hasWinner    bool
	winningPiece string
}

func TestTicTacToeWinner(t *testing.T) {
	testCases := []TestCase{
		{
			name: "testHorizontalWinnerX",
			board: Board{
				{"X", "X", "X"},
				{"", "", ""},
				{"", "", ""},
			},
			hasWinner:    true,
			winningPiece: "X",
		},
		{
			"testHorizontalWinnerO",
			Board{
				{"", "", ""},
				{"O", "O", "O"},
				{"", "", ""},
			},
			true,
			"O",
		},
		{
			"testVerticalWinnerX",
			Board{
				{"X", "", ""},
				{"X", "", ""},
				{"X", "", ""},
			},
			true,
			"X",
		},
		{
			"testVerticalWinnerO",
			Board{
				{"O", "", ""},
				{"X", "", ""},
				{"O", "", ""},
			},
			true,
			"O",
		},
		{
			"testNoWinners",
			Board{
				{"", "", ""},
				{"", "", ""},
				{"", "", ""},
			},
			false,
			"",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			win, piece := hasWinningBoard(testCase.board)

			if win != testCase.hasWinner {
				t.Errorf("Expected %t but got %t", testCase.hasWinner, win)
			}

			if piece != testCase.winningPiece {
				t.Errorf("Expected %s but got %s", testCase.winningPiece, piece)
			}
		})
	}

}

func hasWinningBoard(b Board) (bool, string) {
	for _, row := range b {
		if row[0] != "" && row[0] == row[1] && row[1] == row[2] {
			return true, row[0]
		}
	}

	for c := 0; c < 3; c++ {
		if b[0][c] != "" && b[0][c] == b[1][c] && b[1][c] == b[2][c] {
			return true, b[0][c]
		}
	}

	return false, ""
}

// func TestHorizontalWinX(t *testing.T) {
// 	var board Board

// 	board = Board{
// 		{"X", "X", "X"},
// 		{"", "", ""},
// 		{"", "", ""},
// 	}

// 	win, piece := hasWinningBoard(board)

// 	if !win {
// 		t.Error("Expected winner but there was none.")
// 	}

// 	if piece != "X" {
// 		t.Errorf("Expected winner X but recieved %s", piece)
// 	}
// }

// func TestHorizontalWinO(t *testing.T) {
// 	var board Board

// 	board = Board{
// 		{"", "", ""},
// 		{"O", "O", "O"},
// 		{"", "", ""},
// 	}

// 	win, piece := hasWinningBoard(board)

// 	if !win {
// 		t.Error("Expected winner but there was none.")
// 	}

// 	if piece != "O" {
// 		t.Errorf("Expected winner O but recieved %s", piece)
// 	}
// }

// func TestVerticalWinO(t *testing.T) {
// 	var board Board

// 	board = Board{
// 		{"", "O", ""},
// 		{"", "O", ""},
// 		{"", "O", ""},
// 	}

// 	win, piece := hasWinningBoard(board)

// 	if !win {
// 		t.Error("Expected winner but there was none.")
// 	}

// 	if piece != "O" {
// 		t.Errorf("Expected winner O but recieved %s", piece)
// 	}
// }
