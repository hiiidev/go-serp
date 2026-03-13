package serp

import (
	"context"
	"io"
	"net/http"
	"time"
)

// DefaultUserAgent is the default user agent used for HTTP requests.
const DefaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"

// HTTPClient wraps an standard http.Client with common options like User-Agent.
type HTTPClient struct {
	Client    *http.Client
	UserAgent string
}

// ClientOptions allows configuring the HTTPClient behavior.
type ClientOptions struct {
	Timeout   time.Duration
	UserAgent string
}

// NewHTTPClient creates a new tailored HTTP Client for search engine SDK.
func NewHTTPClient(opts ClientOptions) *HTTPClient {
	if opts.Timeout == 0 {
		opts.Timeout = 10 * time.Second
	}
	if opts.UserAgent == "" {
		opts.UserAgent = DefaultUserAgent
	}
	return &HTTPClient{
		Client: &http.Client{
			Timeout: opts.Timeout,
		},
		UserAgent: opts.UserAgent,
	}
}

// Get performs an HTTP GET request with the configured context, URL and headers.
func (c *HTTPClient) Get(ctx context.Context, targetURL string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}
