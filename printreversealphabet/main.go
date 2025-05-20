package main

import "github.com/01-edu/z01"

func main() {
	// loop through the ASCII values of 'a' to 'z'
	for r := 'z'; r-- {
		// print each character using z01.printRune
		z01.printRune(r)
	}
	
	// otionally add a newline after printing all characters
	z01.printRune('\n')
}