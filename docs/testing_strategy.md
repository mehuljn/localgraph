# LocalGraph: Testing & TDD Strategy

This document outlines the **Test-Driven Development (TDD)** guidelines and test suite configuration for LocalGraph.

---

## 1. The TDD Cycle

We follow the standard TDD cycle for all components:

```
      +-----------------------------------------+
      |  1. RED: Write a failing unit test       |
      +--------------------+--------------------+
                           |
                           v
      +--------------------+--------------------+
      |  2. GREEN: Write minimum implementation |
      +--------------------+--------------------+
                           |
                           v
      +--------------------+--------------------+
      |  3. REFACTOR: Clean up code & structure  |
      +-----------------------------------------+
```

1. **RED:** Write a test asserting a specific output (e.g., `test_parser_extracts_function_name`). Run the test and ensure it fails.
2. **GREEN:** Write the minimal implementation required to pass the test. Do not optimize or generalize yet.
3. **REFACTOR:** Improve code quality, split large functions, optimize performance, and run the test suite to ensure no regressions occur.

---

## 2. Directory Layout for Testing

The workspace test suite will be structured as follows:

```
localgraph/
│
├── docs/                      # Project documentation
│
├── localgraph/                # Production source code
│
└── tests/                     # Test Suite
    ├── fixtures/              # Codebase mock environments
    │   └── mock_project/      # Static test project to index
    │       ├── auth.py        # Mock authentication logic
    │       ├── database.py    # Mock database adapter
    │       └── utils.py       # Helper functions
    │
    └── unit/                  # Unit tests matching each module
        ├── test_scanner.py    # Tests directory scanning / filtering
        ├── test_parser.py     # Tests Tree-sitter node/edge extraction
        ├── test_database.py   # Tests SQLite tables and CRUD operations
        ├── test_embedder.py   # Tests local ONNX/Ollama vector embeddings
        └── test_query.py      # Tests Graph traversal and hybrid queries
```

---

## 3. Test Fixture Setup (The Mock Project)

To ensure tests run fast and repeatably, we index a controlled **mock project** instead of real external repos.

### `tests/fixtures/mock_project/utils.py`
```python
def format_string(text: str) -> str:
    """Format string for output."""
    return text.strip().lower()
```

### `tests/fixtures/mock_project/database.py`
```python
from utils import format_string

class DatabaseConnection:
    def __init__(self, dsn: str):
        self.dsn = format_string(dsn)

    def execute_query(self, sql: str) -> list:
        """Run SQL query."""
        return []
```

### `tests/fixtures/mock_project/auth.py`
```python
from database import DatabaseConnection

class AuthController:
    def __init__(self, db: DatabaseConnection):
        self.db = db

    def authenticate_user(self, user: str) -> bool:
        """Verify user credentials."""
        self.db.execute_query("SELECT * FROM users")
        return True
```

---

## 4. Running the Test Suite

We will run the tests automatically after every edit using:

* **For Python:**
  ```bash
  poetry run pytest
  ```
* **For Go:**
  ```bash
  go test ./...
  ```
