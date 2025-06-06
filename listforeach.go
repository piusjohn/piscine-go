package piscine

func ListForEach(l *List, f func(*NodeL)) {
	current := l.Head
	for current != nil {
		f(current) // Apply the given function to the current node
		current = current.Next
	}
}
