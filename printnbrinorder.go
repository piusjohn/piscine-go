package piscine

func PrintNbrInOrder(n int) {
	if n == 0 {
		PrintRune('0')
		return
	}

	digitCount := [10]int{}

	for n > 0 {
		digit := n % 10
		digitCount[digit]++
		n /= 10
	}

	for digit := 0; digit <= 9; digit++ {
		for i := 0; i < digitCount[digit]; i++ {
			PrintRune(rune(digit + '0'))
		}
	}
}
