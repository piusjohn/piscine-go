package piscine

import "github.com/01-edu/z01"

func LoafOfBread(str string) string {
	// If the string is less than 5 characters, return an error message
	if len(str) < 5 {
		return "Invalid Output\n"
	}

	var result string
	count := 0

	// Iterate through the string
	for _, r := range str {
		// Ignore spaces
		if r == ' ' {
			continue
		}

		// Append characters to result until reaching 5 characters
		if count < 5 {
			result += string(r)
			count++
		} else {
			// Reset count to skip the next character
			count = 0
		}
	}

	// Print the result using PrintRune
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')

	return ""
}
