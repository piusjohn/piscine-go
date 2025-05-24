package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	digitFound := false

	for _, r := range s {
		if r == '-' && !digitFound {
			sign = -1
		} else if r == '+' && !digitFound {
			// do nothing, just continue
		} else if r >= '0' && r <= '9' {
			digitFound = true
			result = result*10 + int(r-'0')
		}
	}

	if !digitFound {
		return 0
	}
	return sign * result
}
