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

	if len(os.Args) < 2 {
		log.Fatal("Usage: check_diagnostics <experiment-id>")
	}
	experimentID := os.Args[1]

	client := eppo.NewClient(apiKey)

	// Get experiment details
	fmt.Printf("Checking experiment: %s\n\n", experimentID)
	exp, err := client.Experiments.Get(context.Background(), experimentID, nil)
	if err != nil {
		log.Fatalf("Failed to get experiment: %v", err)
	}

	expKey := "N/A"
	if exp.ExperimentKey != nil {
		expKey = *exp.ExperimentKey
	}
	fmt.Printf("Name: %s\n", exp.Name)
	fmt.Printf("Key: %s\n\n", expKey)

	// Get diagnostics
	diagnostics, err := client.Experiments.GetDiagnostics(context.Background(), experimentID)
	if err != nil {
		log.Fatalf("Failed to get diagnostics: %v", err)
	}

	// Count by status
	statusCounts := make(map[string]int)
	for _, d := range diagnostics {
		statusCounts[string(d.Status)]++
	}

	fmt.Println("Diagnostic Summary:")
	for status, count := range statusCounts {
		fmt.Printf("  %s: %d\n", status, count)
	}

	// Show failures and warnings
	fmt.Println("\nIssues:")
	hasIssues := false
	for _, d := range diagnostics {
		if d.Status == "FAIL" || d.Status == "WARN" {
			hasIssues = true
			errorMsg := "N/A"
			if d.Error != nil {
				errorMsg = *d.Error
			}
			fmt.Printf("  [%s] %s: %s\n", d.Status, d.Name, errorMsg)
		}
	}
	if !hasIssues {
		fmt.Println("  No issues found!")
	}
}
