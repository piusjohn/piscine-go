package piscine

func Compact(ptr *[]string) int {
	original := *ptr
	compacted := []string{}

	for _, val := range original {
		if val != "" {
			compacted = append(compacted, val)
		}
	}

	*ptr = compacted
	return len(compacted)
}
