package piscine

func Unmatch(a []int) int {
	counts := make(map[int]int)

	// Count occurrences of each number
	for _, num := range a {
		counts[num]++
	}

	// Find the number that appears an odd number of times
	for num, count := range counts {
		if count%2 != 0 {
			return num
		}
	}

	return -1
}
