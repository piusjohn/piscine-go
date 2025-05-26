// baseutils.go
package piscine

func isValidBase(base string) bool {
    if len(base) < 2 {
        return false
    }
    seen := make(map[rune]bool)
    for _, char := range base {
        if char == '+' || char == '-' {
            return false
        }
        if seen[char] {
            return false
        }
        seen[char] = true
    }
    return true
}