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
			return
		}
		result.Div(a, b)
	default:
		return
	}

	if result.IsInt64() {
		// Write output without fmt, convert string to []byte directly
		os.Stdout.Write([]byte(result.String()))
	}
}
