package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"semantic-search-cli/internal/embedder"
	"semantic-search-cli/internal/parser"
	"semantic-search-cli/internal/store"

	"github.com/spf13/cobra"
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Index documents from the docs directory",
	Long:  `Crawl the docs directory, extract text, chunk it, generate embeddings, and store in Qdrant.`,
	RunE:  runIndex,
}

func init() {
	rootCmd.AddCommand(indexCmd)
	indexCmd.Flags().IntP("chunk-size", "c", 500, "Size of text chunks in characters")
	indexCmd.Flags().IntP("chunk-overlap", "o", 50, "Overlap between chunks in characters")
	indexCmd.Flags().IntP("workers", "w", 4, "Number of concurrent workers for processing")
}

func runIndex(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	startTime := time.Now()

	docsDir, _ := cmd.Flags().GetString("docs-dir")
	qdrantURL, _ := cmd.Flags().GetString("qdrant-url")
	ollamaURL, _ := cmd.Flags().GetString("ollama-url")
	collection, _ := cmd.Flags().GetString("collection")
	model, _ := cmd.Flags().GetString("model")
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	chunkOverlap, _ := cmd.Flags().GetInt("chunk-overlap")
	workers, _ := cmd.Flags().GetInt("workers")

	fmt.Printf("🔍 Scanning directory: %s\n", docsDir)

	files, err := parser.CrawlDirectory(docsDir)
	if err != nil {
		return fmt.Errorf("failed to crawl directory: %w", err)
	}
	fmt.Printf("📄 Found %d files\n", len(files))

	if len(files) == 0 {
		fmt.Println("⚠️  No supported files found. Supported extensions: .txt, .md, .pdf, .docx")
		return nil
	}

	fmt.Println("📝 Extracting and chunking text...")
	chunker := parser.NewChunker(chunkSize, chunkOverlap)
	allChunks, err := parser.ProcessFiles(files, chunker, workers)
	if err != nil {
		return fmt.Errorf("failed to process files: %w", err)
	}
	fmt.Printf("✂️  Created %d chunks\n", len(allChunks))

	fmt.Printf("🤖 Connecting to Ollama at %s...\n", ollamaURL)
	emb, err := embedder.NewOllamaEmbedder(ollamaURL, model)
	if err != nil {
		return fmt.Errorf("failed to create embedder: %w", err)
	}

	fmt.Printf("🗄️  Connecting to Qdrant at %s...\n", qdrantURL)
	vectorStore, err := store.NewQdrantStore(ctx, qdrantURL, collection)
	if err != nil {
		return fmt.Errorf("failed to connect to Qdrant: %w", err)
	}
	defer vectorStore.Close()

	fmt.Println("🔢 Generating embeddings and indexing...")
	indexed := 0
	batchSize := 10

	for i := 0; i < len(allChunks); i += batchSize {
		end := i + batchSize
		if end > len(allChunks) {
			end = len(allChunks)
		}
		batch := allChunks[i:end]

		texts := make([]string, len(batch))
		for j, chunk := range batch {
			texts[j] = chunk.Text
		}

		embeddings, err := emb.EmbedBatch(ctx, texts)
		if err != nil {
			log.Printf("Warning: failed to embed batch %d: %v", i/batchSize, err)
			continue
		}

		points := make([]store.Point, len(batch))
		for j, chunk := range batch {
			points[j] = store.Point{
				Vector: embeddings[j],
				Payload: map[string]interface{}{
					"text":        chunk.Text,
					"source":      chunk.Source,
					"chunk_index": chunk.Index,
				},
			}
		}

		if err := vectorStore.Upsert(ctx, points); err != nil {
			log.Printf("Warning: failed to upsert batch %d: %v", i/batchSize, err)
			continue
		}

		indexed += len(batch)
		fmt.Printf("\r   Progress: %d/%d chunks indexed", indexed, len(allChunks))
	}

	fmt.Printf("\n✅ Indexing complete! %d chunks indexed in %v\n", indexed, time.Since(startTime).Round(time.Millisecond))
	return nil
}
