package query

import (
	"dagoba/internal/graph"
)

type Query struct {
	graph    *graph.Graph
	pipeline *Pipeline
}

func NewQuery(g *graph.Graph) *Query {
	return &Query{
		graph:    g,
		pipeline: NewPipeline(g),
	}
}

func (q *Query) Vertices(ids ...string) *Query {
	step := func(in <-chan Gremlin) <-chan Gremlin {
		out := make(chan Gremlin)
		go func() {
			defer close(out)
			for range in {
			}

			for _, id := range ids {
				if node, ok := q.graph.Nodes[id]; ok {
					// Seed a new Gremlin with its initial path
					out <- Gremlin{Current: node, Path: []*graph.Node{node}}
				}
			}
		}()
		return out
	}
	q.pipeline.AddStep(step)
	return q
}

// Out traverses outgoing edges of a specific label.
func (q *Query) Out(label string) *Query {
	step := func(in <-chan Gremlin) <-chan Gremlin {
		out := make(chan Gremlin)
		go func() {
			defer close(out)
			for g := range in {
				edges := q.graph.Out[g.Current.ID]
				for _, e := range edges {
					if label == "" || e.Label == label {
						target := q.graph.Nodes[e.To]

						// Clone the path to avoid race conditions and state mutation
						newPath := make([]*graph.Node, len(g.Path))
						copy(newPath, g.Path)
						newPath = append(newPath, target)

						out <- Gremlin{Current: target, Path: newPath}
					}
				}
			}
		}()
		return out
	}
	q.pipeline.AddStep(step)
	return q
}

// In traverses incoming edges of a specific label.
func (q *Query) In(label string) *Query {
	step := func(in <-chan Gremlin) <-chan Gremlin {
		out := make(chan Gremlin)
		go func() {
			defer close(out)
			for g := range in {
				edges := q.graph.In[g.Current.ID]
				for _, e := range edges {
					if label == "" || e.Label == label {
						target := q.graph.Nodes[e.From]

						newPath := make([]*graph.Node, len(g.Path))
						copy(newPath, g.Path)
						newPath = append(newPath, target)

						out <- Gremlin{Current: target, Path: newPath}
					}
				}
			}
		}()
		return out
	}
	q.pipeline.AddStep(step)
	return q
}

// Filter matches nodes by a specific property key and value.
func (q *Query) Filter(key string, value any) *Query {
	step := func(in <-chan Gremlin) <-chan Gremlin {
		out := make(chan Gremlin)
		go func() {
			defer close(out)
			for g := range in {
				if val, ok := g.Current.Props[key]; ok && val == value {
					out <- g
				}
			}
		}()
		return out
	}
	q.pipeline.AddStep(step)
	return q
}

// Run executes the query by passing a closed seed channel to the pipeline.
func (q *Query) Run() []Gremlin {
	seed := make(chan Gremlin)
	close(seed) // Empty seed to start the lazy evaluation chain
	return q.pipeline.Run(seed)
}
