package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	counts := make(map[string]int)
	word := ""
	for i := 0; i < len(str); i++ {
		char := str[i]
		if char != ' ' {
			word += string(char)
		} else {
			if word != "" {
				counts[word]++
				word = ""
			}
		}
	}
	// add the last word (if not empty)
	if word != "" {
		counts[word]++
	}
	return counts
}
