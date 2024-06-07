package main

import (
	"fmt"
	"os"

	"sudoku/functions"
)

func main() {
	args := os.Args[1:]
	fmt.Println(functions.CheckArgs(args))
}
