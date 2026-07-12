# LocalGraph: System Architecture

This document describes the technical architecture and component design of **LocalGraph**, a local-first codebase GraphRAG engine.

---

## 1. System Overview

LocalGraph parses source code files, indexes their structural relationships (AST), generates semantic vector embeddings, and stores everything in a local SQLite database. It exposes a unified query engine via CLI and the Model Context Protocol (MCP).

```
                                  +-----------------------+
                                  |    Target Codebase    |
                                  +-----------+-----------+
                                              |
                                              v
                                  +-----------+-----------+
                                  |   Directory Scanner   |
                                  +-----------+-----------+
                                              |
                                              v
                                  +-----------+-----------+
                                  |    AST Parser (TS)    |
                                  +-----------+-----------+
                                              |
                                              v
                                  +-----------+-----------+
                                  |    Graph Compiler     |
                                  +-----------+-----------+
                                              |
                                              v
                                  +-----------+-----------+
                                  |   Database Manager    | <---> [ SQLite DB ]
                                  +-----------+-----------+
                                              ^
                                              |
                                  +-----------+-----------+
                                  |   Vector Embedder     | <---> [ Local ONNX / Ollama ]
                                  +-----------+-----------+
                                              ^
                                              |
                                  +-----------+-----------+
                                  |    Query Engine       |
                                  +-----------+-----------+
                                        ^           ^
                                        |           |
                                    [ CLI ]     [ MCP Server ]
```

---

## 2. Core Components

### 2.1 Directory Scanner
* **Role:** Recursively walks the target codebase directory to find source files.
* **Logic:** Respects `.gitignore` rules and ignores common directories (e.g., `.git`, `node_modules`, `venv`, `__pycache__`).
* **Output:** A stream of absolute file paths to be parsed.

### 2.2 AST Parser (Tree-sitter)
* **Role:** Parses raw source code files into Abstract Syntax Trees (AST).
* **Logic:** Language-agnostic wrapper using Tree-sitter grammars. Extracts structural definitions (classes, functions, methods, imports, calls).
* **Output:** Normalized JSON objects representing Code Nodes and relational Edges.

### 2.3 Graph Compiler
* **Role:** Compiles AST output into a coherent directed graph.
* **Logic:** Matches calls and imports to resolve dependencies between separate files.
* **Output:** Combined list of Nodes and Edges ready to be saved.

### 2.4 Vector Embedder
* **Role:** Vectorizes code snippets (classes/functions) for semantic search.
* **Logic:** Runs a local embedding pipeline using `onnxruntime` and `all-MiniLM-L6-v2` (384-dimensions) or connects to a local Ollama instance.
* **Output:** Float array representing code snippet embeddings.

### 2.5 Database Manager
* **Role:** Manages the local SQLite database (`.localgraph/index.db`).
* **Logic:** Creates tables, runs transactions to insert/update nodes, implements incremental sync (comparing file hashes to skip unchanged files).

### 2.6 Query Engine
* **Role:** Executes hybrid search (Vector + Graph) queries.
* **Logic:**
  1. Searches the database for vector matches against the user prompt.
  2. Traverses the relational graph starting from the top vector matches to depth $D=2$.
  3. Returns a structured Markdown prompt containing the code blocks and their structural relationships.

---

## 3. Database Schema

We use SQLite for relational and vector metadata storage.

```sql
-- Nodes table (Code entities)
CREATE TABLE nodes (
    id TEXT PRIMARY KEY,          -- Unique ID (e.g. "relative/path.py::func_name")
    name TEXT NOT NULL,           -- Symbol name
    type TEXT NOT NULL,           -- 'module', 'class', 'function', 'method'
    file_path TEXT NOT NULL,      -- Relative file path
    start_line INTEGER NOT NULL,  -- Start line in source (1-indexed)
    end_line INTEGER NOT NULL,    -- End line in source (1-indexed)
    source_code TEXT NOT NULL,    -- Raw code contents
    docstring TEXT,               -- Comments/docstrings
    hash TEXT NOT NULL            -- MD5 hash of code block for incremental checking
);

-- Edges table (Relational dependencies)
CREATE TABLE edges (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_node_id TEXT NOT NULL,
    target_node_id TEXT NOT NULL,
    relationship_type TEXT NOT NULL, -- 'IMPORTS', 'CALLS', 'INHERITS', 'DEFINES'
    FOREIGN KEY(source_node_id) REFERENCES nodes(id) ON DELETE CASCADE,
    FOREIGN KEY(target_node_id) REFERENCES nodes(id) ON DELETE CASCADE
);
```
