package main

import "fmt"

// Board represents a chessboard for the Eight Queens puzzle
type Board struct {
	positions []int
}

// NewBoard creates a new empty chessboard
func NewBoard() Board {
	return Board{
		positions: make([]int, 8),
	}
}

// Solve starts the solving process
func Solve() {
	board := NewBoard()
	placeQueens(board, 0)
}

// placeQueens tries to place queens on the board starting at the given row
func placeQueens(board Board, row int) {
	// If we've placed all 8 queens, print the solution
	if row == 8 {
		printSolution(board)
		return
	}

	// Try placing a queen in each column of the current row
	for col := 0; col < 8; col++ {
		if canPlaceQueen(board, row, col) {
			// Place the queen and continue to the next row
			newBoard := placeQueen(board, row, col)
			placeQueens(newBoard, row+1)
		}
	}
}

// canPlaceQueen checks if a queen can be placed at the given position
func canPlaceQueen(board Board, row, col int) bool {
	for i := 0; i < row; i++ {
		// Check for same column conflict
		if board.positions[i] == col {
			return false
		}

		// Check for diagonal conflict
		rowDiff := row - i
		colDiff := abs(col - board.positions[i])
		if rowDiff == colDiff {
			return false
		}
	}
	return true
}

// placeQueen places a queen on the board and returns the new board
func placeQueen(board Board, row, col int) Board {
	newBoard := Board{
		positions: make([]int, 8),
	}

	// Copy existing queen positions
	copy(newBoard.positions, board.positions)

	// Place the new queen
	newBoard.positions[row] = col

	return newBoard
}

// printSolution outputs a solution as a single line of digits
// printSolution outputs a solution as a chessboard with black and white squares
func printSolution(board Board) {
	fmt.Println("Solution:")
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			// تحديد لون المربع (تناوب الأبيض والأسود مثل رقعة الشطرنج)
			if (row+col)%2 == 0 {
				if board.positions[row] == col {
					fmt.Print("♛ ") // ملكة على مربع أبيض
				} else {
					fmt.Print("⬜ ") // مربع أبيض
				}
			} else {
				if board.positions[row] == col {
					fmt.Print("♛ ") // ملكة على مربع أسود
				} else {
					fmt.Print("⬛ ") // مربع أسود
				}
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

// abs returns the absolute value of a number
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	Solve()
}
