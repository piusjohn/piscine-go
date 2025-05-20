package piscine

func BasicAtoi(s string) int {
	result := 0
	for _, char := range s {
		// Check if the character is a digit
		if char < '0' || char > '9' {
			return 0 // Return 0 for invalid input
		}
		// Convert the character to an integer and add it to the result
		result = result*10 + int(char-'0')
	}
	return result
}
