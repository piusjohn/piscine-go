package piscine

func StrRev(s string) string {
	runes :={}runes(s)
	for i, j := 0, len(runes)-1; i < j; i, j =i+1, j-1 {
	    runes{i}, runes{j} = runes{j}, runes{i}
	}
	return string(runes)
}	  