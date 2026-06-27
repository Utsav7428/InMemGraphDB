package query_test

import (
	"dagoba/internal/graph"
	"dagoba/internal/query"
	"testing"
)

func setupSocialGraph() *graph.Graph {
	g := graph.New()

	g.AddNode(&graph.Node{ID: "alice", Props: map[string]any{"name": "Alice", "age": 28, "role": "dev"}})
	g.AddNode(&graph.Node{ID: "bob", Props: map[string]any{"name": "Bob", "age": 30, "role": "manager"}})
	g.AddNode(&graph.Node{ID: "charlie", Props: map[string]any{"name": "Charlie", "age": 25, "role": "dev"}})
	g.AddNode(&graph.Node{ID: "david", Props: map[string]any{"name": "David", "age": 35, "role": "architect"}})

	g.AddEdge(&graph.Edge{From: "alice", To: "bob", Label: "knows"})
	g.AddEdge(&graph.Edge{From: "alice", To: "charlie", Label: "knows"})

	g.AddEdge(&graph.Edge{From: "bob", To: "charlie", Label: "manages"})
	g.AddEdge(&graph.Edge{From: "bob", To: "david", Label: "manages"})

	g.AddEdge(&graph.Edge{From: "charlie", To: "david", Label: "knows"})

	return g
}

func TestGraphTraversal(t *testing.T) {
	g := setupSocialGraph()

	t.Run("1 Degree Out", func(t *testing.T) {
		q := query.NewQuery(g).Vertices("alice").Out("knows")
		results := q.Run()

		if len(results) != 2 {
			t.Fatalf("Expected 2 results, got %d", len(results))
		}
	})

	t.Run("2 Degrees Out (Alice -> knows -> knows)", func(t *testing.T) {
		q := query.NewQuery(g).Vertices("alice").Out("knows").Out("knows")
		results := q.Run()

		if len(results) != 1 {
			t.Fatalf("Expected 1 result, got %d", len(results))
		}
		if results[0].Current.ID != "david" {
			t.Errorf("Expected 'david', got %s", results[0].Current.ID)
		}
	})

	t.Run("Filter by Property", func(t *testing.T) {
		q := query.NewQuery(g).Vertices("bob").Out("manages").Filter("role", "dev")
		results := q.Run()

		if len(results) != 1 {
			t.Fatalf("Expected 1 result, got %d", len(results))
		}
		if results[0].Current.ID != "charlie" {
			t.Errorf("Expected 'charlie', got %s", results[0].Current.ID)
		}
	})

	t.Run("Path History Preservation", func(t *testing.T) {
		q := query.NewQuery(g).Vertices("alice").Out("knows").Out("knows")
		results := q.Run()

		path := results[0].Path
		if len(path) != 3 {
			t.Fatalf("Expected path length of 3, got %d", len(path))
		}

		if path[0].ID != "alice" || path[1].ID != "charlie" || path[2].ID != "david" {
			t.Errorf("Path history is incorrect. Got: %s -> %s -> %s", path[0].ID, path[1].ID, path[2].ID)
		}
	})
}
