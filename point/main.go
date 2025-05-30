package main

import "github.com/01-edu/z01"

// Define struct for Point
type point struct {
	x int
	y int
}

// Function to set values for the point
func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

// Function to print numbers without using fmt
func printInt(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	var digits []rune
	for n > 0 {
		digits = append([]rune{rune(n%10 + '0')}, digits...)
		n /= 10
	}

	for _, d := range digits {
		z01.PrintRune(d)
	}
}

// Function to print the result
func printPoint(p point) {
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printInt(p.x)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printInt(p.y)
	z01.PrintRune('\n')
}

func main() {
	// Initialize a pointer to a point struct
	points := &point{}

	// Set values
	setPoint(points)

	// Print the result
	printPoint(*points)
}
