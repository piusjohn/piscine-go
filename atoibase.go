package piscine

func AtoiBase(s string, base string) int {
	// Check if the base is valid
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	for _, char := range s {
		digit := 0
		// Find the index of the character in the base
		for i, b := range base {
			if b == char {
				digit = i
				break
			}
		}
		result = result*baseLen + digit
	}

	return result
}

func isValidBase(base string) bool {
	// Check base length is at least 2
	if len(base) < 2 {
		return false
	}

	// Check for '+' or '-' in base
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
	}

	// Check all characters are unique
	seen := make(map[rune]bool)
	for _, char := range base {
		if seen[char] {
			return false
		}
		seen[char] = true
	}

	return true
}
