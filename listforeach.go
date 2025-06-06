package piscine

func Add2_node(node *NodeL) {
	if val, ok := node.Data.(int); ok {
		node.Data = val + 2
	}
}
