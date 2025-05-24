package piscine

func FirstRune(s string) rune {
	if len(s) == 0 {
		return 0 // or handle as per requirements, though test cases may not cover this
	}
	runes := []rune(s)
	return runes[0]
}
