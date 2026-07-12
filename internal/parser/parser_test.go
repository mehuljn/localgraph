package parser

import (
	"testing"
)

func TestParser_ParsePython(t *testing.T) {
	code := `
import os
from math import sqrt

def calculate_distance(x, y):
    """Calculate the distance from origin."""
    val = sqrt(x*x + y*y)
    helper_function(val)
    return val

class DistanceCalculator:
    def __init__(self, multiplier):
        self.mult = multiplier

    def scaled_distance(self, x, y):
        raw = calculate_distance(x, y)
        return raw * self.mult
`

	p := New()
	result, err := p.ParsePython(code, "test_file.py")
	if err != nil {
		t.Fatalf("ParsePython returned error: %v", err)
	}

	// Verify Node counts
	expectedNodes := map[string]string{
		"test_file.py::calculate_distance":                  "function",
		"test_file.py::DistanceCalculator":                   "class",
		"test_file.py::DistanceCalculator::__init__":        "method",
		"test_file.py::DistanceCalculator::scaled_distance": "method",
	}

	for id, expectedType := range expectedNodes {
		node, exists := result.Nodes[id]
		if !exists {
			t.Errorf("Expected node %s not found", id)
			continue
		}
		if node.Type != expectedType {
			t.Errorf("Node %s: expected type %s, got %s", id, expectedType, node.Type)
		}
	}

	// Verify imports and calls (Edges)
	expectedEdges := []struct {
		Source string
		Target string
		Type   string
	}{
		{"test_file.py", "os", "IMPORTS"},
		{"test_file.py", "math::sqrt", "IMPORTS"},
		{"test_file.py::calculate_distance", "sqrt", "CALLS"},
		{"test_file.py::calculate_distance", "helper_function", "CALLS"},
		{"test_file.py::DistanceCalculator::scaled_distance", "calculate_distance", "CALLS"},
	}

	for _, expectedEdge := range expectedEdges {
		found := false
		for _, edge := range result.Edges {
			if edge.Source == expectedEdge.Source && edge.Target == expectedEdge.Target && edge.Type == expectedEdge.Type {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected edge not found: %s --[%s]--> %s", expectedEdge.Source, expectedEdge.Type, expectedEdge.Target)
		}
	}
}

func TestParser_ParseGo(t *testing.T) {
	code := `
package main

import (
	"fmt"
	"math"
)

// Server represents a mock engine
type Server struct {
	port int
}

// Handler is a callback interface
type Handler interface {
	Handle(req string)
}

func NewServer(port int) *Server {
	fmt.Println("Creating server")
	return &Server{port: port}
}

func (s *Server) Start() {
	raw := math.Sqrt(16)
	helper(raw)
}
`

	p := New()
	result, err := p.ParseGo(code, "main.go")
	if err != nil {
		t.Fatalf("ParseGo returned error: %v", err)
	}

	// Verify Node counts and types
	expectedNodes := map[string]string{
		"main.go::Server":           "struct",
		"main.go::Handler":          "interface",
		"main.go::NewServer":        "function",
		"main.go::Server::Start":    "method",
	}

	for id, expectedType := range expectedNodes {
		node, exists := result.Nodes[id]
		if !exists {
			t.Errorf("Expected node %s not found", id)
			continue
		}
		if node.Type != expectedType {
			t.Errorf("Node %s: expected type %s, got %s", id, expectedType, node.Type)
		}
	}

	// Verify imports and calls (Edges)
	expectedEdges := []struct {
		Source string
		Target string
		Type   string
	}{
		{"main.go", "fmt", "IMPORTS"},
		{"main.go", "math", "IMPORTS"},
		{"main.go::NewServer", "Println", "CALLS"},
		{"main.go::Server::Start", "Sqrt", "CALLS"},
		{"main.go::Server::Start", "helper", "CALLS"},
	}

	for _, expectedEdge := range expectedEdges {
		found := false
		for _, edge := range result.Edges {
			if edge.Source == expectedEdge.Source && edge.Target == expectedEdge.Target && edge.Type == expectedEdge.Type {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected edge not found: %s --[%s]--> %s", expectedEdge.Source, expectedEdge.Type, expectedEdge.Target)
		}
	}
}
