package query

import "dagoba/internal/graph"

type Gremlin struct {
	Current *graph.Node
	Path    []*graph.Node
}

type Step func(<-chan Gremlin) <-chan Gremlin

type Pipeline struct {
	graph *graph.Graph
	steps []Step
}

func NewPipeline(g *graph.Graph) *Pipeline {
	return &Pipeline{graph: g}
}

func (p *Pipeline) AddStep(s Step) {
	p.steps = append(p.steps, s)
}

func (p *Pipeline) Run(initial <-chan Gremlin) []Gremlin {
	out := initial
	for _, step := range p.steps {
		out = step(out)
	}

	var results []Gremlin
	for g := range out {
		results = append(results, g)
	}
	return results
}
