package piscine

func LastRune(s string) rune {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0 // or handle as per requirements, though examples suggest non-empty strings
	}
	return runes[len(runes)-1]
}
