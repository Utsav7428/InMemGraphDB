package graph_test

import (
	"dagoba/internal/graph"
	"testing"
)

func TestGraphInitialization(t *testing.T) {
	g := graph.New()
	if g.Nodes == nil || g.In == nil || g.Out == nil {
		t.Fatal("Graph maps were not initialized correctly")
	}
}

func TestAddNode(t *testing.T) {
	g := graph.New()
	node := &graph.Node{
		ID:    "node-1",
		Props: map[string]any{"key": "value"},
	}

	g.AddNode(node)

	retrieved, exists := g.Nodes["node-1"]
	if !exists {
		t.Fatalf("Node was not added to the graph")
	}
	if retrieved.Props["key"] != "value" {
		t.Errorf("Expected property 'value', got %v", retrieved.Props["key"])
	}
}

func TestAddEdge(t *testing.T) {
	g := graph.New()

	g.AddNode(&graph.Node{ID: "A"})
	g.AddNode(&graph.Node{ID: "B"})

	edge := &graph.Edge{
		From:  "A",
		To:    "B",
		Label: "connects_to",
	}
	g.AddEdge(edge)

	t.Run("Check Outgoing Adjacency", func(t *testing.T) {
		outEdges, ok := g.Out["A"]
		if !ok || len(outEdges) != 1 {
			t.Fatalf("Expected 1 outgoing edge for A, got %d", len(outEdges))
		}
		if outEdges[0].To != "B" || outEdges[0].Label != "connects_to" {
			t.Errorf("Outgoing edge data corrupted")
		}
	})

	t.Run("Check Incoming Adjacency", func(t *testing.T) {
		inEdges, ok := g.In["B"]
		if !ok || len(inEdges) != 1 {
			t.Fatalf("Expected 1 incoming edge for B, got %d", len(inEdges))
		}
		if inEdges[0].From != "A" || inEdges[0].Label != "connects_to" {
			t.Errorf("Incoming edge data corrupted")
		}
	})
}
