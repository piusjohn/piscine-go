package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for first := 99; first >= 0; first-- {
		for second := first - 1; second >= 0; second-- {
			// Print first number
			z01.PrintRune(rune(first/10 + '0'))
			z01.PrintRune(rune(first%10 + '0'))
			z01.PrintRune(' ')
			// Print second number
			z01.PrintRune(rune(second/10 + '0'))
			z01.PrintRune(rune(second%10 + '0'))

			// Print comma and space unless it's the last pair (01 00)
			if first != 1 || second != 0 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
