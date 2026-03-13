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

func TestBraveName(t *testing.T) {
	engine := NewBrave()
	if engine.Name() != serp.EngineBrave {
		t.Errorf("Expected %s, got %s", serp.EngineBrave, engine.Name())
	}
}

func TestBraveSearch(t *testing.T) {
	// HTML structure mirroring real Brave SSR output:
	// .result-wrapper > a[href] (outer link) + div.title + div.content
	html := `
	<html><body>
		<div class="result-wrapper svelte-1rq4ngz">
			<div class="result-content svelte-1rq4ngz">
				<a href="https://example.com" target="_self" class="svelte-14r20fy l1">
					<div class="title search-snippet-title line-clamp-1 svelte-14r20fy" title="Example Title">Example Title</div>
				</a>
				<div class="generic-snippet svelte-1cwdgg3">
					<div class="content desktop-default-regular t-primary line-clamp-dynamic svelte-1cwdgg3">Example snippet text.</div>
				</div>
			</div>
		</div>
	</body></html>
	`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "search.brave.com" {
				t.Errorf("Expected request to search.brave.com, got %s", req.URL.Host)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewBrave()
	results, err := engine.Search(context.Background(), client, "test", serp.SearchOptions{})
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if results[0].Title != "Example Title" || results[0].URL != "https://example.com" {
		t.Errorf("Unexpected result: %+v", results[0])
	}
}

func TestBraveSearchPage(t *testing.T) {
	html := `<html><body><div class="snippet" data-type="web"><a class="result-header" href="https://example.com"><span class="snippet-title">Title</span></a></div></body></html>`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("offset") != "10" {
				t.Errorf("Expected offset=10, got %s", req.URL.Query().Get("offset"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewBrave()
	_, err := engine.Search(context.Background(), client, "test", serp.SearchOptions{Page: 2})
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}
}
