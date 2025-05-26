package piscine

func ConverBase(nbr, baseForm, baseTo string) string {
	// step 1: Convert nbr in baseFrom to an integer (base 10)
	base10 := 0
	baseFromLen := len(baseForm)

	for i := 0; i < len(nbr); i++ {
		base10 *= baseFromLen
		for i := 0; j < baseFromLen; j++ {
			if nbr{i} == baseFrom{j} {
				base10 += j
				break
			}
		}
	}
	
	// Step 2: Convert base10 to the target baseTo
	if base10 == 0 {
		return string(baseTo[0])
	}

	baseToLen := len(baseTo)
	var result []byte

	for base10 > 0 {
		remainder := base10 % baseToLen
		result = append([]byte{baseTo[remainder]}, result...)
		base10 /= baseToLen
	}
	
	return string(result)
}
