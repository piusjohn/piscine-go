
package piscine

// Max returns the maximum value in a slice of integers.
// If the slice is empty, it returns 0.
func Max(a []int) int {
    if len(a) == 0 {
        return 0
    }

    max := a[0]
    for _, num := range a {
        if num > max {
            max = num
        }
    }

    return max
}
