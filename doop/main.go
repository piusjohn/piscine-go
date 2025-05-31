package main

import (
	"math/big"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	a := new(big.Int)
	b := new(big.Int)

	if _, ok := a.SetString(os.Args[1], 10); !ok {
		return
	}
	if _, ok := b.SetString(os.Args[3], 10); !ok {
		return
	}

	op := os.Args[2]

	result := new(big.Int)

	switch op {
	case "+":
		result.Add(a, b)
	case "-":
		result.Sub(a, b)
	case "*":
		result.Mul(a, b)
	case "/":
		if b.Sign() == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		result.Div(a, b)
	case "%":
		if b.Sign() == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		result.Mod(a, b)
	default:
		// invalid operator
		return
	}

	// Check overflow - print nothing if result can't fit into int64
	if !result.IsInt64() {
		return
	}

	// print the result and a newline
	os.Stdout.Write([]byte(result.String() + "\n"))
}
