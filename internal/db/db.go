package db

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"localgraph/internal/parser"
)

// Manager handles all interactions with the local SQLite database
type Manager struct {
	db *sql.DB
}

// New creates a new Manager and initializes the SQLite database and schema
func New(dbPath string) (*Manager, error) {
	// Create directory structure if it doesn't exist
	dir := filepath.Dir(dbPath)
	if dir != "." && dir != "" {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return nil, fmt.Errorf("failed to create DB directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open SQLite database: %w", err)
	}

	m := &Manager{db: db}
	if err := m.migrate(); err != nil {
		db.Close()
		return nil, err
	}

	return m, nil
}

// Close closes the database connection
func (m *Manager) Close() error {
	return m.db.Close()
}

func (m *Manager) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS nodes (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		file_path TEXT NOT NULL,
		start_line INTEGER NOT NULL,
		end_line INTEGER NOT NULL,
		source_code TEXT NOT NULL,
		docstring TEXT,
		hash TEXT NOT NULL,
		embedding BLOB
	);

	CREATE TABLE IF NOT EXISTS edges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_node_id TEXT NOT NULL,
		target_node_id TEXT NOT NULL,
		relationship_type TEXT NOT NULL,
		UNIQUE(source_node_id, target_node_id, relationship_type)
	);
	`
	_, err := m.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}
	return nil
}

// SaveNode inserts or replaces a code node in the database
func (m *Manager) SaveNode(n parser.Node) error {
	embeddingBytes := float32ToBytes(n.Embedding)
	query := `
	INSERT OR REPLACE INTO nodes (id, name, type, file_path, start_line, end_line, source_code, docstring, hash, embedding)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`
	_, err := m.db.Exec(query, n.ID, n.Name, n.Type, n.FilePath, n.StartLine, n.EndLine, n.SourceCode, n.Docstring, n.Hash, embeddingBytes)
	if err != nil {
		return fmt.Errorf("failed to save node %s: %w", n.ID, err)
	}
	return nil
}

// GetNode retrieves a code node by its ID
func (m *Manager) GetNode(id string) (parser.Node, error) {
	query := `
	SELECT id, name, type, file_path, start_line, end_line, source_code, COALESCE(docstring, ''), hash, embedding
	FROM nodes WHERE id = ?;
	`
	var n parser.Node
	var embeddingBytes []byte
	err := m.db.QueryRow(query, id).Scan(&n.ID, &n.Name, &n.Type, &n.FilePath, &n.StartLine, &n.EndLine, &n.SourceCode, &n.Docstring, &n.Hash, &embeddingBytes)
	if err != nil {
		return parser.Node{}, err
	}
	n.Embedding = bytesToFloat32(embeddingBytes)
	return n, nil
}

// GetAllNodes retrieves all code nodes currently saved in the database
func (m *Manager) GetAllNodes() ([]parser.Node, error) {
	query := `
	SELECT id, name, type, file_path, start_line, end_line, source_code, COALESCE(docstring, ''), hash, embedding
	FROM nodes;
	`
	rows, err := m.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []parser.Node
	for rows.Next() {
		var n parser.Node
		var embeddingBytes []byte
		err := rows.Scan(&n.ID, &n.Name, &n.Type, &n.FilePath, &n.StartLine, &n.EndLine, &n.SourceCode, &n.Docstring, &n.Hash, &embeddingBytes)
		if err != nil {
			return nil, err
		}
		n.Embedding = bytesToFloat32(embeddingBytes)
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// SaveEdge inserts or replaces a directed edge in the database
func (m *Manager) SaveEdge(e parser.Edge) error {
	query := `
	INSERT OR IGNORE INTO edges (source_node_id, target_node_id, relationship_type)
	VALUES (?, ?, ?);
	`
	_, err := m.db.Exec(query, e.Source, e.Target, e.Type)
	if err != nil {
		return fmt.Errorf("failed to save edge from %s to %s: %w", e.Source, e.Target, err)
	}
	return nil
}

// GetEdgesForNode retrieves all edges originating from a specific node
func (m *Manager) GetEdgesForNode(sourceID string) ([]parser.Edge, error) {
	query := `
	SELECT source_node_id, target_node_id, relationship_type
	FROM edges WHERE source_node_id = ?;
	`
	rows, err := m.db.Query(query, sourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []parser.Edge
	for rows.Next() {
		var e parser.Edge
		if err := rows.Scan(&e.Source, &e.Target, &e.Type); err != nil {
			return nil, err
		}
		edges = append(edges, e)
	}
	return edges, nil
}

// IsFileUnchanged checks if a file's contents match the cached hash in the DB
func (m *Manager) IsFileUnchanged(filePath string, hash string) bool {
	query := `SELECT 1 FROM nodes WHERE file_path = ? AND hash = ? LIMIT 1;`
	var exists int
	err := m.db.QueryRow(query, filePath, hash).Scan(&exists)
	return err == nil
}

// ClearFileElements deletes all nodes and edges associated with a file
func (m *Manager) ClearFileElements(filePath string) error {
	// First delete all edges linked to nodes in this file, or the file itself
	edgeQuery := `
	DELETE FROM edges 
	WHERE source_node_id IN (SELECT id FROM nodes WHERE file_path = ?)
	   OR target_node_id IN (SELECT id FROM nodes WHERE file_path = ?)
	   OR source_node_id = ? 
	   OR target_node_id = ?;
	`
	_, err := m.db.Exec(edgeQuery, filePath, filePath, filePath, filePath)
	if err != nil {
		return fmt.Errorf("failed to clear file edges for %s: %w", filePath, err)
	}

	// Then delete the nodes
	nodeQuery := `DELETE FROM nodes WHERE file_path = ?;`
	_, err = m.db.Exec(nodeQuery, filePath)
	if err != nil {
		return fmt.Errorf("failed to clear file nodes for %s: %w", filePath, err)
	}
	return nil
}

// Serialization helpers for float32 array database storage
func float32ToBytes(floats []float32) []byte {
	if len(floats) == 0 {
		return nil
	}
	buf := new(bytes.Buffer)
	for _, f := range floats {
		_ = binary.Write(buf, binary.LittleEndian, f)
	}
	return buf.Bytes()
}

func bytesToFloat32(b []byte) []float32 {
	if len(b) == 0 {
		return nil
	}
	floats := make([]float32, len(b)/4)
	for i := 0; i < len(floats); i++ {
		bits := binary.LittleEndian.Uint32(b[i*4 : (i+1)*4])
		floats[i] = math.Float32frombits(bits)
	}
	return floats
}
