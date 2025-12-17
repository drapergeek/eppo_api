package eppo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jasondraper/eppo_api/internal/generated"
)

// ListExperimentsOptions contains filters for listing experiments
type ListExperimentsOptions struct {
	ExperimentKey  *string  // Filter by experiment key
	TagNames       []string // Filter by tag names
	Type           *string  // experiments, holdouts, or all
	Limit          *int     // Maximum number of results
	Offset         *int     // Offset for pagination
	EntityName     *string  // Filter by entity name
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
