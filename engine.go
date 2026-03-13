package serp

import (
	"context"
)

// Engine defines the interface for a search engine.
type Engine interface {
	// Name returns the name of the search engine.
	Name() EngineName
	// Search performs a search query and returns the results.
	Search(ctx context.Context, httpClient *HTTPClient, query string, opts SearchOptions) ([]Result, error)
}
