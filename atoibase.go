func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	// Build a map for fast lookup
	charToDigit := make(map[rune]int)
	for i, b := range base {
		charToDigit[b] = i
	}

	for _, char := range s {
		digit, ok := charToDigit[char]
		if !ok {
			// invalid character in input
			return 0
		}
		result = result*baseLen + digit
	}

	return result
}
