package piscine

import "os"

func PrintRune(r rune) {
	os.Stdout.Write([]byte(string(r)))
}

func PrintTwoDigit(n int) {
	PrintRune(rune(n/10 + '0'))
	PrintRune(rune(n%10 + '0'))
}

func DescendComb() {
	first := true
	for i := 99; i >= 0; i-- {
		for j := i - 1; j >= 0; j-- {
			if !first {
				PrintRune(',')
				PrintRune(' ')
			}
			PrintTwoDigit(i)
			PrintRune(' ')
			PrintTwoDigit(j)
			first = false
		}
	}
}
