package serp

import (
	"context"
	"errors"
)

// ErrEngineNotFound is returned when a requested search engine is not registered.
var ErrEngineNotFound = errors.New("engine not found")

// ErrPaginationNotSupported is returned when an engine does not support pagination.
var ErrPaginationNotSupported = errors.New("pagination not supported for this engine")

// Client is the main SDK client handling multiple search engines.
type Client struct {
	httpClient *HTTPClient
	engines    map[EngineName]Engine
}

// NewClient initializes a new go-serp Client.
func NewClient(opts ClientOptions) *Client {
	return &Client{
		httpClient: NewHTTPClient(opts),
		engines:    make(map[EngineName]Engine),
	}
}

// Register adds a new search engine to the client.
func (c *Client) Register(engine Engine) {
	c.engines[engine.Name()] = engine
}

// Search queries an engine by name. It returns ErrEngineNotFound if the engine.
func (c *Client) Search(ctx context.Context, engineName EngineName, query string, opts SearchOptions) ([]Result, error) {
	engine, ok := c.engines[engineName]
	if !ok {
		return nil, ErrEngineNotFound
	}
	// Default page is 1
	if opts.Page <= 0 {
		opts.Page = 1
	}
	return engine.Search(ctx, c.httpClient, query, opts)
}

// EngineClient is a simplified client bound to a single search engine.
// Use this when you only need one engine and want a cleaner call-site.
type EngineClient struct {
	client     *Client
	engineName EngineName
}

// NewEngineClient creates a client pre-bound to a single Engine.
//
// Example:
//
//	svc := serp.NewEngineClient(engines.NewDuckDuckGo(), serp.ClientOptions{})
//	results, err := svc.Search(ctx, "golang", serp.SearchOptions{Page: 2})
func NewEngineClient(engine Engine, opts ClientOptions) *EngineClient {
	c := NewClient(opts)
	c.Register(engine)
	return &EngineClient{
		client:     c,
		engineName: engine.Name(),
	}
}

// Search performs a search on the bound engine.
func (e *EngineClient) Search(ctx context.Context, query string, opts SearchOptions) ([]Result, error) {
	return e.client.Search(ctx, e.engineName, query, opts)
}
