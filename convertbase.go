package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	if !isValidBase(baseFrom) || !isValidBase(baseTo) {
		return ""
	}

	// Convert from baseFrom to decimal
	baseFromLen := len(baseFrom)
	nbrValue := 0
	for _, digit := range nbr {
		n := indexInBase(digit, baseFrom)
		nbrValue = nbrValue*baseFromLen + n
	}

	// Convert from decimal to baseTo
	if nbrValue == 0 {
		return string(baseTo[0])
	}

	baseToLen := len(baseTo)
	result := ""
	for nbrValue > 0 {
		remainder := nbrValue % baseToLen
		result = string(baseTo[remainder]) + result
		nbrValue /= baseToLen
	}

	return result
}

func indexInBase(r rune, base string) int {
	for i, char := range base {
		if r == char {
			return i
		}
	}
	return -1 // Should never happen with valid input
}
