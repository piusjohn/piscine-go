package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Convert nbr in baseFrom to int
	baseFromLen := len(baseFrom)
	baseToLen := len(baseTo)

	// Map each rune in baseFrom to its value
	baseFromMap := make(map[rune]int)
	for i, r := range baseFrom {
		baseFromMap[r] = i
	}

	// Convert nbr to integer
	num := 0
	for _, r := range nbr {
		num = num*baseFromLen + baseFromMap[r]
	}

	// Special case: if num is 0, return first digit of baseTo
	if num == 0 {
		return string(baseTo[0])
	}

	// Convert integer num to baseTo string
	var result []rune
	for num > 0 {
		rem := num % baseToLen
		result = append(result, rune(baseTo[rem]))
		num /= baseToLen
	}

	// Reverse result slice
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}
