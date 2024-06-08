package functions

import (
	"github.com/01-edu/z01"
)

func PrintGrid(grid [][]rune) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(grid[i][j])
		}
		z01.PrintRune('\n')
	}
}
