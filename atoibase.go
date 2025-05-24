package piscine

func AtoiBase(s string, base string) int {
	if !isvalidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0
	for _, r := range s {
		digit := indexInBase(r, base)
		if digit == -1 {
			return 0
		}
		result = result*baseLen + digit
	}
	return result
}

func isvalidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}

func indexInBase(r rune, base string) int {
	for i, br := range base {
		if r == br {
			return i
		}
	}
	return -1
}
