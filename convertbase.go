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

func atoiBase(s, base string) int {
	baseLen := len(base)
	result := 0
	for _, r := range s {
		index := -1
		for i, b := range base {
			if b == r {
				index = i
				break
			}
		}
		if index == -1 {
			return 0 // invalid character found
		}
		result = result*baseLen + index
	}
	return result
}

func printNbrBase(nbr int, base string) string {
	baseLen := len(base)
	if nbr == 0 {
		return string(base[0])
	}

	var res []byte
	for nbr > 0 {
		res = append([]byte{base[nbr%baseLen]}, res...)
		nbr /= baseLen
	}
	return string(res)
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	if !isValidBase(baseFrom) || !isValidBase(baseTo) {
		return ""
	}

	num := atoiBase(nbr, baseFrom)
	return printNbrBase(num, baseTo)
}
