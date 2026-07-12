# LocalGraph: Evaluation & Retrieval Metrics

This document outlines the strategy and metrics for measuring the effectiveness of **LocalGraph (GraphRAG)** compared to **Standard Vector RAG**.

---

## 1. Core Evaluation Metrics

To understand if the graph traversal is providing better context to the LLM, we measure three key metrics:

### 1.1 Retrieval Recall (Hit Rate)
* **Definition:** The percentage of required "ground truth" code symbols that exist in the compiled prompt context.
* **Why it matters:** If the LLM needs to know about `HTTPBasicAuth.__call__` to answer a question, but the search engine only returns `HTTPBasicAuth` class definition, the Recall is $50\%$. We want Recall to be as close to $100\%$ as possible.

### 1.2 Context Precision (Noise Ratio)
* **Definition:** The ratio of relevant code blocks retrieved to the total number of retrieved blocks.
* **Why it matters:** If we dump 50 functions in the context but only 3 are relevant, the Precision is extremely low ($6\%$). Low precision bloats the context window, increases token costs, and confuses the model.

### 1.3 Faithfulness (LLM-as-a-Judge)
* **Definition:** Using a larger reasoning LLM to grade the final answer on a scale of 1-5 for factual correctness based on the codebase.

---

## 2. Experimental Setup (With vs. Without Graph)

We compare two configurations using a **Golden Dataset** (a curated set of queries and expected ground-truth functions):

```
                        [ User Query ]
                              |
              +---------------+---------------+
              |                               |
              v                               v
      [ Standard RAG ]                  [ GraphRAG ]
      - Top 5 Vector matches            - Top 1 Vector match
      - No graph walk                   - BFS graph walk (depth 2)
              |                               |
              +---------------+---------------+
                              |
                              v
                   [ Compare Retrieval ]
                   - Were all expected functions found?
                   - Total prompt tokens consumed.
```

---

## 3. How to Run the Benchmark

We can run the Go test suite or a helper script that runs queries against both modes.

### Step 1: Define the Evaluation Dataset (`eval_set.json`)
We create a JSON file mapping representative queries to the exact expected function/class IDs:

```json
[
  {
    "query": "How is basic authentication implemented?",
    "expected_symbols": [
      "src/requests/auth.py::HTTPBasicAuth",
      "src/requests/auth.py::HTTPBasicAuth::__call__",
      "src/requests/auth.py::HTTPBasicAuth::__init__"
    ]
  },
  {
    "query": "Where is the main Session client configured?",
    "expected_symbols": [
      "src/requests/sessions.py::Session",
      "src/requests/sessions.py::Session::__init__",
      "src/requests/sessions.py::Session::send"
    ]
  }
]
```

### Step 2: Running the Evaluation Script
The evaluation runner:
1. Loads the database.
2. Emits the query embedding.
3. Performs search **Without Graph** (pulls top 5 vector matches). Checks if expected symbols are in the list.
4. Performs search **With Graph** (pulls top 1 match, expands graph to depth 2). Checks if expected symbols are in the list.
5. Prints the **Comparison Table** showing Recall and Token counts for both methods.
