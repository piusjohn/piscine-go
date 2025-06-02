package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	for i := 0; i < 4; i++ {
		fmt.Printf("Player %d: ", i+1)
		for j := 0; j < 3; j++ {
			fmt.Print(deck[i*3+j])
			if j < 2 {
				fmt.Print(", ")
			}
		}
		fmt.Println()
	}
}
