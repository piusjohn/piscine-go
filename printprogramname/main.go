package main

import (
	"fmt"
	"os"
	"path"
)

func main() {
	// Get the program name from os.Args[0]
	programPath := os.Args[0]
	programName := path.Base(programPath)
	fmt.Println(programName)
}