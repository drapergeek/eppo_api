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

	if len(os.Args) < 4 {
		log.Fatal("Usage: toggle_environment <flag-id> <environment-id> <enable|disable>")
	}

	flagID := os.Args[1]
	envID := os.Args[2]
	action := os.Args[3]

	enabled := action == "enable"

	client := eppo.NewClient(apiKey)

	// Get current flag state
	flag, err := client.FeatureFlags.Get(context.Background(), flagID, nil)
	if err != nil {
		log.Fatalf("Failed to get flag: %v", err)
	}

	fmt.Printf("Flag: %s (%s)\n", flag.Name, flag.Key)

	// Update status
	err = client.FeatureFlags.UpdateStatus(context.Background(), flagID, envID, enabled)
	if err != nil {
		log.Fatalf("Failed to update flag status: %v", err)
	}

	status := "disabled"
	if enabled {
		status = "enabled"
	}

	fmt.Printf("Successfully %s flag in environment %s\n", status, envID)
}
