package cluster

// Node represents a single process in the distributed system.
// Keep this tiny until networking and membership are real requirements.
type Node struct {
	id string
}

func NewNode(id string) *Node {
	return &Node{id: id}
}

func (n *Node) ID() string {
	return n.id
}
