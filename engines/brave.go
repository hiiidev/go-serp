package engines

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/hiiidev/go-serp"
)

// Brave represents the Brave Search engine.
type Brave struct{}

// NewBrave creates a new Brave engine instance.
func NewBrave() *Brave {
	return &Brave{}
}

// Name returns the engine identifier.
func (e *Brave) Name() serp.EngineName {
	return serp.EngineBrave
}

// Search performs a query on Brave Search using HTML parsing.
// Brave renders its results HTML server-side; the selectors target its Svelte-compiled markup.
func (e *Brave) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	// Brave uses offset= for pagination (0-indexed, 10 per page)
	offset := (page - 1) * 10
	searchURL := fmt.Sprintf("https://search.brave.com/search?q=%s&offset=%d", url.QueryEscape(query), offset)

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
	// Brave SSR HTML: each organic result lives in div.result-wrapper
	// The anchor with the URL is a direct child; title is in div.title
	// Snippet is in div.content (with many sub-classes)
	doc.Find("div.result-wrapper").Each(func(i int, s *goquery.Selection) {
		// Link is on the outer <a> that wraps the title block
		linkNode := s.Find("a").First()
		link, exists := linkNode.Attr("href")
		if !exists || link == "" || !strings.HasPrefix(link, "http") {
			return
		}

		// Title: div with class "title"
		title := strings.TrimSpace(s.Find("div[class*='title']").First().Text())
		// Snippet: div with class "content"
		snippet := strings.TrimSpace(s.Find("div[class*='content']").First().Text())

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
