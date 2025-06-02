package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	for i := 0; i < 4; i++ {
		// Print "Player "
		z01.PrintRune('P')
		z01.PrintRune('l')
		z01.PrintRune('a')
		z01.PrintRune('y')
		z01.PrintRune('e')
		z01.PrintRune('r')
		z01.PrintRune(' ')
		// Print player number (i + 1)
		printDigit(i + 1)
		z01.PrintRune(':')
		z01.PrintRune(' ')
		// Print 3 cards
		for j := 0; j < 3; j++ {
			card := deck[i*3+j]
			printDigit(card)
			if j < 2 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}

func printDigit(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n >= 10 {
		z01.PrintRune('0' + rune(n/10))
	}
	z01.PrintRune('0' + rune(n%10))
}
