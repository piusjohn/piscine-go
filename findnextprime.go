package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	if nb == 3 {
		return 3
	}
	// Start from the next odd number less than or equal to nb
	candidate := nb
	if candidate%2 == 0 {
		candidate++
	} else {
		// Ensure candidate is at least nb, but if nb is even, handled above
	}
	for {
		if isPrime(candidate) {
			return candidate
		}
		if candidate%2 == 0 {
			candidate++
		} else {
			candidate += 2
		}
	}
}

func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	// Check for divisors up to sqrt(n) of the form 6k ± 1
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}
