package main

import (
	"fmt"
	"os"
)

// Sudoku board representation (shared with sudoku_utils.go)
var board [9][9]int

func main() {
	// Read and validate input
	if len(os.Args) != 10 {
		fmt.Println("Error") // Incorrect number of rows
		return
	}

	for i, rowStr := range os.Args[1:] {
		if len(rowStr) != 9 {
			fmt.Println("Error") // Invalid row length
			return
		}
		for j, char := range rowStr {
			if char == '.' {
				board[i][j] = 0 // Empty cell
			} else if char >= '1' && char <= '9' {
				board[i][j] = int(char - '0')
			} else {
				fmt.Println("Error") // Invalid character
				return
			}
		}
	}

	// Solve the Sudoku (using functions from sudoku_utils.go)
	if solveSudoku() {
		printBoard()
	} else {
		fmt.Println("Error") // No solution exists
	}
}
