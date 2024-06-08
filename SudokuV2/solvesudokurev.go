package main

// solveSudoku with backtracking algorithm.
func solveSudokuRev() bool {
	// find the next empty cell to fill using the function findEmptyCell
	row, col := findEmptyCell(board2)
	if row == -1 {
		return true // No empty cells left
	}
	// if we found an empty cell then we check all possible numbers if they can be placed in it with the isSafe function.
	for num := 9; num >= 1; num-- {
		if isSafe(row, col, num, board2) {
			// if its valid to be placed then place it on the board.
			board2[row][col] = num
			// recursive call for the next empty cell
			if solveSudokuRev() {
				return true
			}
			// Backtrack if not solved
			board2[row][col] = 0
		}
	}
	// sudoku cannot be solved
	return false
}
