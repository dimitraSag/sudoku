package main

import (
	"fmt"
	"os"

	"sudoku/functions"
)

func main() {
	args := os.Args[1:]
	safe, sudoku := functions.CheckArgs(args)
	if safe {
		fmt.Println("safe")
		functions.PrintGrid(sudoku)
	} else {
		fmt.Println("not safe")
	}
}
