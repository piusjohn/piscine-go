package main

import "os"

// Custom function to convert string to integer (replaces strconv.Atoi)
func atoi(s string) (int64, bool) {
	var num int64
	sign := int64(1)

	if s == "" {
		return 0, false
	}

	// Handle negative numbers
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	}

	// Convert characters to numbers
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		num = num*10 + int64(r-'0')
	}

	return num * sign, true
}

// Function to print numbers without fmt
func printInt(n int64) {
	if n == 0 {
		os.Stdout.Write([]byte("0\n"))
		return
	}

	var digits []byte
	if n < 0 {
		os.Stdout.Write([]byte("-"))
		n = -n
	}

	for n > 0 {
		digits = append([]byte{byte(n%10 + '0')}, digits...)
		n /= 10
	}

	digits = append(digits, '\n')
	os.Stdout.Write(digits)
}

func main() {
	// Validate argument count
	if len(os.Args) != 4 {
		return
	}

	// Convert values
	a, validA := atoi(os.Args[1])
	b, validB := atoi(os.Args[3])
	if !validA || !validB {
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
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		result = a % b
	default:
		return
	}

	// Print result
	printInt(result)
}
