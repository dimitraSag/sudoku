package main

import "fmt"

// printBoard: Print the solved Sudoku board
func printBoard(board [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Print(board[i][j])
			if j != 8 {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}
}
