package piscine

func AtoiBase(s string, base string) int {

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
			return 0
		}
		result = result*baseLen + digit
	}

	return result
}

	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
	}
	seen := make(map[rune]bool)
	for _, char := range base {
		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}
