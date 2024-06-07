package functions

func CheckArgs(args []string) bool {
	// checking for a total of 9 arguments
	if len(args) != 9 {
		return false
	}
	// check all the arguments to be 9 digits + numerical or "."
	for i := 0; i < len(args); i++ {
		d := []rune(args[i])
		if len(d) != 9 {
			return false
		}
		for j := 0; j < len(d); j++ {
			if d[j] != '.' && (d[j] < '0' || d[j] > '9') {
				return false
			}
		}
	}
	return true
}
