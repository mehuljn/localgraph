package query

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"

	"localgraph/internal/db"
	"localgraph/internal/parser"
	"localgraph/internal/vector"
)

// Engine orchestrates vector search and graph-traversal context generation
type Engine struct {
	dbManager       *db.Manager
	embedder        vector.Embedder
	maxContextNodes int
}

// New creates a new query Engine
func New(dbManager *db.Manager, embedder vector.Embedder, maxContextNodes int) *Engine {
	return &Engine{
		dbManager:       dbManager,
		embedder:        embedder,
		maxContextNodes: maxContextNodes,
	}
}

type queueItem struct {
	nodeID string
	depth  int
}

// TraverseGraph performs a BFS traversal from a start node up to maxDepth
func (e *Engine) TraverseGraph(startNodeID string, maxDepth int) ([]parser.Node, error) {
	var results []parser.Node
	visited := make(map[string]bool)
	queue := []queueItem{{nodeID: startNodeID, depth: 0}}

	for len(queue) > 0 {
		// Dequeue
		item := queue[0]
		queue = queue[1:]

		if visited[item.nodeID] {
			continue
		}
		visited[item.nodeID] = true

		// Fetch node from database
		node, err := e.dbManager.GetNode(item.nodeID)
		if err == sql.ErrNoRows {
			// Skip external symbols that aren't indexed in the DB (e.g. stdlib packages)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("failed to fetch node %s: %w", item.nodeID, err)
		}

		results = append(results, node)

		// Expand children if depth limit is not reached
		if item.depth < maxDepth {
			edges, err := e.dbManager.GetEdgesForNode(item.nodeID)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch edges for %s: %w", item.nodeID, err)
			}

			for _, edge := range edges {
				if !visited[edge.Target] {
					queue = append(queue, queueItem{
						nodeID: edge.Target,
						depth:  item.depth + 1,
					})
				}
			}
		}
	}

	return results, nil
}

// Search processes a natural language prompt, performs hybrid query, and formats Markdown context
func (e *Engine) Search(prompt string) (string, error) {
	// 1. Generate query vector
	queryVector, err := e.embedder.Embed(prompt)
	if err != nil {
		return "", fmt.Errorf("failed to generate prompt embedding: %w", err)
	}

	// 2. Fetch all nodes to score
	allNodes, err := e.dbManager.GetAllNodes()
	if err != nil {
		return "", fmt.Errorf("failed to retrieve all nodes: %w", err)
	}

	if len(allNodes) == 0 {
		return "No index data found in local database. Please run 'localgraph index' first.", nil
	}

	// 3. Rank nodes semantically (getting top 3 primary matches)
	topMatches := vector.RankNodes(allNodes, queryVector, 3)

	// 4. Gather local graph context for top matches (depth 1 to avoid exponential call-graph fan-out)
	finalNodesMap := make(map[string]parser.Node)
	for _, match := range topMatches {
		traversed, err := e.TraverseGraph(match.Node.ID, 1)
		if err != nil {
			return "", fmt.Errorf("graph traversal failed for match %s: %w", match.Node.ID, err)
		}
		for _, n := range traversed {
			finalNodesMap[n.ID] = n
		}
	}

	// 5. Enforce budget: Compile all traversed candidates, rank them semantically, and cap at maxContextNodes
	var candidateNodes []parser.Node
	for _, n := range finalNodesMap {
		candidateNodes = append(candidateNodes, n)
	}

	// Rank the full context candidates and limit to configured cap
	rankedContext := vector.RankNodes(candidateNodes, queryVector, e.maxContextNodes)

	// 6. Format results to Markdown context
	var sb strings.Builder
	sb.WriteString("# LocalGraph: Retained Context\n\n")
	sb.WriteString("Below is the structural codebase context related to your query:\n\n")

	for _, item := range rankedContext {
		n := item.Node
		sb.WriteString(fmt.Sprintf("## Symbol: `%s`\n", n.ID))
		sb.WriteString(fmt.Sprintf("* **File Path:** `%s` (Lines %d-%d)\n", n.FilePath, n.StartLine, n.EndLine))
		sb.WriteString(fmt.Sprintf("* **Type:** `%s`\n", n.Type))
		sb.WriteString(fmt.Sprintf("* **Similarity Score:** `%.3f`\n", item.Score))
		if n.Docstring != "" {
			sb.WriteString(fmt.Sprintf("* **Docstring:** *%s*\n", n.Docstring))
		}

		// Deduce language block syntax based on file extension
		lang := "python"
		ext := strings.ToLower(filepath.Ext(n.FilePath))
		if ext == ".go" {
			lang = "go"
		} else if ext == ".rs" {
			lang = "rust"
		} else if ext == ".ts" || ext == ".js" {
			lang = "javascript"
		}

		sb.WriteString(fmt.Sprintf("\n```%s\n", lang))
		sb.WriteString(truncateCode(n.SourceCode, 60)) // Truncate files longer than 60 lines
		sb.WriteString("\n```\n\n")
	}

	return sb.String(), nil
}

// truncateCode trims code blocks longer than maxLines to prevent context window exhaustion
func truncateCode(code string, maxLines int) string {
	lines := strings.Split(code, "\n")
	if len(lines) <= maxLines {
		return code
	}

	// Keep the first 35 lines and last 15 lines of the block, replacing the rest
	keepStart := 35
	keepEnd := 15
	if keepStart+keepEnd >= len(lines) {
		return code
	}

	var sb strings.Builder
	for i := 0; i < keepStart; i++ {
		sb.WriteString(lines[i] + "\n")
	}
	sb.WriteString("\n// ... [truncated for context size] ...\n\n")
	for i := len(lines) - keepEnd; i < len(lines); i++ {
		sb.WriteString(lines[i])
		if i < len(lines)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
