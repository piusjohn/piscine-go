package piscine

// ShoppingListSort sorts the slice of strings by their length in ascending order without using the sort package
func ShoppingListSort(slice []string) []string {
	// Implement Bubble Sort based on the length of strings
	for i := 0; i < len(slice)-1; i++ {
		for j := 0; j < len(slice)-i-1; j++ {
			if len(slice[j]) > len(slice[j+1]) {
				// Swap the strings
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
	return slice
}
