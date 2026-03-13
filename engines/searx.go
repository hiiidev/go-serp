package engines

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/hiiidev/go-serp"
)

// SearX represents a SearX/SearXNG self-hosted search engine instance.
type SearX struct {
	// BaseURL is the URL of the SearX/SearXNG instance.
	// Example: "https://searx.be" or your self-hosted instance.
	BaseURL string
}

// NewSearX creates a new SearX engine instance with a given base URL.
// Use a public instance like "https://searx.be" or your self-hosted URL.
func NewSearX(baseURL string) *SearX {
	// Trim trailing slash
	baseURL = strings.TrimRight(baseURL, "/")
	return &SearX{BaseURL: baseURL}
}

// Name returns the engine identifier.
func (e *SearX) Name() serp.EngineName {
	return serp.EngineSearX
}

// Search performs a query on a SearX/SearXNG instance using HTML parsing.
func (e *SearX) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	// SearX uses pageno= for pagination
	searchURL := fmt.Sprintf("%s/search?q=%s&format=html&pageno=%d", e.BaseURL, url.QueryEscape(query), page)

	body, err := httpClient.Get(ctx, searchURL)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = body.Close()
	}()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	var results []serp.Result
	doc.Find("article.result").Each(func(i int, s *goquery.Selection) {
		titleNode := s.Find("h3 a")
		title := strings.TrimSpace(titleNode.Text())
		link, exists := titleNode.Attr("href")
		if !exists || link == "" {
			return
		}
		snippet := strings.TrimSpace(s.Find("p.content").Text())

		if title != "" && link != "" {
			results = append(results, serp.Result{
				Title:   title,
				URL:     link,
				Snippet: snippet,
			})
		}
	})

	return results, nil
}
