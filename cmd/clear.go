package cmd

import (
	"context"
	"fmt"

	"semantic-search-cli/internal/store"

	"github.com/spf13/cobra"
)

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear all indexed documents from the collection",
	Long:  `Delete the entire Qdrant collection, removing all indexed documents and their embeddings.`,
	RunE:  runClear,
}

func init() {
	rootCmd.AddCommand(clearCmd)
	clearCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")
}

func runClear(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	force, _ := cmd.Flags().GetBool("force")
	qdrantURL, _ := cmd.Flags().GetString("qdrant-url")
	collection, _ := cmd.Flags().GetString("collection")

	if !force {
		fmt.Printf("⚠️  This will delete all documents in collection '%s'. Continue? [y/N]: ", collection)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	vectorStore, err := store.NewQdrantStore(ctx, qdrantURL, collection)
	if err != nil {
		return fmt.Errorf("failed to connect to Qdrant: %w", err)
	}
	defer vectorStore.Close()

	if err := vectorStore.DeleteCollection(ctx); err != nil {
		return fmt.Errorf("failed to delete collection: %w", err)
	}

	fmt.Printf("✅ Collection '%s' deleted successfully.\n", collection)
	return nil
}
