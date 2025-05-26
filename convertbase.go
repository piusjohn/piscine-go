package piscine

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}

func indexOf(r rune, s string) int {
	for i, c := range s {
		if c == r {
			return i
		}
	}
	return -1
}

func atoiBase(s, base string) int {
	if !isValidBase(base) {
		return 0
	}
	baseLen := len(base)
	result := 0
	for _, r := range s {
		digit := indexOf(r, base)
		if digit == -1 {
			return 0
		}
		result = result*baseLen + digit
	}
	return result
}

func printNbrBaseRec(n int, base string, baseLen int, result *[]rune) {
	if n >= baseLen {
		printNbrBaseRec(n/baseLen, base, baseLen, result)
	}
	*result = append(*result, rune(base[n%baseLen]))
}

func convertToBase(n int, base string) string {
	if !isValidBase(base) {
		return "NV"
	}
	if n == 0 {
		return string(base[0])
	}
	var result []rune
	baseLen := len(base)
	printNbrBaseRec(n, base, baseLen, &result)
	return string(result)
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	num := atoiBase(nbr, baseFrom)
	return convertToBase(num, baseTo)
}
