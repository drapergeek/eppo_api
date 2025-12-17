# Eppo Go API Library

A type-safe Go client library for the [Eppo](https://www.geteppo.com/) REST API, focused on experiments and feature flags for CLI and TUI developer tooling.

## Features

- **Type-safe**: Generated from OpenAPI spec with full IDE autocomplete
- **Focused API**: High-level wrapper optimized for experiments and feature flags
- **Lightweight**: No external runtime dependencies (standard library only)
- **Developer-friendly**: Idiomatic Go with functional options pattern
- **Well-tested**: Comprehensive unit tests with mock HTTP responses

## Installation

```bash
go get github.com/drapergeek/eppo_api
```

### Importing in Your Code

```go
import "github.com/drapergeek/eppo_api/eppo"
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/drapergeek/eppo_api/eppo"
)

func main() {
    // Create client with API key
    client := eppo.NewClient("your-api-key")

    // List experiments
    experiments, err := client.Experiments.List(context.Background(), nil)
    if err != nil {
        log.Fatal(err)
    }

    for _, exp := range experiments {
        expKey := "N/A"
        if exp.ExperimentKey != nil {
            expKey = *exp.ExperimentKey
        }
        fmt.Printf("%s: %s\n", expKey, exp.Name)
    }
}
```

## Authentication

Get your API key from the Eppo admin console: **Admin > API Keys**

> **Note**: API keys are different from SDK keys (used for feature flag SDKs in production applications).

Pass your API key when creating the client:

```go
client := eppo.NewClient("your-api-key")
```

Or use the `EPPO_API_KEY` environment variable (recommended):

```go
apiKey := os.Getenv("EPPO_API_KEY")
client := eppo.NewClient(apiKey)
```

## Usage

### Client Configuration

```go
// Simple initialization
client := eppo.NewClient("your-api-key")

// With custom options
client := eppo.NewClient("your-api-key",
    eppo.WithBaseURL("https://eppo.cloud/api/v1"),
    eppo.WithTimeout(30 * time.Second),
    eppo.WithHTTPClient(customHTTPClient),
)
```

### Experiments

```go
// List all experiments
experiments, err := client.Experiments.List(ctx, nil)

// List with filters
experiments, err := client.Experiments.List(ctx, &eppo.ListExperimentsOptions{
    ExperimentKey: eppo.String("checkout-flow-v2"),
    TagNames:      []string{"production"},
    Type:          eppo.String("experiments"),
    Limit:         eppo.Int(50),
})

// Get experiment details
exp, err := client.Experiments.Get(ctx, experimentID, &eppo.GetExperimentOptions{
    WithCalculatedMetrics: true,
})

// Check diagnostics
diagnostics, err := client.Experiments.GetDiagnostics(ctx, experimentID)

// Count failures
failCount := 0
for _, d := range diagnostics {
    if d.Status == "FAIL" {
        failCount++
    }
}
```

### Feature Flags

```go
// List all flags
flags, err := client.FeatureFlags.List(ctx, &eppo.ListFlagsOptions{
    Query:                      eppo.String("checkout"),
    IncludeDetailedAllocations: true,
})

// Get specific flag
flag, err := client.FeatureFlags.Get(ctx, flagID, nil)

// Get environment-specific config
env, err := client.FeatureFlags.GetEnvironment(ctx, flagID, environmentID)

// Enable flag in environment
err = client.FeatureFlags.UpdateStatus(ctx, flagID, environmentID, true)

// Disable flag in environment
err = client.FeatureFlags.UpdateStatus(ctx, flagID, environmentID, false)
```

### Environments

```go
// List all environments
envs, err := client.Environments.List(ctx)

// Get specific environment
env, err := client.Environments.Get(ctx, environmentID)

// Find production environment
prodEnv, err := client.Environments.GetProduction(ctx)
```

### Error Handling

The library provides structured errors for better error handling:

```go
exp, err := client.Experiments.Get(ctx, id, nil)
if err != nil {
    var eppoErr *eppo.Error
    if errors.As(err, &eppoErr) {
        if eppoErr.Is403() {
            // Authentication error
            log.Fatal("Invalid API key or insufficient permissions")
        }
        if eppoErr.Is404() {
            // Not found
            log.Fatal("Experiment not found")
        }
        if eppoErr.Is500() {
            // Server error
            log.Printf("Server error: %s (request ID: %s)", eppoErr.Message, eppoErr.RequestID)
        }
    }
    return err
}
```

## Examples

See the [`examples/`](examples/) directory for complete working examples:

- [`list_experiments/`](examples/list_experiments/) - List and filter experiments
- [`check_diagnostics/`](examples/check_diagnostics/) - Check experiment health
- [`manage_flags/`](examples/manage_flags/) - List feature flags with status
- [`toggle_environment/`](examples/toggle_environment/) - Enable/disable flags

Run examples with:

```bash
export EPPO_API_KEY="your-api-key"
go run examples/list_experiments/main.go
```

## Development

### Prerequisites

- Go 1.21 or later
- Make (optional, for convenience)

### Building

```bash
go build ./...
```

### Testing

```bash
make test
```

Or:

```bash
go test -v ./...
```

### Regenerating Client

If the OpenAPI spec (`eppo-api-swagger.json`) is updated:

```bash
make generate
```

Or:

```bash
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen \
    -config oapi-codegen.yaml \
    eppo-api-swagger.json
```

## Project Structure

```
eppo_api/
├── eppo/                          # Public API
│   ├── client.go                  # Main client
│   ├── experiments.go             # Experiments service
│   ├── flags.go                   # Feature flags service
│   ├── environments.go            # Environments service
│   ├── errors.go                  # Error handling
│   └── options.go                 # Client options
├── internal/generated/            # Generated code (internal)
│   └── client.gen.go              # Generated HTTP client
├── examples/                      # Usage examples
└── README.md                      # This file
```

## Extending

This library is generated from the Eppo OpenAPI specification. To add new functionality:

1. Ensure the endpoint exists in `eppo-api-swagger.json`
2. Run `make generate` to regenerate the base client
3. Add high-level wrapper methods in the appropriate service file (`eppo/experiments.go`, `eppo/flags.go`, etc.)
4. Add tests with mock HTTP responses
5. Update examples if needed

## License

MIT

## Support

For Eppo API documentation, see: https://docs.geteppo.com/
