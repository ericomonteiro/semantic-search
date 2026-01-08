# 🔍 Semantic Search CLI

A powerful command-line tool for performing **semantic searches** over local documents using vector embeddings. Unlike traditional keyword search, this tool understands the **context** and **meaning** of your queries.

![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey)

## ✨ Features

- **🔎 Semantic Search** - Find documents by meaning, not just keywords
- **📄 Multi-format Support** - Index `.txt`, `.md`, `.pdf`, and `.docx` files
- **🏠 Local-First** - Runs entirely on your machine, no API keys needed
- **⚡ Fast & Concurrent** - Leverages Go's goroutines for parallel processing
- **🎯 Accurate Results** - Uses state-of-the-art embedding models via Ollama
- **📦 Easy Setup** - Docker Compose handles all infrastructure

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        SEMANTIC SEARCH CLI                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐  │
│   │  Files   │───▶│  Parser  │───▶│ Chunker  │───▶│ Embedder │  │
│   │.txt .pdf │    │ Extract  │    │ Split    │    │ Ollama   │  │
│   │.md .docx │    │ Text     │    │ Text     │    │ Vectors  │  │
│   └──────────┘    └──────────┘    └──────────┘    └────┬─────┘  │
│                                                        │        │
│                                                        ▼        │
│   ┌──────────┐    ┌──────────┐    ┌──────────────────────────┐  │
│   │  Search  │◀───│  Query   │◀───│        Qdrant            │  │
│   │ Results  │    │ Matching │    │    Vector Database       │  │
│   └──────────┘    └──────────┘    └──────────────────────────┘  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## 📋 Prerequisites

- **Go** 1.25 or higher
- **Docker** and Docker Compose
- **~8GB RAM** (for Ollama embedding model)

## 🚀 Quick Start

### 1. Clone and Setup

```bash
git clone https://github.com/yourusername/semantic-search-cli.git
cd semantic-search-cli
```

### 2. Start Infrastructure

```bash
docker-compose up -d
```

### 3. Pull the Embedding Model

```bash
docker exec -it ollama-engine ollama pull mxbai-embed-large
```

### 4. Build the CLI

```bash
go build -o semantic-search .
```

### 5. Add Your Documents

Place your documents in the `./docs` directory:

```
docs/
├── products/
│   ├── electronics/
│   │   └── laptop.txt
│   └── clothing/
│       └── jacket.txt
└── manuals/
    └── user-guide.pdf
```

### 6. Index Documents

```bash
./semantic-search index
```

Output:
```
🔍 Scanning directory: ./docs
📄 Found 25 files
📝 Extracting and chunking text...
✂️  Created 25 chunks
🤖 Connecting to Ollama...
🗄️  Connecting to Qdrant...
🔢 Generating embeddings and indexing...
   Progress: 25/25 chunks indexed
✅ Indexing complete! 25 chunks indexed in 4.2s
```

### 7. Search!

```bash
./semantic-search search --query "comfortable headphones for travel"
```

Output:
```
🔍 Searching for: "comfortable headphones for travel"

📊 Top 3 Results:
────────────────────────────────────────────────────────

🏆 Result #1 (Score: 0.8934)
📁 Source: docs/products/electronics/headphones-wnc-pro.txt (chunk 0)
────────────────────────────────────
Product: Wireless Noise-Canceling Headphones Pro
Premium wireless headphones with industry-leading active 
noise cancellation. Perfect for travel, work, or immersive 
music listening...
────────────────────────────────────────────────────────
```

## 📖 Commands

### `index` - Index Documents

```bash
./semantic-search index [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--chunk-size` | `-c` | 500 | Size of text chunks in characters |
| `--chunk-overlap` | `-o` | 50 | Overlap between chunks |
| `--workers` | `-w` | 4 | Concurrent workers for processing |

**Example:**
```bash
# Index with larger chunks (better for short documents)
./semantic-search index --chunk-size 1500 --chunk-overlap 0
```

### `search` - Semantic Search

```bash
./semantic-search search --query "your question" [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--query` | `-q` | *required* | Natural language search query |
| `--top` | `-t` | 3 | Number of results to return |

**Examples:**
```bash
# Basic search
./semantic-search search -q "waterproof jacket for hiking"

# Get more results
./semantic-search search -q "healthy organic food" --top 10
```

### `clear` - Clear Index

```bash
./semantic-search clear [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--force` | `-f` | false | Skip confirmation prompt |

**Example:**
```bash
# Clear and re-index
./semantic-search clear --force
./semantic-search index
```

### Global Flags

Available for all commands:

| Flag | Default | Description |
|------|---------|-------------|
| `--docs-dir`, `-d` | `./docs` | Documents directory |
| `--qdrant-url` | `localhost:6334` | Qdrant gRPC address |
| `--ollama-url` | `http://localhost:11434` | Ollama API address |
| `--collection` | `documents` | Qdrant collection name |
| `--model` | `mxbai-embed-large` | Embedding model |

## 📁 Project Structure

```
semantic-search-cli/
├── cmd/
│   ├── root.go          # CLI configuration & global flags
│   ├── index.go         # Index command
│   ├── search.go        # Search command
│   └── clear.go         # Clear command
├── internal/
│   ├── parser/
│   │   ├── crawler.go   # Directory scanning
│   │   ├── extractor.go # Text extraction (txt, pdf, docx)
│   │   └── chunker.go   # Text chunking with overlap
│   ├── embedder/
│   │   └── ollama.go    # Ollama API client
│   └── store/
│       └── qdrant.go    # Qdrant vector store client
├── docs/                # Your documents go here
├── docker-compose.yaml  # Qdrant + Ollama setup
├── main.go
├── go.mod
└── README.md
```

## 📄 Supported File Types

| Extension | Description | Parser |
|-----------|-------------|--------|
| `.txt` | Plain text | Direct read |
| `.md` | Markdown | Direct read |
| `.pdf` | PDF documents | `ledongthuc/pdf` |
| `.docx` | Word documents | `nguyenthenguyen/docx` |

## ⚙️ Configuration Tips

### Chunk Size Optimization

| Use Case | Chunk Size | Overlap |
|----------|------------|---------|
| Short documents (products, FAQs) | 1000-1500 | 0 |
| Medium documents (articles) | 500-800 | 50-100 |
| Long documents (manuals, books) | 400-600 | 100-150 |

### Using Different Models

```bash
# Use a different embedding model
./semantic-search index --model nomic-embed-text
./semantic-search search --model nomic-embed-text -q "your query"
```

## 🐳 Docker Services

| Service | Port | Description |
|---------|------|-------------|
| Qdrant | 6333 (HTTP), 6334 (gRPC) | Vector database |
| Ollama | 11434 | Embedding engine |

### Useful Docker Commands

```bash
# Check service status
docker-compose ps

# View logs
docker-compose logs -f ollama
docker-compose logs -f qdrant

# Restart services
docker-compose restart

# Stop everything
docker-compose down

# Stop and remove data
docker-compose down -v
```

## 🔧 Troubleshooting

### "Connection refused" errors

```bash
# Ensure containers are running
docker-compose ps

# Restart if needed
docker-compose restart
```

### "Model not found" errors

```bash
# Pull the embedding model
docker exec -it ollama-engine ollama pull mxbai-embed-large

# List available models
docker exec -it ollama-engine ollama list
```

### Slow indexing

- Use larger chunk sizes for fewer API calls
- Increase workers: `--workers 8`
- Ensure Ollama has enough RAM allocated in Docker

### Out of memory

- Reduce batch size in the code
- Allocate more memory to Docker
- Use a smaller embedding model

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.24+ |
| Vector Database | [Qdrant](https://qdrant.tech/) |
| Embedding Engine | [Ollama](https://ollama.ai/) |
| Embedding Model | mxbai-embed-large (1024 dimensions) |
| CLI Framework | [Cobra](https://github.com/spf13/cobra) |

## 📝 License

MIT License - feel free to use this project for any purpose.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
