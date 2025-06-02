package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	counts := make(map[string]int)
	word := ""
	for i := 0; i < len(str); i++ {
		char := str[i]
		if char != ' ' {
			word += string(char)
		} else {
			// We hit a space, record the word even if it's empty
			counts[word]++
			word = ""
		}
	}
	// Add the last word
	counts[word]++
	return counts
}
