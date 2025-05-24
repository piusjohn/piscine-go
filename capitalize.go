package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	inWord := false // track if we are inside a word

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if isAlphaNum(r) {
			if !inWord {
				// Beginning of a new word: uppercase this rune
				runes[i] = toUpper(r)
				inWord = true
			} else {
				// Inside a word: lowercase this rune
				runes[i] = toLower(r)
			}
		} else {
			// Not alphanumeric: word ended or not started
			inWord = false
		}
	}

	return string(runes)
}

// Helper function to check if rune is alphanumeric (letter or digit)
func isAlphaNum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

// Helper to convert rune to uppercase (only letters)
func toUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - ('a' - 'A')
	}
	return r
}

// Helper to convert rune to lowercase (only letters)
func toLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}
