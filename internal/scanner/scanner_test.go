package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanner_WalkAndFilter(t *testing.T) {
	// Create a temporary mock repository directory
	tempDir, err := os.MkdirTemp("", "localgraph_test_repo")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test files
	files := map[string]string{
		"file1.go":                  "package main",
		"file2.go":                  "package main", // Will be ignored by .gitignore
		"ignored_dir/file3.go":      "package main", // Will be ignored by .gitignore
		"node_modules/file4.go":     "package main", // Will be ignored by default exclude list
		".gitignore":                "file2.go\nignored_dir/\n",
	}

	for path, content := range files {
		fullPath := filepath.Join(tempDir, path)
		err := os.MkdirAll(filepath.Dir(fullPath), 0755)
		if err != nil {
			t.Fatalf("Failed to create subdirs: %v", err)
		}
		err = os.WriteFile(fullPath, []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to write file %s: %v", path, err)
		}
	}

	// Run scanner
	scanner := New(tempDir)
	foundFiles, err := scanner.Scan()
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	// We expect only "file1.go" to be found
	expected := map[string]bool{
		filepath.Join(tempDir, "file1.go"): true,
	}

	if len(foundFiles) != len(expected) {
		t.Errorf("Expected %d files, got %d: %v", len(expected), len(foundFiles), foundFiles)
	}

	for _, file := range foundFiles {
		if !expected[file] {
			t.Errorf("Found unexpected file: %s", file)
		}
	}
}
