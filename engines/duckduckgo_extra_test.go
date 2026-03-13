package engines

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/hiiidev/go-serp"
)

func TestDuckDuckGoName(t *testing.T) {
	engine := NewDuckDuckGo()
	if engine.Name() != serp.EngineDuckDuckGo {
		t.Errorf("Expected engine name %s, got %s", serp.EngineDuckDuckGo, engine.Name())
	}
}

func TestDuckDuckGoSearchPagination(t *testing.T) {
	// Our engine auto-fetches page 1 if the vqd cache is missing for Page > 1.
	// So it should actually succeed if we provide a valid mock response for both GET and POST.
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			// Mock HTML with vqd token for GET (Page 1) and POST (Page 2)
			html := `<html><body>
				<input type="hidden" name="vqd" value="mock-vqd-token">
				<div class="result">
					<a class="result__a" href="https://example.com">Example Title</a>
					<a class="result__snippet">Example snippet.</a>
				</div>
			</body></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewDuckDuckGo()
	results, err := engine.Search(context.Background(), client, "golang", serp.SearchOptions{Page: 2})
	if err != nil {
		t.Fatalf("Expected no error for auto-fetching pagination, got: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("Expected 1 result from pagination mock, got %d", len(results))
	}
}
