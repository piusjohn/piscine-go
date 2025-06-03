package piscine

import "sort"

// ShoppingListSort sorts the slice of strings by their length in ascending order
func ShoppingListSort(slice []string) []string {
	// Sort the slice using a custom comparator that compares the lengths of strings
	sort.Slice(slice, func(i, j int) bool {
		return len(slice[i]) < len(slice[j])
	})
	
	return slice
}
