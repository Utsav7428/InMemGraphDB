package graph

type Node struct {
	ID    string
	Props map[string]any
}

type Edge struct {
	From  string
	To    string
	Label string
	Props map[string]any
}

type Graph struct {
	Nodes map[string]*Node
	Out   map[string][]*Edge
	In    map[string][]*Edge
}

func New() *Graph {
	return &Graph{
		Nodes: make(map[string]*Node),
		Out:   make(map[string][]*Edge),
		In:    make(map[string][]*Edge),
	}
}

func (g *Graph) AddNode(n *Node) {
	g.Nodes[n.ID] = n
}

func (g *Graph) AddEdge(e *Edge) {
	g.Out[e.From] = append(g.Out[e.From], e)
	g.In[e.To] = append(g.In[e.To], e)
}
