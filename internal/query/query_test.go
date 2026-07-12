package query

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"localgraph/internal/db"
	"localgraph/internal/parser"
)

type MockEmbedder struct{}

func (me *MockEmbedder) Embed(text string) ([]float32, error) {
	if strings.Contains(text, "authentication") {
		return []float32{1, 0, 0}, nil
	}
	return []float32{0, 1, 0}, nil
}

func TestQueryEngine_GraphTraversal(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "localgraph_query_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	manager, err := db.New(dbPath)
	if err != nil {
		t.Fatalf("Failed to open DB: %v", err)
	}
	defer manager.Close()

	// Insert nodes forming a chain: func_a -> func_b -> func_c
	nodeA := parser.Node{
		ID:         "src/auth.py::func_a",
		Name:       "func_a",
		Type:       "function",
		FilePath:   "src/auth.py",
		SourceCode: "def func_a(): func_b()",
		Embedding:  []float32{1, 0, 0},
	}
	nodeB := parser.Node{
		ID:         "src/db.py::func_b",
		Name:       "func_b",
		Type:       "function",
		FilePath:   "src/db.py",
		SourceCode: "def func_b(): func_c()",
		Embedding:  []float32{0.5, 0.5, 0},
	}
	nodeC := parser.Node{
		ID:         "src/utils.py::func_c",
		Name:       "func_c",
		Type:       "function",
		FilePath:   "src/utils.py",
		SourceCode: "def func_c(): pass",
		Embedding:  []float32{0, 0, 1},
	}

	_ = manager.SaveNode(nodeA)
	_ = manager.SaveNode(nodeB)
	_ = manager.SaveNode(nodeC)

	// Save relationship edges
	_ = manager.SaveEdge(parser.Edge{Source: nodeA.ID, Target: nodeB.ID, Type: "CALLS"})
	_ = manager.SaveEdge(parser.Edge{Source: nodeB.ID, Target: nodeC.ID, Type: "CALLS"})

	engine := New(manager, &MockEmbedder{}, 5)

	// Traverse starting at A with depth 2
	traversedNodes, err := engine.TraverseGraph(nodeA.ID, 2)
	if err != nil {
		t.Fatalf("TraverseGraph failed: %v", err)
	}

	// We expect A, B, and C to be returned
	expectedIDs := map[string]bool{
		nodeA.ID: true,
		nodeB.ID: true,
		nodeC.ID: true,
	}

	if len(traversedNodes) != len(expectedIDs) {
		t.Errorf("Expected %d traversed nodes, got %d", len(expectedIDs), len(traversedNodes))
	}

	for _, n := range traversedNodes {
		if !expectedIDs[n.ID] {
			t.Errorf("Returned unexpected node in traversal: %s", n.ID)
		}
	}
}

func TestQueryEngine_SearchAndFormat(t *testing.T) {
	tempDir, _ := os.MkdirTemp("", "localgraph_search_test")
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	manager, _ := db.New(dbPath)
	defer manager.Close()

	nodeA := parser.Node{
		ID:         "src/auth.py::func_a",
		Name:       "func_a",
		Type:       "function",
		FilePath:   "src/auth.py",
		SourceCode: "def func_a(): pass",
		Docstring:  "Handles authentication.",
		Embedding:  []float32{1, 0, 0},
	}
	_ = manager.SaveNode(nodeA)

	engine := New(manager, &MockEmbedder{}, 5)
	markdown, err := engine.Search("Do we have authentication logic?")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	// The output should contain our code blocks and metadata
	if !strings.Contains(markdown, "src/auth.py::func_a") {
		t.Errorf("Expected markdown to contain node ID, got: %s", markdown)
	}
	if !strings.Contains(markdown, "def func_a(): pass") {
		t.Errorf("Expected markdown to contain source code, got: %s", markdown)
	}
	if !strings.Contains(markdown, "Handles authentication.") {
		t.Errorf("Expected markdown to contain docstring, got: %s", markdown)
	}
}
