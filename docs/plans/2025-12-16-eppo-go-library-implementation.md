# Eppo Go API Library Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a type-safe Go client library for the Eppo REST API focused on experiments and feature flags for CLI/TUI tooling.

**Architecture:** Two-layer design with oapi-codegen generating the base HTTP client from OpenAPI spec (internal/generated/), wrapped by a high-level idiomatic API (eppo/) optimized for developer experience.

**Tech Stack:** Go 1.21+, oapi-codegen v2 for code generation, standard library only (no external runtime dependencies)

---

## Task 1: Initialize Go Module and Project Structure

**Files:**
- Create: `go.mod`
- Create: `tools.go`
- Create: `internal/generated/.gitkeep`
- Create: `eppo/.gitkeep`

**Step 1: Initialize Go module**

Run from worktree root:
```bash
cd .worktrees/implement-go-library
go mod init github.com/jasondraper/eppo_api
```

Expected output: `go: creating new go.mod: module github.com/jasondraper/eppo_api`

**Step 2: Create tools.go for build dependencies**

Create file `tools.go`:
```go
//go:build tools
// +build tools

// This file ensures build tool dependencies are tracked in go.mod
package tools

import (
	_ "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen"
)
```

**Step 3: Install oapi-codegen**

Run:
```bash
go get github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
go mod tidy
```

Expected: `go.mod` and `go.sum` updated with oapi-codegen dependencies

**Step 4: Create directory structure**

Run:
```bash
mkdir -p internal/generated
mkdir -p eppo
mkdir -p examples/list_experiments
mkdir -p examples/check_diagnostics
mkdir -p examples/manage_flags
mkdir -p examples/toggle_environment
```

Expected: Directory structure matches design doc

**Step 5: Create placeholder files to commit structure**

Run:
```bash
touch internal/generated/.gitkeep
touch eppo/.gitkeep
```

**Step 6: Commit project initialization**

Run:
```bash
git add go.mod go.sum tools.go internal/ eppo/ examples/
git commit -m "feat: initialize Go module and project structure

- Add go.mod with oapi-codegen dependency
- Create tools.go for build tool tracking
- Set up directory structure (internal/generated, eppo, examples)

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 2: Configure oapi-codegen and Generate Client

**Files:**
- Create: `oapi-codegen.yaml`
- Create: `Makefile`
- Generate: `internal/generated/client.gen.go`
- Generate: `internal/generated/types.gen.go`

**Step 1: Create oapi-codegen configuration file**

Create file `oapi-codegen.yaml`:
```yaml
package: generated
generate:
  models: true
  client: true
  embedded-spec: true
output: internal/generated/client.gen.go
output-options:
  skip-prune: true
```

**Step 2: Test code generation**

Run:
```bash
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -config oapi-codegen.yaml eppo-api-swagger.json
```

Expected: Files created in `internal/generated/`:
- `client.gen.go` (HTTP client)
- Types for all API models

**Step 3: Verify generated code compiles**

Run:
```bash
go build ./internal/generated/...
```

Expected: `Build successful` (no errors)

**Step 4: Create Makefile for common tasks**

Create file `Makefile`:
```makefile
.PHONY: generate test lint clean examples

# Generate client from OpenAPI spec
generate:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen \
		-config oapi-codegen.yaml \
		eppo-api-swagger.json

# Run tests
test:
	go test -v -race -coverprofile=coverage.txt ./...

# Run linter
lint:
	go vet ./...
	go fmt ./...

# Build all examples
examples:
	@echo "Building examples..."
	@for dir in examples/*/; do \
		echo "Building $$dir..."; \
		(cd $$dir && go build -o main .) || exit 1; \
	done

# Clean generated files and build artifacts
clean:
	rm -f coverage.txt coverage.html
	find examples -name "main" -type f -delete
```

**Step 5: Test Makefile generate target**

Run:
```bash
make clean
rm -rf internal/generated/*.go
make generate
```

Expected: Files regenerated successfully

**Step 6: Commit code generation setup**

Run:
```bash
git add oapi-codegen.yaml Makefile internal/generated/
git commit -m "feat: configure oapi-codegen and generate base client

- Add oapi-codegen.yaml configuration
- Generate HTTP client and types from OpenAPI spec
- Add Makefile for common tasks (generate, test, lint)

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 3: Build Core Client with Authentication

**Files:**
- Create: `eppo/client.go`
- Create: `eppo/options.go`
- Create: `eppo/client_test.go`

**Step 1: Write failing test for client initialization**

Create file `eppo/client_test.go`:
```go
package eppo

import (
	"testing"
)

func TestNewClient_RequiresAPIKey(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when API key is empty")
		}
	}()
	NewClient("")
}

func TestNewClient_WithAPIKey(t *testing.T) {
	client := NewClient("test-api-key")
	if client == nil {
		t.Fatal("Expected non-nil client")
	}
	if client.apiKey != "test-api-key" {
		t.Errorf("Expected API key 'test-api-key', got '%s'", client.apiKey)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./eppo -v`

Expected: FAIL with "undefined: NewClient"

**Step 3: Write minimal client implementation**

Create file `eppo/client.go`:
```go
package eppo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jasondraper/eppo_api/internal/generated"
)

const (
	defaultBaseURL = "https://eppo.cloud/api/v1"
	defaultTimeout = 30 * time.Second
)

// Client is the main entry point for the Eppo API
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	generated  *generated.ClientWithResponses

	// Service accessors
	Experiments  *ExperimentsService
	FeatureFlags *FeatureFlagsService
	Environments *EnvironmentsService
}

// NewClient creates a new Eppo API client with the given API key and optional configuration
func NewClient(apiKey string, opts ...ClientOption) *Client {
	if apiKey == "" {
		panic("API key is required")
	}

	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}

	// Apply options
	for _, opt := range opts {
		opt(c)
	}

	// Create generated client with auth
	generatedClient, err := generated.NewClientWithResponses(
		c.baseURL,
		generated.WithHTTPClient(c.httpClient),
		generated.WithRequestEditorFn(c.authMiddleware),
	)
	if err != nil {
		panic(fmt.Sprintf("failed to create generated client: %v", err))
	}
	c.generated = generatedClient

	// Initialize services
	c.Experiments = &ExperimentsService{client: c}
	c.FeatureFlags = &FeatureFlagsService{client: c}
	c.Environments = &EnvironmentsService{client: c}

	return c
}

// authMiddleware adds the X-Eppo-Token header to all requests
func (c *Client) authMiddleware(ctx context.Context, req *http.Request) error {
	req.Header.Set("X-Eppo-Token", c.apiKey)
	return nil
}
```

**Step 4: Create options.go for functional options**

Create file `eppo/options.go`:
```go
package eppo

import (
	"net/http"
	"time"
)

// ClientOption is a functional option for configuring the Client
type ClientOption func(*Client)

// WithBaseURL sets a custom base URL for the API
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithTimeout sets the HTTP client timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		if c.httpClient == nil {
			c.httpClient = &http.Client{}
		}
		c.httpClient.Timeout = timeout
	}
}
```

**Step 5: Add service placeholder types**

Add to `eppo/client.go`:
```go
// ExperimentsService handles experiment operations
type ExperimentsService struct {
	client *Client
}

// FeatureFlagsService handles feature flag operations
type FeatureFlagsService struct {
	client *Client
}

// EnvironmentsService handles environment operations
type EnvironmentsService struct {
	client *Client
}
```

**Step 6: Run tests to verify they pass**

Run: `go test ./eppo -v`

Expected: PASS (2 tests passing)

**Step 7: Commit core client**

Run:
```bash
git add eppo/client.go eppo/options.go eppo/client_test.go
git commit -m "feat: implement core client with authentication

- Add Client type with API key validation
- Implement authentication middleware (X-Eppo-Token header)
- Add functional options pattern (WithBaseURL, WithHTTPClient, WithTimeout)
- Create service placeholders (Experiments, FeatureFlags, Environments)
- Add unit tests for client initialization

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 4: Implement Error Handling

**Files:**
- Create: `eppo/errors.go`
- Create: `eppo/errors_test.go`

**Step 1: Write failing test for error handling**

Create file `eppo/errors_test.go`:
```go
package eppo

import (
	"errors"
	"testing"
)

func TestError_Error(t *testing.T) {
	err := &Error{
		StatusCode: 404,
		Message:    "Experiment not found",
		RequestID:  "req-123",
	}

	expected := "Eppo API error (404): Experiment not found [request_id: req-123]"
	if err.Error() != expected {
		t.Errorf("Expected '%s', got '%s'", expected, err.Error())
	}
}

func TestError_Is404(t *testing.T) {
	err := &Error{StatusCode: 404}
	if !err.Is404() {
		t.Error("Expected Is404() to return true")
	}

	err = &Error{StatusCode: 403}
	if err.Is404() {
		t.Error("Expected Is404() to return false for 403")
	}
}

func TestError_Is403(t *testing.T) {
	err := &Error{StatusCode: 403}
	if !err.Is403() {
		t.Error("Expected Is403() to return true")
	}
}

func TestError_As(t *testing.T) {
	err := &Error{StatusCode: 500, Message: "Internal error"}

	var eppoErr *Error
	if !errors.As(err, &eppoErr) {
		t.Error("Expected errors.As to work with Error type")
	}
	if eppoErr.StatusCode != 500 {
		t.Errorf("Expected status code 500, got %d", eppoErr.StatusCode)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./eppo -v -run TestError`

Expected: FAIL with "undefined: Error"

**Step 3: Implement Error type**

Create file `eppo/errors.go`:
```go
package eppo

import (
	"fmt"
)

// Error represents an error returned by the Eppo API
type Error struct {
	StatusCode int    // HTTP status code
	Message    string // Error message from API
	RequestID  string // Request ID for debugging
}

// Error implements the error interface
func (e *Error) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("Eppo API error (%d): %s [request_id: %s]",
			e.StatusCode, e.Message, e.RequestID)
	}
	return fmt.Sprintf("Eppo API error (%d): %s", e.StatusCode, e.Message)
}

// Is404 returns true if this is a 404 Not Found error
func (e *Error) Is404() bool {
	return e.StatusCode == 404
}

// Is403 returns true if this is a 403 Forbidden error (typically auth issues)
func (e *Error) Is403() bool {
	return e.StatusCode == 403
}

// Is400 returns true if this is a 400 Bad Request error
func (e *Error) Is400() bool {
	return e.StatusCode == 400
}

// Is500 returns true if this is a 500+ server error
func (e *Error) Is500() bool {
	return e.StatusCode >= 500
}

// newError creates an Error from HTTP response details
func newError(statusCode int, message string, requestID string) *Error {
	if message == "" {
		message = fmt.Sprintf("HTTP %d error", statusCode)
	}
	return &Error{
		StatusCode: statusCode,
		Message:    message,
		RequestID:  requestID,
	}
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./eppo -v -run TestError`

Expected: PASS (all error tests passing)

**Step 5: Commit error handling**

Run:
```bash
git add eppo/errors.go eppo/errors_test.go
git commit -m "feat: implement structured error handling

- Add Error type with StatusCode, Message, RequestID
- Add helper methods: Is404(), Is403(), Is400(), Is500()
- Support errors.As() for type checking
- Add comprehensive unit tests

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 5: Implement Experiments Service

**Files:**
- Create: `eppo/experiments.go`
- Create: `eppo/experiments_test.go`

**Step 1: Write failing test for List experiments**

Create file `eppo/experiments_test.go`:
```go
package eppo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExperimentsService_List(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify auth header
		if r.Header.Get("X-Eppo-Token") != "test-key" {
			t.Error("Missing or incorrect API key header")
		}

		// Verify endpoint
		if r.URL.Path != "/api/v1/experiments" {
			t.Errorf("Expected /api/v1/experiments, got %s", r.URL.Path)
		}

		// Return mock response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "exp-1", "name": "Test Experiment"}]`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL+"/api/v1"))

	experiments, err := client.Experiments.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(experiments) != 1 {
		t.Errorf("Expected 1 experiment, got %d", len(experiments))
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./eppo -v -run TestExperimentsService_List`

Expected: FAIL with "List method not found"

**Step 3: Implement Experiments service**

Create file `eppo/experiments.go`:
```go
package eppo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jasondraper/eppo_api/internal/generated"
)

// ListExperimentsOptions contains filters for listing experiments
type ListExperimentsOptions struct {
	ExperimentKey *string   // Filter by experiment key
	TagNames      []string  // Filter by tag names
	Type          *string   // experiments, holdouts, or all
	Limit         *int      // Maximum number of results
	Offset        *int      // Offset for pagination
	EntityName    *string   // Filter by entity name
	IncludeDeleted *bool    // Include deleted experiments
}

// GetExperimentOptions contains options for getting experiment details
type GetExperimentOptions struct {
	WithCalculatedMetrics bool // Include calculated metrics
	WithFullCupedData     bool // Include full CUPED data
}

// Experiment represents an experiment (uses generated type)
type Experiment = generated.Experiment

// ExperimentDiagnostic represents a diagnostic check result
type ExperimentDiagnostic = generated.ExperimentDiagnostic

// List returns experiments with optional filters
func (s *ExperimentsService) List(ctx context.Context, opts *ListExperimentsOptions) ([]Experiment, error) {
	params := &generated.GetExperimentsParams{}

	if opts != nil {
		params.ExperimentKey = opts.ExperimentKey
		params.TagNames = &opts.TagNames
		params.Type = opts.Type
		params.Limit = opts.Limit
		params.Offset = opts.Offset
		params.EntityName = opts.EntityName
		params.IncludeDeleted = opts.IncludeDeleted
	}

	resp, err := s.client.generated.GetExperimentsWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to list experiments: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	if resp.JSON200 == nil {
		return []Experiment{}, nil
	}

	return *resp.JSON200, nil
}

// Get returns a single experiment by ID
func (s *ExperimentsService) Get(ctx context.Context, id string, opts *GetExperimentOptions) (*Experiment, error) {
	params := &generated.GetExperimentsIdParams{}

	if opts != nil {
		params.WithCalculatedMetrics = &opts.WithCalculatedMetrics
		params.WithFullCupedData = &opts.WithFullCupedData
	}

	resp, err := s.client.generated.GetExperimentsIdWithResponse(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get experiment: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	return resp.JSON200, nil
}

// GetDiagnostics returns diagnostic check results for an experiment
func (s *ExperimentsService) GetDiagnostics(ctx context.Context, id string) ([]ExperimentDiagnostic, error) {
	resp, err := s.client.generated.GetExperimentsIdDiagnosticsWithResponse(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get diagnostics: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	if resp.JSON200 == nil {
		return []ExperimentDiagnostic{}, nil
	}

	return *resp.JSON200, nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./eppo -v -run TestExperimentsService`

Expected: PASS

**Step 5: Commit Experiments service**

Run:
```bash
git add eppo/experiments.go eppo/experiments_test.go
git commit -m "feat: implement Experiments service

- Add List() with filtering options (key, tags, type, entity, deleted)
- Add Get() with calculated metrics and CUPED data options
- Add GetDiagnostics() for experiment health checks
- Use generated types for Experiment and ExperimentDiagnostic
- Add unit tests with mock HTTP server

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 6: Implement Feature Flags Service

**Files:**
- Create: `eppo/flags.go`
- Create: `eppo/flags_test.go`

**Step 1: Write failing test for List flags**

Create file `eppo/flags_test.go`:
```go
package eppo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFeatureFlagsService_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Eppo-Token") != "test-key" {
			t.Error("Missing API key")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "flag-1", "key": "test-flag"}]`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL+"/api/v1"))

	flags, err := client.FeatureFlags.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(flags) != 1 {
		t.Errorf("Expected 1 flag, got %d", len(flags))
	}
}

func TestFeatureFlagsService_UpdateStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("Expected PUT, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL+"/api/v1"))

	err := client.FeatureFlags.UpdateStatus(context.Background(), "flag-1", "env-1", true)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./eppo -v -run TestFeatureFlagsService`

Expected: FAIL with "List method not found"

**Step 3: Implement Feature Flags service**

Create file `eppo/flags.go`:
```go
package eppo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jasondraper/eppo_api/internal/generated"
)

// ListFlagsOptions contains filters for listing feature flags
type ListFlagsOptions struct {
	Query                      *string   // Search query
	TagNames                   []string  // Filter by tags
	OwnerIds                   []string  // Filter by owner IDs
	IncludeLayers              bool      // Include layer information
	IncludeDetailedAllocations bool      // Include detailed allocations
}

// GetFlagOptions contains options for getting flag details
type GetFlagOptions struct {
	IncludeDetailedAllocations bool // Include detailed allocations
}

// FeatureFlag represents a feature flag (uses generated type)
type FeatureFlag = generated.FeatureFlag

// FeatureFlagEnvironment represents environment-specific flag config
type FeatureFlagEnvironment = generated.FeatureFlagEnvironment

// List returns feature flags with optional filters
func (s *FeatureFlagsService) List(ctx context.Context, opts *ListFlagsOptions) ([]FeatureFlag, error) {
	params := &generated.GetFeatureFlagsParams{}

	if opts != nil {
		params.Query = opts.Query
		params.TagNames = &opts.TagNames
		params.OwnerIds = &opts.OwnerIds
		params.IncludeLayers = &opts.IncludeLayers
		params.IncludeDetailedAllocations = &opts.IncludeDetailedAllocations
	}

	resp, err := s.client.generated.GetFeatureFlagsWithResponse(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to list feature flags: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	if resp.JSON200 == nil {
		return []FeatureFlag{}, nil
	}

	return *resp.JSON200, nil
}

// Get returns a single feature flag by ID
func (s *FeatureFlagsService) Get(ctx context.Context, id string, opts *GetFlagOptions) (*FeatureFlag, error) {
	params := &generated.GetFeatureFlagsIdParams{}

	if opts != nil {
		params.IncludeDetailedAllocations = &opts.IncludeDetailedAllocations
	}

	resp, err := s.client.generated.GetFeatureFlagsIdWithResponse(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get feature flag: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	return resp.JSON200, nil
}

// GetEnvironment returns environment-specific configuration for a flag
func (s *FeatureFlagsService) GetEnvironment(ctx context.Context, flagID, environmentID string) (*FeatureFlagEnvironment, error) {
	resp, err := s.client.generated.GetFeatureFlagsIdEnvironmentsEnvironmentIdWithResponse(ctx, flagID, environmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get flag environment: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	return resp.JSON200, nil
}

// UpdateStatus enables or disables a feature flag in a specific environment
func (s *FeatureFlagsService) UpdateStatus(ctx context.Context, flagID, environmentID string, enabled bool) error {
	body := generated.PutFeatureFlagsIdEnvironmentsEnvironmentIdUpdateStatusJSONRequestBody{
		Enabled: enabled,
	}

	resp, err := s.client.generated.PutFeatureFlagsIdEnvironmentsEnvironmentIdUpdateStatusWithResponse(ctx, flagID, environmentID, body)
	if err != nil {
		return fmt.Errorf("failed to update flag status: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	return nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./eppo -v -run TestFeatureFlagsService`

Expected: PASS

**Step 5: Commit Feature Flags service**

Run:
```bash
git add eppo/flags.go eppo/flags_test.go
git commit -m "feat: implement Feature Flags service

- Add List() with filtering (query, tags, owners, layers, allocations)
- Add Get() for flag details
- Add GetEnvironment() for environment-specific config
- Add UpdateStatus() to enable/disable flags per environment
- Use generated types for FeatureFlag and FeatureFlagEnvironment
- Add unit tests with mock HTTP server

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 7: Implement Environments Service

**Files:**
- Create: `eppo/environments.go`
- Create: `eppo/environments_test.go`

**Step 1: Write failing test for List environments**

Create file `eppo/environments_test.go`:
```go
package eppo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnvironmentsService_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Eppo-Token") != "test-key" {
			t.Error("Missing API key")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "env-1", "name": "Production", "isProduction": true}]`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL+"/api/v1"))

	envs, err := client.Environments.List(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(envs) != 1 {
		t.Errorf("Expected 1 environment, got %d", len(envs))
	}
}

func TestEnvironmentsService_Get(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "env-1", "name": "Production", "isProduction": true}`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL+"/api/v1"))

	env, err := client.Environments.Get(context.Background(), "env-1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if env.Id != "env-1" {
		t.Errorf("Expected ID 'env-1', got '%s'", env.Id)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./eppo -v -run TestEnvironmentsService`

Expected: FAIL with "List method not found"

**Step 3: Implement Environments service**

Create file `eppo/environments.go`:
```go
package eppo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jasondraper/eppo_api/internal/generated"
)

// Environment represents an environment (uses generated type)
type Environment = generated.Environment

// List returns all environments
func (s *EnvironmentsService) List(ctx context.Context) ([]Environment, error) {
	resp, err := s.client.generated.GetEnvironmentsWithResponse(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list environments: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	if resp.JSON200 == nil {
		return []Environment{}, nil
	}

	return *resp.JSON200, nil
}

// Get returns a single environment by ID
func (s *EnvironmentsService) Get(ctx context.Context, id string) (*Environment, error) {
	resp, err := s.client.generated.GetEnvironmentsIdWithResponse(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get environment: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, newError(resp.StatusCode(), string(resp.Body), resp.HTTPResponse.Header.Get("X-Request-ID"))
	}

	return resp.JSON200, nil
}

// GetProduction returns the production environment, or nil if none exists
func (s *EnvironmentsService) GetProduction(ctx context.Context) (*Environment, error) {
	envs, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	for _, env := range envs {
		if env.IsProduction != nil && *env.IsProduction {
			return &env, nil
		}
	}

	return nil, newError(404, "no production environment found", "")
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./eppo -v -run TestEnvironmentsService`

Expected: PASS

**Step 5: Commit Environments service**

Run:
```bash
git add eppo/environments.go eppo/environments_test.go
git commit -m "feat: implement Environments service

- Add List() to get all environments
- Add Get() for single environment by ID
- Add GetProduction() helper to find production environment
- Use generated Environment type
- Add unit tests with mock HTTP server

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 8: Create Usage Examples

**Files:**
- Create: `examples/list_experiments/main.go`
- Create: `examples/check_diagnostics/main.go`
- Create: `examples/manage_flags/main.go`
- Create: `examples/toggle_environment/main.go`

**Step 1: Create list_experiments example**

Create file `examples/list_experiments/main.go`:
```go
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
		fmt.Printf("- %s (%s)\n", exp.Name, exp.Key)
		if exp.EntityName != nil {
			fmt.Printf("  Entity: %s\n", *exp.EntityName)
		}
		fmt.Println()
	}

	// List with filters
	fmt.Println("Listing experiments with tag 'production'...")
	filtered, err := client.Experiments.List(context.Background(), &eppo.ListExperimentsOptions{
		TagNames: []string{"production"},
	})
	if err != nil {
		log.Fatalf("Failed to list filtered experiments: %v", err)
	}

	fmt.Printf("Found %d production experiments\n", len(filtered))
}
```

**Step 2: Create check_diagnostics example**

Create file `examples/check_diagnostics/main.go`:
```go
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

	fmt.Printf("Name: %s\n", exp.Name)
	fmt.Printf("Key: %s\n\n", exp.Key)

	// Get diagnostics
	diagnostics, err := client.Experiments.GetDiagnostics(context.Background(), experimentID)
	if err != nil {
		log.Fatalf("Failed to get diagnostics: %v", err)
	}

	// Count by status
	statusCounts := make(map[string]int)
	for _, d := range diagnostics {
		if d.Status != nil {
			statusCounts[*d.Status]++
		}
	}

	fmt.Println("Diagnostic Summary:")
	for status, count := range statusCounts {
		fmt.Printf("  %s: %d\n", status, count)
	}

	// Show failures and warnings
	fmt.Println("\nIssues:")
	for _, d := range diagnostics {
		if d.Status != nil && (*d.Status == "FAIL" || *d.Status == "WARN") {
			fmt.Printf("  [%s] %s: %s\n", *d.Status, d.Name, d.Message)
		}
	}
}
```

**Step 3: Create manage_flags example**

Create file `examples/manage_flags/main.go`:
```go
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
	for _, flag := range flags {
		fmt.Printf("- %s (%s)\n", flag.Name, flag.Key)

		// Show environment status
		if flag.Environments != nil {
			for _, env := range *flag.Environments {
				status := "disabled"
				if env.Enabled != nil && *env.Enabled {
					status = "enabled"
				}
				fmt.Printf("  [%s]: %s\n", env.Name, status)
			}
		}
		fmt.Println()
	}
}
```

**Step 4: Create toggle_environment example**

Create file `examples/toggle_environment/main.go`:
```go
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
```

**Step 5: Test that examples compile**

Run:
```bash
make examples
```

Expected: All examples build successfully

**Step 6: Commit examples**

Run:
```bash
git add examples/
git commit -m "feat: add usage examples for CLI/TUI use cases

- list_experiments: List and filter experiments
- check_diagnostics: Check experiment health with status summary
- manage_flags: List feature flags with environment status
- toggle_environment: Enable/disable flags in specific environments

All examples use EPPO_API_KEY from environment
Examples serve as both documentation and reference

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 9: Write README Documentation

**Files:**
- Create: `README.md`

**Step 1: Create comprehensive README**

Create file `README.md`:
```markdown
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
go get github.com/jasondraper/eppo_api
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/jasondraper/eppo_api/eppo"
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
        fmt.Printf("%s: %s\n", exp.Key, exp.Name)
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
    if d.Status != nil && *d.Status == "FAIL" {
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

## Contributing

This library is generated from the Eppo OpenAPI specification. To add new functionality:

1. Ensure the endpoint exists in `eppo-api-swagger.json`
2. Run `make generate` to regenerate the base client
3. Add high-level wrapper methods in the appropriate service file
4. Add tests with mock HTTP responses
5. Update examples if needed

## License

MIT

## Support

For Eppo API documentation, see: https://docs.geteppo.com/

For issues with this library: https://github.com/jasondraper/eppo_api/issues
```

**Step 2: Verify README renders correctly**

Run:
```bash
cat README.md | head -50
```

Expected: Clean markdown formatting

**Step 3: Commit README**

Run:
```bash
git add README.md
git commit -m "docs: add comprehensive README documentation

- Quick start guide with authentication
- Usage examples for all services
- Error handling patterns
- Development and regeneration instructions
- Project structure overview

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 10: Add Helper Functions and Polish

**Files:**
- Create: `eppo/helpers.go`
- Create: `eppo/helpers_test.go`

**Step 1: Write failing test for helper functions**

Create file `eppo/helpers_test.go`:
```go
package eppo

import (
	"testing"
)

func TestString(t *testing.T) {
	result := String("test")
	if result == nil {
		t.Fatal("Expected non-nil pointer")
	}
	if *result != "test" {
		t.Errorf("Expected 'test', got '%s'", *result)
	}
}

func TestInt(t *testing.T) {
	result := Int(42)
	if result == nil {
		t.Fatal("Expected non-nil pointer")
	}
	if *result != 42 {
		t.Errorf("Expected 42, got %d", *result)
	}
}

func TestBool(t *testing.T) {
	result := Bool(true)
	if result == nil {
		t.Fatal("Expected non-nil pointer")
	}
	if *result != true {
		t.Errorf("Expected true, got %v", *result)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./eppo -v -run TestString`

Expected: FAIL with "undefined: String"

**Step 3: Implement helper functions**

Create file `eppo/helpers.go`:
```go
package eppo

// String returns a pointer to the given string value.
// Useful for optional parameters that require *string.
func String(v string) *string {
	return &v
}

// Int returns a pointer to the given int value.
// Useful for optional parameters that require *int.
func Int(v int) *int {
	return &v
}

// Bool returns a pointer to the given bool value.
// Useful for optional parameters that require *bool.
func Bool(v bool) *bool {
	return &v
}

// StringValue returns the value of the string pointer or empty string if nil.
func StringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// IntValue returns the value of the int pointer or 0 if nil.
func IntValue(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// BoolValue returns the value of the bool pointer or false if nil.
func BoolValue(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./eppo -v`

Expected: PASS (all tests passing)

**Step 5: Run full test suite**

Run: `make test`

Expected: All tests pass with coverage report

**Step 6: Commit helpers**

Run:
```bash
git add eppo/helpers.go eppo/helpers_test.go
git commit -m "feat: add pointer helper functions

- Add String(), Int(), Bool() for creating pointers
- Add StringValue(), IntValue(), BoolValue() for safe dereferencing
- Useful for optional API parameters

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 11: Final Verification and Cleanup

**Files:**
- Modify: `.gitignore` (if needed)
- Remove: `.gitkeep` files

**Step 1: Run full test suite**

Run:
```bash
make test
```

Expected: All tests pass with good coverage

**Step 2: Verify examples compile**

Run:
```bash
make examples
```

Expected: All examples build successfully

**Step 3: Run go mod tidy**

Run:
```bash
go mod tidy
```

Expected: Clean go.mod and go.sum

**Step 4: Remove .gitkeep files**

Run:
```bash
find . -name ".gitkeep" -type f -delete
```

**Step 5: Run linter**

Run:
```bash
make lint
```

Expected: No linting errors

**Step 6: Verify project structure**

Run:
```bash
tree -L 3 -I '.git'
```

Expected output:
```
.
├── Makefile
├── README.md
├── eppo-api-swagger.json
├── go.mod
├── go.sum
├── oapi-codegen.yaml
├── tools.go
├── docs/
│   └── plans/
├── eppo/
│   ├── client.go
│   ├── client_test.go
│   ├── environments.go
│   ├── environments_test.go
│   ├── errors.go
│   ├── errors_test.go
│   ├── experiments.go
│   ├── experiments_test.go
│   ├── flags.go
│   ├── flags_test.go
│   ├── helpers.go
│   ├── helpers_test.go
│   └── options.go
├── examples/
│   ├── check_diagnostics/
│   ├── list_experiments/
│   ├── manage_flags/
│   └── toggle_environment/
└── internal/
    └── generated/
        └── client.gen.go
```

**Step 7: Final commit**

Run:
```bash
git add .
git commit -m "chore: final cleanup and verification

- Remove .gitkeep files
- Run go mod tidy
- Verify all tests pass
- Verify all examples compile

Library is ready for use!

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Testing Notes

### Unit Tests

All tests use mock HTTP servers and do NOT require API keys. Run with:

```bash
go test ./eppo -v
```

### Integration Testing (Optional)

To test against the real Eppo API (requires valid API key):

```bash
export EPPO_API_KEY="your-api-key"
go run examples/list_experiments/main.go
```

## Success Criteria

- ✅ All tests pass (`make test`)
- ✅ All examples compile (`make examples`)
- ✅ Code generation works (`make generate`)
- ✅ No linting errors (`make lint`)
- ✅ README is comprehensive
- ✅ Type-safe API with autocomplete
- ✅ Zero external runtime dependencies

## Next Steps

After completing this implementation:

1. **Test with real API**: Run examples with actual EPPO_API_KEY
2. **Add more services**: Definitions, Tags, Audiences (if needed)
3. **Publish**: Tag release and publish to GitHub
4. **Documentation**: Add GoDoc comments for package documentation
5. **CI/CD**: Set up GitHub Actions for automated testing (optional)

---

## Implementation Order Summary

1. **Task 1**: Project structure (go.mod, directories)
2. **Task 2**: Code generation setup (oapi-codegen)
3. **Task 3**: Core client (authentication, options)
4. **Task 4**: Error handling (structured errors)
5. **Task 5**: Experiments service (List, Get, Diagnostics)
6. **Task 6**: Feature Flags service (List, Get, UpdateStatus)
7. **Task 7**: Environments service (List, Get, GetProduction)
8. **Task 8**: Usage examples (4 complete examples)
9. **Task 9**: README documentation
10. **Task 10**: Helper functions (pointer utilities)
11. **Task 11**: Final verification and cleanup

Each task is broken into 2-5 minute steps following TDD (test, fail, implement, pass, commit).
