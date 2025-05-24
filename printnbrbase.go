package piscine

import "github.com/01-edu/z01"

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

	var num uint
	if nbr < 0 {
		z01.PrintRune('-')
		num = uint(-nbr) // careful: still unsafe!
		// Fix for MinInt:
		num = uint(^nbr + 1) // Two's complement
	} else {
		num = uint(nbr)
	}

	printInBase(num, base, baseLen)
}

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

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printInBase(n uint, base string, baseLen int) {
	if n >= uint(baseLen) {
		printInBase(n/uint(baseLen), base, baseLen)
	}
	z01.PrintRune(rune(base[n%uint(baseLen)]))
}
