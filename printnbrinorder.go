package piscine

import "fmt"

func PrintNbrInOrder(n int) {
	if n == 0 {
		fmt.Print("0")
		return
	}

	// Count digits occurrences (0 to 9)
	digitCount := [10]int{}

	for n > 0 {
		digit := n % 10
		digitCount[digit]++
		n /= 10
	}

	// Print digits in ascending order
	for digit := 0; digit <= 9; digit++ {
		for i := 0; i < digitCount[digit]; i++ {
			fmt.Print(digit)
		}
	}
}
