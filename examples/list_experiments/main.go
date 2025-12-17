package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jasondraper/eppo_api/eppo"
)

func main() {
	// Get API key from environment
	apiKey := os.Getenv("EPPO_API_KEY")
	if apiKey == "" {
		log.Fatal("EPPO_API_KEY environment variable is required")
	}

	// Create client
	client := eppo.NewClient(apiKey)

	// List all experiments
	fmt.Println("Listing all experiments...")
	experiments, err := client.Experiments.List(context.Background(), nil)
	if err != nil {
		log.Fatalf("Failed to list experiments: %v", err)
	}

	fmt.Printf("Found %d experiments:\n\n", len(experiments))
	for _, exp := range experiments {
		expKey := "N/A"
		if exp.ExperimentKey != nil {
			expKey = *exp.ExperimentKey
		}
		fmt.Printf("- %s (key: %s, id: %.0f)\n", exp.Name, expKey, exp.Id)
	}

	// List with filters
	fmt.Println("\nListing experiments with tag 'production'...")
	filtered, err := client.Experiments.List(context.Background(), &eppo.ListExperimentsOptions{
		TagNames: []string{"production"},
	})
	if err != nil {
		log.Fatalf("Failed to list filtered experiments: %v", err)
	}

	fmt.Printf("Found %d production experiments\n", len(filtered))
}
