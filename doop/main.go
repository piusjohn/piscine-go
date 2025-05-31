package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// Validate arguments count
	if len(os.Args) != 4 {
		return
	}

	// Convert first value
	a, err1 := strconv.ParseInt(os.Args[1], 10, 64)
	if err1 != nil {
		return
	}

	// Convert second value
	b, err2 := strconv.ParseInt(os.Args[3], 10, 64)
	if err2 != nil {
		return
	}

	// Get operator
	op := os.Args[2]

	// Perform calculations
	var result int64
	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		result = a % b
	default:
		return
	}

	// Check for overflow
	if result > 9223372036854775807 || result < -9223372036854775808 {
		return
	}

	// Print result
	fmt.Println(result)
}
