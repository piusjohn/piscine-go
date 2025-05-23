package piscine

func EightQueens() {
	// Initialize an array to store queen positions (index represents column, value represents row)
	var queens [8]int
	solve(queens[:], 0)
}

func solve(queens []int, col int) {
	// Base case: if we've placed queens in all columns, print the solution
	if col == 8 {
		for i := 0; i < 8; i++ {
			print(queens[i] + 1) // Convert from 0-based to 1-based index
		}
		println()
		return
	}

	// Try placing queen in each row of the current column
	for row := 0; row < 8; row++ {
		if isSafe(queens, col, row) {
			queens[col] = row    // Place the queen
			solve(queens, col+1) // Recurse to next column
		}
	}
}

func isSafe(queens []int, col, row int) bool {
	// Check if placing a queen at (col, row) is safe
	for c := 0; c < col; c++ {
		// Check if queens are in the same row or on the same diagonal
		if queens[c] == row ||
			queens[c]-row == c-col ||
			queens[c]-row == col-c {
			return false
		}
	}
	return true
}
