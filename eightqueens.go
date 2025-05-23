package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var positions [8]int
	solve(0, &positions)
}

// solve tries to place a queen in the given column recursively
func solve(col int, positions *[8]int) {
	if col == 8 {
		printSolution(positions)
		return
	}
	tryRow(1, col, positions)
}

// tryRow tries each row (from current row to 8) for the current column recursively
func tryRow(row, col int, positions *[8]int) {
	if row > 8 {
		return
	}
	if isValid(row, col, positions) {
		positions[col] = row
		solve(col+1, positions)
	}
	tryRow(row+1, col, positions)
}

// isValid checks if placing a queen at (row, col) conflicts with any previously placed queens
func isValid(row, col int, positions *[8]int) bool {
	for c := 0; c < col; c++ {
		r := positions[c]
		// Same row or same diagonal check
		if r == row || r-c == row-col || r+c == row+col {
			return false
		}
	}
	return true
}

// printSolution prints one valid solution line using z01.PrintRune
func printSolution(positions *[8]int) {
	for i := 0; i < 8; i++ {
		z01.PrintRune(rune(positions[i] + '0'))
	}
	z01.PrintRune('\n')
}
