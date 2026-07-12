package scanner

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Scanner handles directory scanning and file filtering
type Scanner struct {
	rootDir string
}

// New creates a new Scanner instance
func New(rootDir string) *Scanner {
	return &Scanner{
		rootDir: rootDir,
	}
}

// Scan walks the rootDir and returns a list of files that are not ignored
func (s *Scanner) Scan() ([]string, error) {
	var files []string

	// Default ignore list (standard directories we always exclude)
	defaultIgnores := map[string]bool{
		".git":         true,
		"node_modules": true,
		"venv":         true,
		".venv":        true,
		"__pycache__":  true,
		".localgraph":  true,
	}

	// Load gitignore rules
	gitignorePatterns, err := s.loadGitignore()
	if err != nil {
		return nil, err
	}

	err = filepath.Walk(s.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(s.rootDir, path)
		if err != nil {
			return err
		}

		// Skip root directory walk evaluation
		if relPath == "." {
			return nil
		}

		// Check default ignores
		parts := strings.Split(relPath, string(filepath.Separator))
		for _, part := range parts {
			if defaultIgnores[part] {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		// Check gitignore patterns
		if s.isIgnored(relPath, gitignorePatterns) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Only include files (not directories) and target code files (Python, Go, JS/TS, Rust)
		if !info.IsDir() && s.isTargetLanguage(path) {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func (s *Scanner) loadGitignore() ([]string, error) {
	var patterns []string
	gitignorePath := filepath.Join(s.rootDir, ".gitignore")
	
	file, err := os.Open(gitignorePath)
	if os.IsNotExist(err) {
		return patterns, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Standardize line separators for paths
		line = filepath.ToSlash(line)
		patterns = append(patterns, line)
	}

	return patterns, scanner.Err()
}

func (s *Scanner) isIgnored(relPath string, patterns []string) bool {
	// Standardize to slash separators for pattern matching
	relPath = filepath.ToSlash(relPath)
	
	for _, pattern := range patterns {
		// If pattern ends with '/', it means directory match
		isDirPattern := strings.HasSuffix(pattern, "/")
		cleanPattern := strings.TrimSuffix(pattern, "/")

		// Split path into parts to check sub-directories
		parts := strings.Split(relPath, "/")
		for i, part := range parts {
			// If it's a directory pattern and we are matching a file, ensure we only match if it's a parent dir
			if isDirPattern && i == len(parts)-1 && !strings.HasSuffix(relPath, "/") {
				// Don't match directory patterns directly against files unless the parent matches
				continue
			}

			matched, _ := filepath.Match(cleanPattern, part)
			if matched {
				return true
			}
		}

		// Direct glob match on the entire relative path
		matched, _ := filepath.Match(cleanPattern, relPath)
		if matched {
			return true
		}

		// Subpath prefix match for directory patterns (e.g. ignored_dir/ matched against ignored_dir/file.go)
		if isDirPattern && strings.HasPrefix(relPath, cleanPattern+"/") {
			return true
		}
	}

	return false
}

func (s *Scanner) isTargetLanguage(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go", ".py", ".ts", ".js", ".rs", ".cpp", ".h", ".c":
		return true
	}
	return false
}
