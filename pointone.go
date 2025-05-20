package piscine

// PointOne takes a pointer to an int and sets the value of the int to 1
func PointOne(n *int) {
	*n = 1 // Dereference the pointer and set the value it points to as 1
}
