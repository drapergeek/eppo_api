package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jasondraper/eppo_api/eppo"
)

func main() {
	apiKey := os.Getenv("EPPO_API_KEY")
	if apiKey == "" {
		log.Fatal("EPPO_API_KEY environment variable is required")
	}

	client := eppo.NewClient(apiKey)

	// List all feature flags
	fmt.Println("Listing all feature flags...")
	flags, err := client.FeatureFlags.List(context.Background(), &eppo.ListFlagsOptions{
		IncludeDetailedAllocations: true,
	})
	if err != nil {
		log.Fatalf("Failed to list flags: %v", err)
	}

	fmt.Printf("Found %d feature flags:\n\n", len(flags))
	for i, flag := range flags {
		if i >= 10 {
			fmt.Printf("\n... and %d more flags\n", len(flags)-10)
			break
		}
		fmt.Printf("- %s (%s, id: %.0f)\n", flag.Name, flag.Key, flag.Id)

		// Show environment status
		if flag.Environments != nil {
			for _, env := range *flag.Environments {
				status := "disabled"
				if env.Active {
					status = "enabled"
				}
				fmt.Printf("  [%s]: %s\n", env.Name, status)
			}
		}
		fmt.Println()
	}
}
