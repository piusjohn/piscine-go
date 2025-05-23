// piscine/iterativefactorial.go
package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	result := 1
	for i := 1; i <= nb; i++ {
		prev := result
		result *= i
		// Check for overflow
		if result < 0 || result < prev {
			return 0
		}
	}
	return result
}
