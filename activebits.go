package piscine

func ActiveBits(n int) int {
	count := 0
	// Iterate through each bit of the number
	for n > 0 {
		if n & 1 == 1 {
			count++
		}
		n >>= 1 // Right shift the number by 1
	}
	return count
}
