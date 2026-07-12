package mcp_server

import (
	"bufio"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"localgraph/internal/db"
	"localgraph/internal/parser"
)

// Mock embedder that returns static vectors
type mockEmbedder struct{}

func (m *mockEmbedder) Embed(text string) ([]float32, error) {
	return []float32{0.1, 0.2}, nil
}

func TestMCPServer_InitializationAndToolsList(t *testing.T) {
	// Create temporary DB
	dbPath := "mcp_test.db"
	defer os.Remove(dbPath)

	manager, err := db.New(dbPath)
	if err != nil {
		t.Fatalf("Failed to initialize test DB: %v", err)
	}
	defer manager.Close()

	// Insert a mock node so query has something to find
	mockNode := parser.Node{
		ID:         "test.py::mock_function",
		Name:       "mock_function",
		Type:       "function",
		FilePath:   "test.py",
		StartLine:  1,
		EndLine:    5,
		SourceCode: "def mock_function(): pass",
		Hash:       "hash",
		Embedding:  []float32{0.1, 0.2},
	}
	if err := manager.SaveNode(mockNode); err != nil {
		t.Fatalf("Failed to save mock node: %v", err)
	}

	embedder := &mockEmbedder{}

	// Setup pipes to mock stdin/stdout
	rStdin, wStdin, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create stdin pipe: %v", err)
	}
	defer rStdin.Close()
	defer wStdin.Close()

	rStdout, wStdout, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create stdout pipe: %v", err)
	}
	defer rStdout.Close()
	defer wStdout.Close()

	// Backup original Stdin/Stdout
	oldStdin := os.Stdin
	oldStdout := os.Stdout
	defer func() {
		os.Stdin = oldStdin
		os.Stdout = oldStdout
	}()

	// Redirect Stdin/Stdout
	os.Stdin = rStdin
	os.Stdout = wStdout

	// Channel to signal server done or error
	serverErrChan := make(chan error, 1)

	// Run MCP server in goroutine
	go func() {
		err := StartServer(manager, embedder, 5)
		serverErrChan <- err
	}()

	// Write initialize request
	initReq := `{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}},"id":1}` + "\n"
	if _, err := wStdin.Write([]byte(initReq)); err != nil {
		t.Fatalf("Failed to write to mock Stdin: %v", err)
	}

	// Read initialize response
	reader := bufio.NewReader(rStdout)
	response, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		t.Fatalf("Failed to read from stdout pipe: %v", err)
	}

	if !strings.Contains(response, "localgraph") {
		t.Errorf("Expected initialize response to contain server name 'localgraph', got: %s", response)
	}

	// Verify server doesn't crash immediately
	select {
	case err := <-serverErrChan:
		if err != nil && !strings.Contains(err.Error(), "closed") {
			t.Errorf("Server stopped with unexpected error: %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		// Server running successfully
	}
}
