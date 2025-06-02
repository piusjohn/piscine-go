package piscine

import "fmt"

func DescendComb() {
	for i := 99; i >= 0; i-- {
		for j := i - 1; j >= 0; j-- {
			fmt.Printf("%02d %02d", i, j)
			if i != 1 || j != 0 {
				fmt.Print(", ")
			}
		}
	}
}
