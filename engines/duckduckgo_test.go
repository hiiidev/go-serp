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

type mockTransport struct {
	roundTripFunc func(req *http.Request) (*http.Response, error)
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.roundTripFunc(req)
}

func TestDuckDuckGoSearch(t *testing.T) {
	html := `
	<html><body>
		<div class="result">
			<a class="result__a" href="//duckduckgo.com/l/?uddg=https://example.com">Example Title</a>
			<a class="result__snippet">Example snippet text.</a>
		</div>
	</body></html>
	`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "html.duckduckgo.com" {
				t.Errorf("Expected request to html.duckduckgo.com, got %s", req.URL.Host)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	ddg := NewDuckDuckGo()
	results, err := ddg.Search(context.Background(), client, "test", serp.SearchOptions{})
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if results[0].Title != "Example Title" || results[0].URL != "https://example.com" || results[0].Snippet != "Example snippet text." {
		t.Errorf("Unexpected result match: %+v", results[0])
	}
}
