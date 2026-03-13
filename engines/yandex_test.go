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

func TestYandexName(t *testing.T) {
	engine := NewYandex()
	if engine.Name() != serp.EngineYandex {
		t.Errorf("Expected %s, got %s", serp.EngineYandex, engine.Name())
	}
}

func TestYandexSearch(t *testing.T) {
	html := `
	<html><body>
		<li class="serp-item">
			<h2><a class="OrganicTitle-Link" href="https://example.com">Example Title</a></h2>
			<div class="OrganicText">Example snippet text.</div>
		</li>
	</body></html>
	`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "yandex.com" {
				t.Errorf("Expected request to yandex.com, got %s", req.URL.Host)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewYandex()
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

func TestYandexSearchWithPage(t *testing.T) {
	html := `<html><body><li class="serp-item"><a class="OrganicTitle-Link" href="https://example.com">Title</a></li></body></html>`
	client := serp.NewHTTPClient(serp.ClientOptions{Timeout: 5 * time.Second})
	client.Client.Transport = &mockTransport{
		roundTripFunc: func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("p") != "1" {
				t.Errorf("Expected page param p=1, got %s", req.URL.Query().Get("p"))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(html)),
				Header:     make(http.Header),
			}, nil
		},
	}

	engine := NewYandex()
	_, err := engine.Search(context.Background(), client, "test", serp.SearchOptions{Page: 2})
	if err != nil {
		t.Fatalf("Expected nil, got err: %v", err)
	}
}
