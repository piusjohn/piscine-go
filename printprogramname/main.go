package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	progPath := os.Args[0]

	lastSlashIndex := 0
	for i, ch := range progPath {
		if ch == '/' {
			lastSlashIndex = i + 1
		}
	}

	for _, ch := range progPath[lastSlashIndex:] {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}
