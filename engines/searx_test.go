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

func TestSearXName(t *testing.T) {
	engine := NewSearX("http://localhost")
	if engine.Name() != serp.EngineSearX {
		t.Errorf("Expected %s, got %s", serp.EngineSearX, engine.Name())
	}
}

func TestSearXSearch(t *testing.T) {
	html := `
	<html><body>
		<article class="result">
			<h3><a href="https://example.com">Example Title</a></h3>
			<p class="content">Example snippet text.</p>
		</article>
	</body></html>
	`
	baseURL := "https://searx.be"
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "searx.be" {
				t.Errorf("Expected request to searx.be, got %s", req.URL.Host)
			}
			if req.URL.Query().Get("pageno") != "1" {
				t.Errorf("Expected pageno=1, got %s", req.URL.Query().Get("pageno"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewSearX(baseURL)
	results, err := engine.Search(context.Background(), client, "test", serp.SearchOptions{})
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if results[0].Title != "Example Title" || results[0].URL != "https://example.com" || results[0].Snippet != "Example snippet text." {
		t.Errorf("Unexpected result: %+v", results[0])
	}
}

func TestSearXSearchPage(t *testing.T) {
	html := `<html><body><article class="result"><h3><a href="https://example.com">Title</a></h3></article></body></html>`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("pageno") != "3" {
				t.Errorf("Expected pageno=3, got %s", req.URL.Query().Get("pageno"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewSearX("https://searx.be")
	_, err := engine.Search(context.Background(), client, "test", serp.SearchOptions{Page: 3})
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}
}
