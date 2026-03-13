package serp

import (
	"context"
	"testing"
)

type mockEngine struct{}

func (m *mockEngine) Name() EngineName {
	return "Mock"
}

func (m *mockEngine) Search(ctx context.Context, httpClient *HTTPClient, query string, opts SearchOptions) ([]Result, error) {
	return []Result{{Title: "Test", URL: "http://test.com", Snippet: "Test"}}, nil
}

func TestClient_RegisterAndSearch(t *testing.T) {
	cli := NewClient(ClientOptions{})
	cli.Register(&mockEngine{})

	res, err := cli.Search(context.Background(), "Mock", "query", SearchOptions{})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(res) != 1 || res[0].Title != "Test" {
		t.Errorf("Unexpected result: %+v", res)
	}

	_, err = cli.Search(context.Background(), "Unknown", "query", SearchOptions{})
	if err != ErrEngineNotFound {
		t.Errorf("Expected ErrEngineNotFound, got %v", err)
	}
}

func TestEngineClient(t *testing.T) {
	ec := NewEngineClient(&mockEngine{}, ClientOptions{})

	res, err := ec.Search(context.Background(), "query", SearchOptions{})
	if err != nil {
		t.Fatalf("Expected nil, got %v", err)
	}
	if len(res) != 1 || res[0].Title != "Test" {
		t.Errorf("Unexpected result: %+v", res)
	}
}
