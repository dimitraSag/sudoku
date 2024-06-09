package main

import (
	"fmt"
	"os"
)

// Sudoku board representation with 2D integer slice
var (
	board1 [9][9]int
	board2 [9][9]int
)

// Version 2
// in this version we solve the sudoku and then we solve it in reverse.
// If the two solutions are the same then we had a valid sudoku
//
//	else we print the error message
func main() {
	// Read and validate input
	if len(os.Args[1:]) != 9 { // if total number of arguments provided is not 9
		fmt.Println("Error") // 	Incorrect number of rows
		return
	}

	// Checks each argument for length==9 and if valid it adds it to the board 2D slice
	for i, rowStr := range os.Args[1:] {
		if len(rowStr) != 9 {
			fmt.Println("Error")
			return
		}
		// Checks every digit of the i argument
		for j, char := range rowStr {
			// if the character is . then replace it with 0, which represents the empty cell from now on
			if char == '.' {
				board1[i][j] = 0 // Empty cell
				board2[i][j] = 0 // Empty cell

				// if the character is a valid number between 1 and 9
			} else if char >= '1' && char <= '9' {
				// add it to the board by converting it to int
				board1[i][j] = int(char - '0') // Convert rune to int
				board2[i][j] = int(char - '0') // Convert rune to int

				// if the character is neither "." nor "0-9"
			} else {
				fmt.Println("Error") // Invalid character
				return
			}
		}
	}

	// Proceed to solve the sudoku board with functions from sudokufunctions.go

	// if the sudoku is solvable then compare it with the solution
	// from the reversed perspective
	if solveSudoku() {
		// solve it in reverse.
		solveSudokuRev()
		// if both solutions are the same
		if board1 == board2 {
			printBoard(board1)
			// No single solution exists or not solvable
		} else {
			fmt.Println("Error")
		}
	} else {
		fmt.Println("Error") // No solution exists
	}
}
