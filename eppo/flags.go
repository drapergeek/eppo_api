package eppo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jasondraper/eppo_api/internal/generated"
)

// ListFlagsOptions contains filters for listing feature flags
type ListFlagsOptions struct {
	Query                      *string  // Search query
	TagNames                   []string // Filter by tags
	OwnerIds                   []string // Filter by owner IDs
	IncludeLayers              bool     // Include layer information
	IncludeDetailedAllocations bool     // Include detailed allocations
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
