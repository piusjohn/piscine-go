package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func tail(filename string, numChars int) error {
	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer file.Close()

	// Get file size
	info, err := file.Stat()
	if err != nil {
		fmt.Println(err)
		return err
	}

	size := int(info.Size())
	start := size - numChars
	if start < 0 {
		start = 0
	}

	// Move to the correct position in the file
	_, err = file.Seek(int64(start), io.SeekStart)
	if err != nil {
		fmt.Println(err)
		return err
	}

	// Read the last `numChars` bytes
	buffer := make([]byte, numChars)
	_, err = file.Read(buffer)
	if err != nil && err != io.EOF {
		fmt.Println(err)
		return err
	}

	// Print the extracted portion
	fmt.Println(string(buffer))
	return nil
}

func main() {
	// Validate arguments
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run . -c <number> <file1> [file2...]")
		os.Exit(1)
	}

	// Ensure `-c` option is correctly used
	if os.Args[1] != "-c" {
		fmt.Println("Error: Only '-c' option is supported")
		os.Exit(1)
	}

	// Convert character limit argument to integer
	numChars, err := strconv.Atoi(os.Args[2])
	if err != nil || numChars <= 0 {
		fmt.Println("Error: -c requires a positive integer")
		os.Exit(1)
	}

	exitStatus := 0

	// Process all file arguments
	for _, filename := range os.Args[3:] {
		// Print filename header if multiple files are given
		if len(os.Args) > 4 {
			fmt.Printf("\n==> %s <==\n", filename)
		}

		// Process file
		if err := tail(filename, numChars); err != nil {
			exitStatus = 1
		}
	}

	os.Exit(exitStatus)
}
