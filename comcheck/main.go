package main

import (
	"fmt"
	"os"
)

func main() {
	// Target strings to match
	targets := []string{"01", "galaxy", "galaxy 01"}

	// Loop through the command line arguments
	for _, arg := range os.Args[1:] {
		// Check if the current argument matches any target
		for _, target := range targets {
			if arg == target {
				fmt.Println("Alert!!!")
				return
			}
		}
	}
}
