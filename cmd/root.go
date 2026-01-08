package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "semantic-search",
	Short: "A semantic search CLI tool for local documents",
	Long: `Semantic Search CLI is a tool that allows you to perform 
semantic searches over local text files using vector embeddings.

It supports .txt, .pdf, .docx, and .md files and uses Ollama 
for embedding generation and Qdrant for vector storage.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringP("docs-dir", "d", "./docs", "Directory containing documents to index")
	rootCmd.PersistentFlags().String("qdrant-url", "localhost:6334", "Qdrant gRPC address")
	rootCmd.PersistentFlags().String("ollama-url", "http://localhost:11434", "Ollama API address")
	rootCmd.PersistentFlags().String("collection", "documents", "Qdrant collection name")
	rootCmd.PersistentFlags().String("model", "mxbai-embed-large", "Ollama embedding model")
}
