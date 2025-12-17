package eppo

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jasondraper/eppo_api/internal/generated"
)

// Environment represents an environment (uses generated type)
type Environment = generated.PublicApiEnvironment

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
	// Convert string ID to float32
	idFloat, err := strconv.ParseFloat(id, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid environment ID: %w", err)
	}

	resp, err := s.client.generated.GetEnvironmentWithResponse(ctx, float32(idFloat))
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
		if env.IsProduction {
			return &env, nil
		}
	}

	return nil, newError(404, "no production environment found", "")
}
