package piscine

func ActiveBits(n int) int {
	count := 0

	// Iterate through bits of n
	for n > 0 {
		// If the least significant bit is 1, increment count
		if n%2 == 1 {
			count++
		}
		// Right shift n by 1 (equivalent to dividing by 2)
		n = n / 2
	}

	return count
}
