package main

// isSafe: Check if placing a number is valid
func isSafe(row, col, num int, board [9][9]int) bool {
	// Check row and column
	for x := 0; x < 9; x++ {
		// if the num we placed exists in the same row or colunm
		if board[row][x] == num || board[x][col] == num {
			return false
		}
	}

	// Check 3x3 subgrid
	startRow, startCol := 3*(row/3), 3*(col/3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			// if the num we placed exists in the same subgrid
			if board[startRow+i][startCol+j] == num {
				return false
			}
		}
	}
	// the num we tried is valid
	return true
}
