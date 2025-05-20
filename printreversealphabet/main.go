package main

import "github.com/01-edu/z01"

func main() {
	for r := 'z'; r >= 'a'; r-- {
         z01.printRune(r)
	}	
	z01.printRune('\n')
}