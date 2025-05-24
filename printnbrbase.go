package piscine

import "github.com/01-edu/z01"

// PrintNbrBase prints an integer using the given base string.
func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		printStr("NV")
		return
	}

	baseLen := len(base)
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}

	printInBase(nbr, base, baseLen)
}

// isValidBase checks if a base is valid: at least 2 unique characters, no '+' or '-'.
func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}

// printStr prints a string using z01.PrintRune
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

// printInBase prints a number in a given base using recursion
func printInBase(n int, base string, baseLen int) {
	if n >= baseLen {
		printInBase(n/baseLen, base, baseLen)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}
