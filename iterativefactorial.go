package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0 // factorial not defined for negative numbers
	}

	result := 1
	for i := 1; i <= nb; i++ {
		// Check for overflow: if result * i < result, overflow occurred
		if result > 1<<31-1/i { // Rough overflow check for 32-bit int max
			return 0
		}
		result *= i
	}

	return result
}
