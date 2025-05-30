package main

import "fmt"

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

func main() {
	// Initialize a pointer to a point struct
	points := &point{}

	// Set values
	setPoint(points)

	// Print the result
	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
