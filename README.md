# LocalGraph: Local Code GraphRAG Engine

LocalGraph is a zero-dependency, local-first **GraphRAG CLI tool** written in Go. It parses codebases using Tree-sitter, computes semantic vector embeddings via local models (LM Studio / Ollama), and constructs an interactive SQLite relationship graph (Imports, Definitions, Calls). 

It is designed to plug directly into developer agents and IDEs (like OpenCode, Cursor, and Claude Desktop) using the **Model Context Protocol (MCP)**, providing structural and semantic codebase context.

---

## 📖 Project Documentation

We prepared detailed documentation covering the blueprint, implementation progress, testing, and evaluation metrics:
*   [Architecture Specification](docs/architecture.md) — Database schema, parsing rules, and query design.
*   [Implementation Plan & Checklist](docs/implementation_plan.md) — TDD phases, progress checklists, and milestones.
*   [Testing Strategy](docs/testing_strategy.md) — Mock schemas and directory layouts.
*   [Retrieval Evaluation & Benchmarking](docs/evaluation.md) — Multi-entry search optimization, token overhead budget analysis, and test suites.

---

## 🗺️ The Concept: Map vs. Territory

Based on comparative analysis on production codebases (like Kubernetes' `flannel` CNI and `fastapi`), the utility of LocalGraph can be summarized as:

> **"LocalGraph gives you the map (symbols, relationships, structure). Standard tools give you the territory (implementation details, logic, edge cases)."**

It is a complementary tool designed to help you quickly understand *where* to explore before using standard read/grep commands to dive deep.

### 🚀 Where LocalGraph Shines
*   **Interface/Implementation Mapping:** Finding all concrete structs or classes implementing a specific interface across packages.
*   **Dependency Impact Analysis:** Instantly seeing what classes, methods, or packages depend on a given struct.
*   **Data Flow & Type Propagation:** Tracing how a data structure (e.g. `Lease` or `Config`) moves through function signatures in the codebase.
*   **Fast Onboarding:** Getting a 10,000-foot view of a completely unfamiliar repository.

### 🎯 Productive Query Examples

| Query Goal | Example Query |
| :--- | :--- |
| **Discovering Entry Points** | `"main initialization flow and startup sequence"` |
| **Tracking API & Interfaces** | `"Backend, TrafficManager, and Network interfaces"` |
| **Mapping Plugin Registration** | `"how do plugins register with the primary engine"` |
| **Following Data Lifecycles** | `"subnet lease lifecycle and propagation path"` |

---

## ✨ Features

*   **Multi-Language AST Parsers:** Built-in tree-sitter bindings for **Go (`.go`)** and **Python (`.py`)**.
*   **Local LLM Integration:** Built-in embedding clients for both **Ollama** and **LM Studio / OpenAI-compatible** endpoints (e.g., `text-embedding-nomic-embed-text-v1.5`).
*   **Context Token Guardrails:** 
    *   *Hard Node Cap:* Limits traversed context blocks to the top 5 most relevant semantic nodes (configurable).
    *   *Depth-1 call walks:* Mitigates Go call-chain fan-out bloat.
    *   *Code Truncation:* Automatically trims files/functions longer than 60 lines, keeping the structural header (first 35 lines) and returns (last 15 lines).
*   **Native MCP Server:** StdIO JSON-RPC transport tool wrapper to integrate directly with AI-assisted editors.

---

## 🛠️ Installation & Setup

### 1. Build from Source
Ensure you have Go installed on your system. Clone the repository and compile the binary:
```bash
# Compile the localgraph binary
go build -o localgraph cmd/localgraph/main.go
```

If you wish to make the binary available globally across your shell sessions, install it on your Go bin path:
```bash
go install cmd/localgraph/main.go
```

### 2. Configure LM Studio / Ollama
Ensure you have your local embedding model loaded and serving requests.
1. **Ollama:** Load your embedding model (e.g. `nomic-embed-text`).
2. **LM Studio:** Under the **Local Server** panel, select your embedding model (e.g., `text-embedding-nomic-embed-text-v1.5`) in the dropdown to load it into RAM/GPU memory.

---

## 🚀 Quickstart

### 1. Initialize Configuration
Navigate to the root of the codebase repository you want to index, and initialize configuration:
```bash
# If localgraph is in your PATH
localgraph init

# Or run using path to compiled binary
/path/to/localgraph init
```

This generates a local configuration file at `.localgraph/config.json`. Open and verify your API endpoints and model identifier:
```json
{
  "provider": "lmstudio",
  "url": "http://localhost:1234",
  "model": "text-embedding-nomic-embed-text-v1.5",
  "max_context_nodes": 5
}
```

### 2. Build the Codebase Index
Scan the files, build the AST relationship graph, generate embeddings, and save to SQLite (`.localgraph/index.db`):
```bash
localgraph index
```

### 3. Query the Graph (CLI Mode)
Query the index semantically directly from your terminal:
```bash
localgraph query "basic authentication implementation details"
```

---

## 🔌 IDE Integration (MCP Setup)

To allow AI coding assistants in your editor to query the code graph automatically, register `localgraph` as an MCP server.

### 1. OpenCode Integration
Use the OpenCode CLI configuration wizard:
```bash
opencode mcp add
```
Or manually edit your configuration file (usually `~/.config/opencode/opencode.json`):
```json
{
  "mcp": {
    "localgraph": {
      "type": "local",
      "command": "/path/to/localgraph/localgraph",
      "args": ["mcp"],
      "enabled": true
    }
  }
}
```

Verify connection status:
```bash
opencode mcp list
```

### 2. Cursor IDE Integration
1. Go to **Settings** -> **Features** -> **MCP**.
2. Click **+ Add New MCP Server**.
3. Set the fields:
   * **Name:** `localgraph`
   * **Type:** `command`
   * **Command:** `/path/to/localgraph/localgraph mcp`
4. Click **Save**.

### 3. Claude Desktop Integration
Add the server definition to `~/Library/Application Support/Claude/claude_desktop_config.json`:
```json
{
  "mcpServers": {
    "localgraph": {
      "command": "/path/to/localgraph/localgraph",
      "args": ["mcp"]
    }
  }
}
```

---

## 💡 Best Practices for Effective Use

1.  **Keep the Index Fresh:** Run `localgraph index` after checking out new branches, pulling major updates, or renaming large functions. The indexer uses incremental hashing so subsequent runs will complete in under 2 seconds.
2.  **Excluding Noise (.gitignore):** The scanner respects your `.gitignore` rules. Keep compiled folders, dependency lockfiles, and third-party vendor directories (e.g. `node_modules/`, `vendor/`, `.venv/`) ignored to keep the SQLite database fast and small.
3.  **Tuning the Token Budget:** If you are using a smaller local model or notice slow response times in your editor, reduce the `"max_context_nodes"` setting in `.localgraph/config.json` to `3` or `4` to retrieve even smaller context blocks.
4.  **Use Specific Query Terms:** When calling the search tool via your AI editor, instruct the prompt to search for specific structs or interfaces (e.g. *"Use localgraph to search for how Backend is set up"*), rather than asking extremely broad commands which fetch broader graphs.

---

## 🧪 Built With

This project was designed, built, and optimized in partnership with **Antigravity CLI** — a powerful agentic AI coding assistant designed by the Google DeepMind team.
