package piscine

import "fmt"

func PodiumPosition(podium [][]string) [][]string {
	// Check if the input slice has exactly 4 elements
	if len(podium) != 4 {
		// If there are not exactly 4 elements, return an empty slice or handle the error as needed.
		return [][]string{}
	}

	// Reorder the positions manually based on the fixed order
	return [][]string{
		podium[3], // 1st place goes to the original "4th Place"
		podium[2], // 2nd place goes to the original "3rd Place"
		podium[1], // 3rd place goes to the original "2nd Place"
		podium[0], // 4th place goes to the original "1st Place"
	}
}
