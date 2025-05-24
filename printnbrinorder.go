package piscine

import "fmt"

func PrintNbrInOrder(n int) {
	if n == 0 {
		fmt.Print("0")
		return
	}

	// Initialize a slice to count each digit (0-9)
	count := make([]int, 10)

	// Handle the case where n is positive
	num := n
	for num > 0 {
		digit := num % 10
		count[digit]++
		num /= 10
	}

	// Print the digits in ascending order
	for digit := 0; digit < 10; digit++ {
		for i := 0; i < count[digit]; i++ {
			fmt.Print(digit)
		}
	}
}
