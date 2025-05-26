package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	var currentWord []rune

	for _, char := range s {
		if char == ' ' || char == '\t' || char == '\n' {
			if len(currentWord) > 0 {
				result = append(result, string(currentWord))
				currentWord = []rune{}
			}
		} else {
			currentWord = append(currentWord, char)
		}
	}

	if len(currentWord) > 0 {
		result = append(result, string(currentWord))
	}

	return result
}