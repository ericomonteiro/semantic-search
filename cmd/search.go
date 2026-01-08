package cmd

import (
	"context"
	"fmt"
	"strings"

	"semantic-search-cli/internal/embedder"
	"semantic-search-cli/internal/store"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for documents semantically",
	Long:  `Perform a semantic search over indexed documents using natural language queries.`,
	RunE:  runSearch,
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringP("query", "q", "", "Search query (required)")
	searchCmd.Flags().IntP("top", "t", 3, "Number of results to return")
	searchCmd.MarkFlagRequired("query")
}

func runSearch(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	query, _ := cmd.Flags().GetString("query")
	top, _ := cmd.Flags().GetInt("top")
	qdrantURL, _ := cmd.Flags().GetString("qdrant-url")
	ollamaURL, _ := cmd.Flags().GetString("ollama-url")
	collection, _ := cmd.Flags().GetString("collection")
	model, _ := cmd.Flags().GetString("model")

	fmt.Printf("🔍 Searching for: \"%s\"\n\n", query)

	emb, err := embedder.NewOllamaEmbedder(ollamaURL, model)
	if err != nil {
		return fmt.Errorf("failed to create embedder: %w", err)
	}

	queryVector, err := emb.Embed(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to embed query: %w", err)
	}

	vectorStore, err := store.NewQdrantStore(ctx, qdrantURL, collection)
	if err != nil {
		return fmt.Errorf("failed to connect to Qdrant: %w", err)
	}
	defer vectorStore.Close()

	results, err := vectorStore.Search(ctx, queryVector, top)
	if err != nil {
		return fmt.Errorf("failed to search: %w", err)
	}

	if len(results) == 0 {
		fmt.Println("No results found. Make sure you have indexed some documents first.")
		return nil
	}

	fmt.Printf("📊 Top %d Results:\n", len(results))
	fmt.Println(strings.Repeat("─", 60))

	for i, result := range results {
		source := result.Payload["source"].(string)
		text := result.Payload["text"].(string)
		chunkIndex := int(result.Payload["chunk_index"].(float64))

		fmt.Printf("\n🏆 Result #%d (Score: %.4f)\n", i+1, result.Score)
		fmt.Printf("📁 Source: %s (chunk %d)\n", source, chunkIndex)
		fmt.Println(strings.Repeat("─", 40))

		displayText := text
		if len(displayText) > 500 {
			displayText = displayText[:500] + "..."
		}
		fmt.Printf("%s\n", displayText)
		fmt.Println(strings.Repeat("─", 60))
	}

	return nil
}
