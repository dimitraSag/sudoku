package main

import "fmt"

// printBoard: Print the solved Sudoku board
func printBoard() {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Printf("%d", board[i][j])
			if j != 8 {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}
}
