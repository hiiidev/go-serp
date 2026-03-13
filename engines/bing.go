package engines

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/hiiidev/go-serp"
)

// Bing represents the Bing search engine.
type Bing struct{}

// NewBing creates a new Bing engine interface.
func NewBing() *Bing {
	return &Bing{}
}

// Name returns the engine identifier.
func (e *Bing) Name() serp.EngineName {
	return serp.EngineBing
}

// Search performs a query on Bing using HTML parsing.
func (e *Bing) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
	searchURL := fmt.Sprintf("https://www.bing.com/search?q=%s", url.QueryEscape(query))
	if opts.Page > 1 {
		first := (opts.Page-1)*10 + 1
		searchURL = fmt.Sprintf("%s&first=%d", searchURL, first)
	}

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
	doc.Find("li.b_algo").Each(func(i int, s *goquery.Selection) {
		titleNode := s.Find("h2 a")
		title := strings.TrimSpace(titleNode.Text())
		link, exists := titleNode.Attr("href")
		if !exists {
			return
		}

		snippet := strings.TrimSpace(s.Find(".b_caption p").Text())
		if snippet == "" {
			// Bing sometimes changes its DOM slightly
			snippet = strings.TrimSpace(s.Find(".b_algoSlug").Text())
		}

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
