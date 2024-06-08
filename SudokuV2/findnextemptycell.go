package main

// findEmptyCell: Find the next empty cell (returns -1, -1 if none found)
func findEmptyCell(board [9][9]int) (int, int) {
	// check the board from the start to find the next 0 (empty cell)
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			// we found the empty cell in i,j position
			if board[i][j] == 0 {
				return i, j
			}
		}
	}
	// if we never find an empty cell return -1 -1
	return -1, -1
}
