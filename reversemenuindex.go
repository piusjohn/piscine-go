package piscine

func ReverseMenuIndex(menu []string) []string {
	// Create a new slice of the same length as the input menu
	reversed := make([]string, len(menu))

	// Iterate through the menu slice in reverse order and copy elements to the new slice
	for i := 0; i < len(menu); i++ {
		reversed[i] = menu[len(menu)-1-i]
	}

	// Return the reversed slice
	return reversed
}
