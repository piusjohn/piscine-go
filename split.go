package piscine

func Split(s, sep string) []string {
	if sep == "" {
		// If separator is empty, return slice with entire string
		return []string{s}
	}

	var result []string
	start := 0
	sepLen := len(sep)
	sLen := len(s)

	for i := 0; i <= sLen-sepLen; i++ {
		// Check if substring starting at i matches sep
		match := true
		for j := 0; j < sepLen; j++ {
			if s[i+j] != sep[j] {
				match = false
				break
			}
		}
		if match {
			// Add substring before separator to result
			result = append(result, s[start:i])
			start = i + sepLen
			i = start - 1 // adjust i because of outer loop increment
		}
	}
	// Add last part after final separator (or entire string if none found)
	if start <= sLen {
		result = append(result, s[start:sLen])
	}

	return result
}
