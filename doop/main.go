package main

import (
	"os"
)

func parseInt64(s string) (int64, bool) {
	neg := false
	i := 0
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == '-' {
		neg = true
		i = 1
		if len(s) == 1 {
			return 0, false
		}
	}
	var n uint64 = 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		digit := uint64(c - '0')
		if n > (1<<63-1)/10 || (n == (1<<63-1)/10 && digit > 7) {
			return 0, false
		}
		n = n*10 + digit
	}
	if neg {
		if n > 1<<63 {
			return 0, false
		}
		if n == 1<<63 {
			return -(1 << 63), true
		}
		return -int64(n), true
	}
	return int64(n), true
}

func addOverflow(a, b int64) (int64, bool) {
	res := a + b
	if (b > 0 && res < a) || (b < 0 && res > a) {
		return 0, true
	}
	return res, false
}

func subOverflow(a, b int64) (int64, bool) {
	res := a - b
	if (b < 0 && res < a) || (b > 0 && res > a) {
		return 0, true
	}
	return res, false
}

func mulOverflow(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, false
	}
	res := a * b
	if res/b != a {
		return 0, true
	}
	return res, false
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, okA := parseInt64(os.Args[1])
	b, okB := parseInt64(os.Args[3])

	if !okA || !okB {
		return
	}

	op := os.Args[2]
	var res int64
	var overflow bool

	switch op {
	case "+":
		res, overflow = addOverflow(a, b)
	case "-":
		res, overflow = subOverflow(a, b)
	case "*":
		res, overflow = mulOverflow(a, b)
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		res = a / b
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		res = a % b
	default:
		return
	}

	if overflow {
		return
	}

	// print result with no fmt
	s := int64ToString(res)
	os.Stdout.Write([]byte(s + "\n"))
}

// int64ToString converts int64 to string without strconv or fmt
func int64ToString(n int64) string {
	if n == 0 {
		return "0"
	}

	var b [20]byte // max length for int64 with sign
	i := len(b)

	neg := false
	if n < 0 {
		neg = true
		n = -n
	}

	for n > 0 {
		i--
		b[i] = byte(n%10) + '0'
		n /= 10
	}

	if neg {
		i--
		b[i] = '-'
	}

	return string(b[i:])
}
