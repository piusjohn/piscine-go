package piscine

import (
	"unicode"
)

func BasicAtoi2(s string) int {
	result := 0
	for i := 0; i < len(s); i++ {
		// Check if the character is a digit
		if !unicode.IsDigit(rune(s[i])) {
			return 0
		}
		// Convert the digit to integer and accumulate it
		result = result*10 + int(s[i]-'0')
	}
	return result
}