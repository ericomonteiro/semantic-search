# Project: Go-Semantic-Search-CLI

## 1. Overview
The goal of this project is to build a Command Line Interface (CLI) tool in **Go** that allows users to perform semantic searches over local text files. Unlike traditional keyword search, this tool understands the **context** and **meaning** of the queries using Vector Embeddings.

## 2. Functional Requirements
- **FR1: Document Ingestion**: The system must read `.txt`, `.pdf`, `.docx`, and `.md` files from a specific local directory (e.g., `./docs`).
- **FR2: Text Chunking**: Large files must be split into smaller segments (chunks) to ensure embedding accuracy (e.g., 500-character blocks).
- **FR3: Embedding Generation**: The system must convert text chunks into numerical vectors using a local model via **Ollama** (e.g., `mxbai-embed-large`).
- **FR4: Vector Storage**: Generated vectors and their corresponding text (metadata) must be stored in a **Qdrant** collection.
- **FR5: Semantic Query**: The user must be able to input a natural language query via a CLI flag (e.g., `./search --query "how to deploy to s3"`).
- **FR6: Similarity Retrieval**: The system must return the top 3 most relevant text segments based on Cosine Similarity.

## 3. Non-Functional Requirements
- **Performance**: Leverage Go’s **Goroutines** to process and vectorize multiple files concurrently.
- **Local-First**: The entire stack must run locally using Docker (no external API keys required).
- **Scalability**: The system should be able to handle hundreds of documents with sub-second search latency.
- **Simplicity**: No complex Web UI required; output must be rendered clearly in the terminal.

## 4. Technical Stack
| Component | Technology                                        |
| :--- |:--------------------------------------------------|
| **Language** | Go (1.25+)                                        |
| **Vector Database** | Qdrant (Dockerized)                               |
| **Embedding Engine** | Ollama (Local LLM API)                            |
| **Orchestration** | [LangChainGo](https://github.com/tmc/langchaingo) |
| **Communication** | REST / gRPC                                       |

## 5. Development Milestones
1.  **Infrastructure**: Setup `docker-compose` with Qdrant and Ollama.
2.  **Parser**: Implement the file crawler and text splitter in Go.
3.  **Indexer**: Build the pipeline to generate embeddings and push them to Qdrant.
4.  **Searcher**: Build the CLI interface to accept queries and display the semantic matches.