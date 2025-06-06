package piscine

func ListForEach(l *NodeL, f func(*NodeL)) {
	for l != nil {
		f(l)
		l = l.Next
	}
}
