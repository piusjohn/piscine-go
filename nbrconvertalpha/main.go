package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	isUpper := false
	if args[0] == "--upper" {
		isUpper = true
		args = args[1:]
	}

	printed := false

	for _, arg := range args {
		num := 0
		valid := true

		for _, r := range arg {
			if r < '0' || r > '9' {
				valid = false
				break
			}
			num = num*10 + int(r-'0')
		}

		if !valid || num < 1 || num > 26 {
			z01.PrintRune(' ')
			printed = true
		} else {
			var letter rune
			if isUpper {
				letter = rune('A' + num - 1)
			} else {
				letter = rune('a' + num - 1)
			}
			z01.PrintRune(letter)
			printed = true
		}
	}

	if printed {
		z01.PrintRune('\n')
	}
}
