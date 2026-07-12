# LocalGraph: Implementation Plan & Tasks

This document contains a phase-by-phase implementation plan tailored for **Test-Driven Development (TDD)**. Each task specifies a testing goal that must be completed before writing the production implementation.

---

## Phase 1: Environment Setup & CLI Scaffold
*Goal:* Scaffold the project directory, define packages, and setup a testing framework.

* [x] **Task 1.1: Setup Project & Test Harness**
  * *Test:* Write a placeholder unit test (e.g., `test_placeholder`) that always passes using the testing framework (e.g., `pytest` for Python or `go test` for Go).
  * *Code:* Initialize the python poetry environment or `go mod init`. Configure tests workspace.
* [x] **Task 1.2: CLI Command Scaffolding**
  * *Test:* Assert that calling the CLI command with `--help` or version flags exits with code `0` and prints correct text.
  * *Code:* Scaffold CLI argument parser (e.g., using `argparse` or `click` in Python, or `cobra` in Go).

---

## Phase 2: Directory Scanner (TDD)
*Goal:* Walk directories and filter target source files while ignoring `.gitignore` paths.

* [x] **Task 2.1: Write Mock Filesystem Fixtures**
  * *Action:* Create a test fixture directory containing some mock code files, a `.gitignore` file, and an excluded folder (e.g., `.venv/` or `node_modules/`).
* [x] **Task 2.2: Implement Filtered Walking**
  * *Test:* Test that the scanner finds all target python/go files but ignores any path mentioned in `.gitignore` or standard blocklists.
  * *Code:* Write the directory scanner utilizing path filters.

---

## Phase 3: AST Parser (TDD)
*Goal:* Parse files into code nodes and basic define/import edges.

* [x] **Task 3.1: Write Code Snippet Fixtures**
  * *Action:* Create a mock file with explicit class declarations, function definitions, docstrings, imports, and calls (e.g., `class Foo: def bar(self): baz()`).
* [x] **Task 3.2: Module Definition Parser**
  * *Test:* Assert that parsing the mock file returns correct node types (e.g., class `Foo` start/end lines, function `bar` docstring).
  * *Code:* Integrate Tree-sitter and write code extraction logic for classes and functions.
* [x] **Task 3.3: Relationship Extractor**
  * *Test:* Assert that imports and explicit internal function/method calls are parsed as directed edges.
  * *Code:* Write the import/call parser traversal.

---

## Phase 4: Database Storage & Incremental Sync (TDD)
*Goal:* Manage database migrations and implement incremental code hashing.

* [x] **Task 4.1: SQLite Migrations**
  * *Test:* Verify database initialization creates correct tables (`nodes`, `edges`) and indexes.
  * *Code:* Build SQLite Database Manager class and schema script.
* [x] **Task 4.2: CRUD Operations**
  * *Test:* Test inserting a mock list of nodes/edges and asserting they are queryable.
  * *Code:* Write DB insertion routines.
* [x] **Task 4.3: Hash-based Incremental Updates**
  * *Test:* Verify that indexing a repository twice without modifying files skips all AST parsing (hits cache). Verify that modifying a single file only updates its specific nodes/edges in SQLite.
  * *Code:* Implement file hashing (MD5/SHA256) checks before parsing.

---

## Phase 5: Local Embeddings & Semantic Search (TDD)
*Goal:* Embed code blocks locally and verify vector matching.

* [x] **Task 5.1: Local Embedding Client Setup**
  * *Test:* Test that passing a string returns a valid float vector of dimension $N$ (e.g., 384 for MiniLM).
  * *Code:* Add a wrapper to execute local embeddings (via ONNX runtime or Ollama).
* [x] **Task 5.2: SQLite Vector Queries**
  * *Test:* Insert three nodes with varying descriptions. Run a search query and verify that the closest semantic node is ranked first.
  * *Code:* Implement local vector similarity search logic.

---

## Phase 6: Hybrid Search Query Engine (TDD)
*Goal:* Combine semantic matching with relational graph traversal.

* [x] **Task 6.1: Relational Graph Traversal (DFS/BFS)**
  * *Test:* Build a mock SQLite graph: Node A calls Node B, which calls Node C. Query Node A and assert that path retrieval returns [A, B, C].
  * *Code:* Write the graph traversal algorithm in SQL or python.
* [x] **Task 6.2: Hybrid Query Handler**
  * *Test:* Test that a natural language query returns a compiled markdown prompt containing both semantic hits and their structural dependencies.
  * *Code:* Implement the final unified Query Engine class.

---

## Phase 7: Model Context Protocol (MCP) Server (TDD)
*Goal:* Expose the query engine as a standard MCP tool.

* [ ] **Task 7.1: Protocol Handler Validation**
  * *Test:* Mock a JSON-RPC request over standard input: `tools/list` and `tools/call`. Verify it returns correct tool definitions and outputs.
  * *Code:* Implement the Model Context Protocol stdio transport server.
