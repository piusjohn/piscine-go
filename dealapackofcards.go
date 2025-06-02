package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	i := 0
	for i < 4 {
		// Print "Player X: "
		z01.PrintRune('P')
		z01.PrintRune('l')
		z01.PrintRune('a')
		z01.PrintRune('y')
		z01.PrintRune('e')
		z01.PrintRune('r')
		z01.PrintRune(' ')
		if i == 0 {
			z01.PrintRune('1')
		}
		if i == 1 {
			z01.PrintRune('2')
		}
		if i == 2 {
			z01.PrintRune('3')
		}
		if i == 3 {
			z01.PrintRune('4')
		}
		z01.PrintRune(':')
		z01.PrintRune(' ')

		j := 0
		for j < 3 {
			card := deck[i*3+j]
			if card >= 10 {
				z01.PrintRune('1')
				if card == 10 {
					z01.PrintRune('0')
				}
				if card == 11 {
					z01.PrintRune('1')
				}
				if card == 12 {
					z01.PrintRune('2')
				}
			} else {
				if card == 1 {
					z01.PrintRune('1')
				}
				if card == 2 {
					z01.PrintRune('2')
				}
				if card == 3 {
					z01.PrintRune('3')
				}
				if card == 4 {
					z01.PrintRune('4')
				}
				if card == 5 {
					z01.PrintRune('5')
				}
				if card == 6 {
					z01.PrintRune('6')
				}
				if card == 7 {
					z01.PrintRune('7')
				}
				if card == 8 {
					z01.PrintRune('8')
				}
				if card == 9 {
					z01.PrintRune('9')
				}
			}

			if j < 2 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			j++
		}
		z01.PrintRune('\n')
		i++
	}
}
