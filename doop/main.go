package main

import (
	"fmt"
	"math/big"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		// expecting exactly 3 args: number operator number
		return
	}

	a := new(big.Int)
	b := new(big.Int)

	// Parse inputs
	_, ok1 := a.SetString(os.Args[1], 10)
	_, ok2 := b.SetString(os.Args[3], 10)

	if !ok1 || !ok2 {
		// invalid number input
		return
	}

	op := os.Args[2]

	switch op {
	case "+":
		result := new(big.Int).Add(a, b)
		fmt.Print(result.String()) // print result normally
	case "-":
		result := new(big.Int).Sub(a, b)
		fmt.Print(result.String())
	case "*":
		result := new(big.Int).Mul(a, b)
		fmt.Print(result.String())
	case "/":
		if b.Cmp(big.NewInt(0)) == 0 {
			// division by zero - no output
			return
		}
		result := new(big.Int).Div(a, b)
		fmt.Print(result.String())
	default:
		// unsupported operator - no output
		return
	}
}
