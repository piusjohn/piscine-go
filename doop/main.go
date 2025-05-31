package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	// Parse first number
	a, err := strconv.ParseInt(os.Args[1], 10, 64)
	if err != nil {
		return
	}

	// Parse operator
	op := os.Args[2]
	if op != "+" && op != "-" && op != "*" && op != "/" && op != "%" {
		return
	}

	// Parse second number
	b, err := strconv.ParseInt(os.Args[3], 10, 64)
	if err != nil {
		return
	}

	// Perform operation with overflow check
	var result int64
	var overflow bool

	switch op {
	case "+":
		result, overflow = addOverflow(a, b)
	case "-":
		result, overflow = subOverflow(a, b)
	case "*":
		result, overflow = mulOverflow(a, b)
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
	}

	if overflow {
		return
	}

	fmt.Println(result)
}

// Helper functions to check for overflow
func addOverflow(a, b int64) (int64, bool) {
	if b > 0 && a > (1<<63-1)-b {
		return 0, true
	}
	if b < 0 && a < (-1<<63)-b {
		return 0, true
	}
	return a + b, false
}

func subOverflow(a, b int64) (int64, bool) {
	if b < 0 && a > (1<<63-1)+b {
		return 0, true
	}
	if b > 0 && a < (-1<<63)+b {
		return 0, true
	}
	return a - b, false
}

func mulOverflow(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, false
	}
	result := a * b
	if a == result/b {
		return result, false
	}
	return 0, true
}
