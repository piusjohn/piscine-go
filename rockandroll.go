package piscine

func RockAndRoll(n int) string {
	// Handle negative numbers
	if n < 0 {
		return "error: number is negative\n"
	}

	// Check divisibility by 2 and 3
	if n%2 == 0 && n%3 == 0 {
		return "rock and roll\n"
	} else if n%2 == 0 {
		return "rock\n"
	} else if n%3 == 0 {
		return "roll\n"
	}

	// If not divisible by 2 or 3, return error
	return "error: non divisible\n"
}
