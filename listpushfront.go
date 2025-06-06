package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	if l.Head == nil {
		// List is empty, so Head and Tail both point to new node
		l.Head = newNode
		l.Tail = newNode
	} else {
		// Insert at front
		newNode.Next = l.Head
		l.Head = newNode
	}
}
