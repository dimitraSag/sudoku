package main

import "fmt"

// solveSudoku: Recursive backtracking Sudoku solver
func solveSudoku() bool {
	row, col := findEmptyCell()
	if row == -1 {
		return true // No empty cells left
	}

	for num := 1; num <= 9; num++ {
		if isSafe(row, col, num) {
			board[row][col] = num
			if solveSudoku() {
				return true
			}
			board[row][col] = 0 // Backtrack if not solved
		}
	}
	return false
}

// isSafe: Check if placing a number is valid
func isSafe(row, col, num int) bool {
	// Check row and column
	for x := 0; x < 9; x++ {
		if board[row][x] == num || board[x][col] == num {
			return false
		}
	}

	// Check 3x3 subgrid
	startRow, startCol := 3*(row/3), 3*(col/3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == num {
				return false
			}
		}
	}

	return true
}

// findEmptyCell: Find the next empty cell (returns -1, -1 if none found)
func findEmptyCell() (int, int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] == 0 {
				return i, j
			}
		}
	}
	return -1, -1
}

// printBoard: Print the solved Sudoku board
func printBoard() {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Printf("%d ", board[i][j])
		}
		fmt.Println()
	}
}
