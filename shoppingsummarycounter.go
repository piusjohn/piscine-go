package piscine

import "strings"

func ShoppingSummaryCounter(str string) map[string]int {
	counts := make(map[string]int)
	items := strings.Split(str, " ")

	for _, item := range items {
		counts[item]++
	}

	return counts
}
