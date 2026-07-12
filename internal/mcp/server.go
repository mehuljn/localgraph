package mcp_server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"localgraph/internal/db"
	"localgraph/internal/query"
	"localgraph/internal/vector"
)

// StartServer starts the MCP server over standard input/output
func StartServer(dbManager *db.Manager, embedder vector.Embedder, maxContextNodes int) error {
	engine := query.New(dbManager, embedder, maxContextNodes)

	// Create a new MCP server
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "localgraph",
		Version: "0.1.0",
	}, nil)

	// Arguments struct for search tool
	type searchArgs struct {
		Query string `json:"query" jsonschema_description:"The natural language search query to run against the codebase"`
	}

	// Register the search tool
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_codebase_graph",
		Description: "Perform a hybrid vector search and graph-traversal to get structural context for a prompt",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args searchArgs) (*mcp.CallToolResult, any, error) {
		markdown, err := engine.Search(args.Query)
		if err != nil {
			return nil, nil, fmt.Errorf("search failed: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: markdown,
				},
			},
		}, nil, nil
	})

	// Run standard input/output transport
	return s.Run(context.Background(), &mcp.StdioTransport{})
}
