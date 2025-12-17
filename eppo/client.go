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
