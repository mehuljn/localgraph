package db

import (
	"os"
	"path/filepath"
	"testing"

	"localgraph/internal/parser"
)

func TestDB_InitializeAndMigrations(t *testing.T) {
	// Create a temporary database file
	tempDir, err := os.MkdirTemp("", "localgraph_db_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	manager, err := New(dbPath)
	if err != nil {
		t.Fatalf("Failed to create DB manager: %v", err)
	}
	defer manager.Close()

	// Verify tables are created by running a check query
	_, err = manager.db.Exec("SELECT 1 FROM nodes LIMIT 1")
	if err != nil {
		t.Errorf("nodes table does not exist or is invalid: %v", err)
	}

	_, err = manager.db.Exec("SELECT 1 FROM edges LIMIT 1")
	if err != nil {
		t.Errorf("edges table does not exist or is invalid: %v", err)
	}
}

func TestDB_NodeAndEdgeCRUD(t *testing.T) {
	tempDir, _ := os.MkdirTemp("", "localgraph_db_crud_test")
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	manager, _ := New(dbPath)
	defer manager.Close()

	// 1. Insert Nodes
	node1 := parser.Node{
		ID:         "file1.py::func_a",
		Name:       "func_a",
		Type:       "function",
		FilePath:   "file1.py",
		StartLine:  10,
		EndLine:    20,
		SourceCode: "def func_a(): pass",
		Docstring:  "A test function.",
		Hash:       "hash_a1",
	}

	node2 := parser.Node{
		ID:         "file1.py::func_b",
		Name:       "func_b",
		Type:       "function",
		FilePath:   "file1.py",
		StartLine:  22,
		EndLine:    30,
		SourceCode: "def func_b(): pass",
		Docstring:  "Another test function.",
		Hash:       "hash_a1", // Same file hash
	}

	err := manager.SaveNode(node1)
	if err != nil {
		t.Fatalf("SaveNode failed: %v", err)
	}
	_ = manager.SaveNode(node2)

	// Retrieve Nodes
	retrieved, err := manager.GetNode(node1.ID)
	if err != nil {
		t.Fatalf("GetNode failed: %v", err)
	}

	if retrieved.Name != node1.Name || retrieved.Type != node1.Type || retrieved.Docstring != node1.Docstring {
		t.Errorf("Retrieved node mismatch. Expected %+v, got %+v", node1, retrieved)
	}

	// 2. Insert Edges
	edge := parser.Edge{
		Source: node1.ID,
		Target: node2.ID,
		Type:   "CALLS",
	}

	err = manager.SaveEdge(edge)
	if err != nil {
		t.Fatalf("SaveEdge failed: %v", err)
	}

	edges, err := manager.GetEdgesForNode(node1.ID)
	if err != nil {
		t.Fatalf("GetEdgesForNode failed: %v", err)
	}

	if len(edges) != 1 || edges[0].Target != node2.ID || edges[0].Type != "CALLS" {
		t.Errorf("Retrieved edges mismatch. Got %+v", edges)
	}
}

func TestDB_IncrementalHashingAndClear(t *testing.T) {
	tempDir, _ := os.MkdirTemp("", "localgraph_db_hashing_test")
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	manager, _ := New(dbPath)
	defer manager.Close()

	filePath := "src/main.py"
	hash1 := "old_hash"
	hash2 := "new_hash"

	// Insert mock parser result
	node := parser.Node{
		ID:         "src/main.py::run",
		Name:       "run",
		Type:       "function",
		FilePath:   filePath,
		StartLine:  1,
		EndLine:    10,
		SourceCode: "def run(): pass",
		Hash:       hash1,
	}
	_ = manager.SaveNode(node)

	// Since node exists for src/main.py with hash1, IsFileUnchanged should return true for hash1
	unchanged := manager.IsFileUnchanged(filePath, hash1)
	if !unchanged {
		t.Errorf("Expected IsFileUnchanged to be true for old_hash")
	}

	// It should return false for hash2 (new/modified file)
	unchanged = manager.IsFileUnchanged(filePath, hash2)
	if unchanged {
		t.Errorf("Expected IsFileUnchanged to be false for new_hash")
	}

	// Clear file elements (simulating file reload/modification)
	err := manager.ClearFileElements(filePath)
	if err != nil {
		t.Fatalf("ClearFileElements failed: %v", err)
	}

	// Nodes and edges for src/main.py should now be deleted
	_, err = manager.GetNode(node.ID)
	if err == nil {
		t.Errorf("Expected node to be deleted after ClearFileElements")
	}
}
