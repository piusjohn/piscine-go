package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	result := 1
	for i := 1; i <= nb; i++ {
		// Check for overflow - if result gets bigger than max int, return 0
		if result > (1<<31-1)/i { // 1<<31-1 is max int32 for safety
			return 0
		}
		result *= i
	}
	return result
}
