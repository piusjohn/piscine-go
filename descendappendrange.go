package piscine

func DescendAppendRange(max, min int) []int {
	// If max is less than or equal to min, return an empty slice
	if max <= min {
		return []int{}
	}

	// Initialize an empty slice to store the result
	var result []int

	// Loop from max to min+1 (inclusive max, exclusive min)
	for i := max; i > min; i-- {
		result = append(result, i)
	}

	// Return the slice containing the numbers
	return result
}
