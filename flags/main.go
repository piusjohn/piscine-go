package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printHelp() {
	helpLines := []string{
		"--insert",
		"  -i",
		"\t This flag inserts the string into the string passed as argument.",
		"--order",
		"  -o",
		"\t This flag will behave like a boolean, if it is called it will order the argument.",
	}

	for _, line := range helpLines {
		printString(line)
		z01.PrintRune('\n')
	}
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func sortString(s string) string {
	runes := []rune(s)
	n := len(runes)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			if runes[j] < runes[i] {
				runes[i], runes[j] = runes[j], runes[i]
			}
		}
	}
	return string(runes)
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	var insertValue string
	var orderFlag bool
	var stringsToProcess []string

	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			printHelp()
			return
		} else if len(arg) > 9 && arg[:9] == "--insert=" {
			insertValue = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertValue = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			orderFlag = true
		} else {
			// Treat as a string argument to process
			stringsToProcess = append(stringsToProcess, arg)
		}
	}

	// If no string arguments given, print help and exit
	if len(stringsToProcess) == 0 {
		printHelp()
		return
	}

	// Join all string arguments
	result := ""
	for _, s := range stringsToProcess {
		result += s
	}

	// Append inserted value if any
	if insertValue != "" {
		result += insertValue
	}

	// Sort if order flag set
	if orderFlag {
		result = sortString(result)
	}

	// Print final result
	printString(result)
	z01.PrintRune('\n')
}
