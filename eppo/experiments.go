package eppo

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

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
type Experiment = generated.PublicApiExperiment

// ExperimentDiagnostic represents a diagnostic check result
type ExperimentDiagnostic = generated.PublicApiDiagnostic

// List returns experiments with optional filters
func (s *ExperimentsService) List(ctx context.Context, opts *ListExperimentsOptions) ([]Experiment, error) {
	params := &generated.GetExperimentsParams{}

	if opts != nil {
		params.ExperimentKey = opts.ExperimentKey
		// Convert []string to comma-separated string
		if len(opts.TagNames) > 0 {
			tagNamesStr := strings.Join(opts.TagNames, ",")
			params.TagNames = &tagNamesStr
		}
		params.Type = opts.Type
		// Convert *int to *float32
		if opts.Limit != nil {
			limit := float32(*opts.Limit)
			params.Limit = &limit
		}
		if opts.Offset != nil {
			offset := float32(*opts.Offset)
			params.Offset = &offset
		}
		params.IsDeleted = opts.IncludeDeleted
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
	// Convert string ID to float32
	idFloat, err := strconv.ParseFloat(id, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid experiment ID: %w", err)
	}

	params := &generated.GetExperimentParams{}

	if opts != nil {
		params.WithCalculatedMetrics = &opts.WithCalculatedMetrics
		params.WithFullCupedData = &opts.WithFullCupedData
	}

	resp, err := s.client.generated.GetExperimentWithResponse(ctx, float32(idFloat), params)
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
	// Convert string ID to float32
	idFloat, err := strconv.ParseFloat(id, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid experiment ID: %w", err)
	}

	params := &generated.GetExperimentDiagnosticsParams{}

	resp, err := s.client.generated.GetExperimentDiagnosticsWithResponse(ctx, float32(idFloat), params)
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
