package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}

	// Special case for 0
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Count digits occurrences (0 to 9)
	counts := [10]int{}

	// Extract digits
	for n > 0 {
		digit := n % 10
		counts[digit]++
		n /= 10
	}

	// Print digits in ascending order
	for digit := 0; digit <= 9; digit++ {
		for i := 0; i < counts[digit]; i++ {
			z01.PrintRune(rune('0' + digit))
		}
	}
}
