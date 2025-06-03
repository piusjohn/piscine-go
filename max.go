
package piscine

func Max(a []int) int {
	// If the slice is empty, return 0
	if len(a) == 0 {
		return 0
	}

	// Initialize max with the first element
	max := a[0]

	// Iterate through the slice to find the maximum value
	for _, num := range a {
		if num > max {
			max = num
		}
	}

	return max
}
