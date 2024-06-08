package main

// solve Sudoku with backtracking algorithm.
func solveSudoku() bool {
	// find the next empty cell to fill using the function findEmptyCell
	row, col := findEmptyCell(board1)
	if row == -1 {
		return true // No empty cells left
	}
	// if we found an empty cell then we check all possible numbers if they can be placed in it with the isSafe function.
	for num := 1; num <= 9; num++ {
		if isSafe(row, col, num, board1) {
			// if its valid to be placed then place it on the board.
			board1[row][col] = num
			// recursive call for the next empty cell
			if solveSudoku() {
				return true
			}
			// Backtrack if not solved
			board1[row][col] = 0
		}
	}
	// sudoku cannot be solved
	return false
}
