package piscine

func LoafOfBread(str string) string {
	// If string length is less than 5 characters, return "Invalid Output"
	if len(str) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	for i := 0; i < len(str); i++ {
		// Skip spaces
		if str[i] == ' ' {
			continue
		}

		// Append character to result
		result += string(str[i])
		count++

		// When we have 5 characters, skip the next character and add a newline
		if count == 5 {
			result += "\n"
			count = 0
			i++ // Skip the next character
		}
	}

	return result
}
