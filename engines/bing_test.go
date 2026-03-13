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

func TestBingName(t *testing.T) {
	engine := NewBing()
	if engine.Name() != serp.EngineBing {
		t.Errorf("Expected %s, got %s", serp.EngineBing, engine.Name())
	}
}

func TestBingSearch(t *testing.T) {
	html := `
	<html><body>
		<li class="b_algo">
			<h2><a href="https://example.com">Example Title</a></h2>
			<div class="b_caption"><p>Example snippet text.</p></div>
		</li>
	</body></html>
	`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "www.bing.com" {
				t.Errorf("Expected request to bing.com, got %s", req.URL.Host)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	bing := NewBing()
	results, err := bing.Search(context.Background(), client, "test", serp.SearchOptions{})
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
