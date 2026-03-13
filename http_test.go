package serp

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClient(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "TestAgent" {
			t.Errorf("Expected User-Agent TestAgent, got %s", r.Header.Get("User-Agent"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()

	opts := ClientOptions{
		Timeout:   2 * time.Second,
		UserAgent: "TestAgent",
	}

	cli := NewHTTPClient(opts)
	body, err := cli.Get(context.Background(), ts.URL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer func() {
		_ = body.Close()
	}()

	content, _ := io.ReadAll(body)
	if string(content) != "ok" {
		t.Errorf("Expected body 'ok', got %s", string(content))
	}
}

func TestHTTPClientTimeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	opts := ClientOptions{
		Timeout: 10 * time.Millisecond,
	}

	cli := NewHTTPClient(opts)
	_, err := cli.Get(context.Background(), ts.URL)
	if err == nil {
		t.Fatalf("Expected timeout error, got nil")
	}
}
