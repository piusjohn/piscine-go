package piscine

func IsPrintable(s string) bool {
	for _, ch := range s {
		// Printable characters in Go are those between 32 (space) and 126 (~) inclusive
		if ch < 32 || ch > 126 {
			return false
		}
	}
	return true
}
