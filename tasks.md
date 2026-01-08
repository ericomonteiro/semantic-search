# Go-Semantic-Search-CLI - Task Breakdown

## Phase 1: Infrastructure Setup
- [ ] **Task 1.1**: Create `docker-compose.yaml` with Qdrant service
  - Configure Qdrant container with persistent volume
  - Expose port 6333 (REST) and 6334 (gRPC)
- [ ] **Task 1.2**: Add Ollama service to `docker-compose.yaml`
  - Configure Ollama container
  - Expose port 11434
  - Pull `mxbai-embed-large` model
- [ ] **Task 1.3**: Verify infrastructure
  - Test Qdrant health endpoint
  - Test Ollama embedding generation

## Phase 2: Project Scaffolding
- [ ] **Task 2.1**: Initialize Go module
  - Run `go mod init`
  - Add dependencies: LangChainGo, Qdrant client, CLI library (cobra/urfave)
- [ ] **Task 2.2**: Define project structure
  ```
  /cmd           - CLI entry points
  /internal
    /parser      - File reading and chunking
    /embedder    - Ollama integration
    /store       - Qdrant integration
    /search      - Query and retrieval logic
  /docs          - Sample documents for testing
  ```

## Phase 3: Document Parser (FR1 & FR2)
- [ ] **Task 3.1**: Implement file crawler
  - Recursively scan `./docs` directory
  - Filter by supported extensions: `.txt`, `.pdf`, `.docx`, `.md`
- [ ] **Task 3.2**: Implement text extractors
  - `.txt` and `.md`: Direct read
  - `.pdf`: Use PDF parsing library
  - `.docx`: Use DOCX parsing library
- [ ] **Task 3.3**: Implement text chunker
  - Split text into ~500 character blocks
  - Handle overlap between chunks for context preservation
  - Preserve metadata (filename, chunk index)

## Phase 4: Embedding & Indexing (FR3 & FR4)
- [ ] **Task 4.1**: Implement Ollama client
  - Connect to Ollama API at `localhost:11434`
  - Generate embeddings using `mxbai-embed-large` model
- [ ] **Task 4.2**: Implement Qdrant client
  - Create/connect to collection
  - Define vector schema (dimension based on model output)
  - Store vectors with text metadata
- [ ] **Task 4.3**: Build indexing pipeline
  - Use Goroutines for concurrent file processing
  - Batch embedding requests for efficiency
  - Implement progress reporting

## Phase 5: Search & CLI (FR5 & FR6)
- [ ] **Task 5.1**: Implement semantic search
  - Convert query to embedding via Ollama
  - Query Qdrant with cosine similarity
  - Return top 3 results with scores
- [ ] **Task 5.2**: Build CLI interface
  - `index` command: Ingest documents from `./docs`
  - `search --query "..."` command: Perform semantic search
  - `--top N` flag: Configure number of results (default: 3)
- [ ] **Task 5.3**: Format terminal output
  - Display results with relevance score
  - Show source file and chunk preview
  - Use colors/formatting for readability

## Phase 6: Testing & Documentation
- [ ] **Task 6.1**: Add unit tests
  - Test chunking logic
  - Test embedding generation
  - Test search retrieval
- [ ] **Task 6.2**: Add integration tests
  - End-to-end indexing test
  - End-to-end search test
- [ ] **Task 6.3**: Write README.md
  - Installation instructions
  - Usage examples
  - Configuration options

---

## Dependencies
| Package | Purpose |
|---------|---------|
| `github.com/tmc/langchaingo` | LLM orchestration |
| `github.com/qdrant/go-client` | Qdrant vector DB client |
| `github.com/spf13/cobra` | CLI framework |
| `github.com/ledongthuc/pdf` | PDF parsing |
| `github.com/nguyenthenguyen/docx` | DOCX parsing |

## Commands Reference
```bash
# Start infrastructure
docker-compose up -d

# Index documents
./semantic-search index

# Search
./semantic-search search --query "how to deploy to s3"
./semantic-search search --query "authentication flow" --top 5
```
