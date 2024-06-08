package functions

func CheckArgs(args []string) (bool, [][]rune) {
	// checking for a total of 9 arguments

	// making a 2 dimensional grid to handle the digits as runes
	grid := make([][]rune, 9)
	for i := range grid {
		grid[i] = make([]rune, 9)
	}

	if len(args) != 9 {
		return false, grid
	}
	// check all the arguments to be 9 digits + numerical or "."
	for i := 0; i < len(args); i++ {
		d := []rune(args[i])
		if len(d) != 9 {
			return false, grid
		}
		for j := 0; j < len(d); j++ {
			if d[j] != '.' && (d[j] <= '0' || d[j] > '9') {
				return false, grid
			}
			grid[i][j] = d[j]
		}

	}
	return true, grid
}
