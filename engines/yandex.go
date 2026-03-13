package engines

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/hiiidev/go-serp"
)

// Yandex represents the Yandex search engine.
//
// NOTE: Yandex aggressively blocks non-browser HTTP clients with its SmartCaptcha
// system. In most environments, results will be empty unless you provide valid
// browser cookies or use a residential proxy with a real browser session.
// This engine is provided for completeness but is not reliable for automated use.
type Yandex struct{}

// NewYandex creates a new Yandex engine instance.
func NewYandex() *Yandex {
	return &Yandex{}
}

// Name returns the engine identifier.
func (e *Yandex) Name() serp.EngineName {
	return serp.EngineYandex
}

// Search performs a query on Yandex using HTML parsing.
// Returns an error when Yandex's SmartCaptcha is detected.
func (e *Yandex) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	// Yandex uses p= for pages (0-indexed)
	searchURL := fmt.Sprintf("https://yandex.com/search/?text=%s&p=%d", url.QueryEscape(query), page-1)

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

	// Detect CAPTCHA page - Yandex injects a hidden form with uniquekey
	if doc.Find("input[name='uniquekey']").Length() > 0 {
		return nil, fmt.Errorf("yandex: SmartCaptcha triggered — unable to fetch results without valid browser cookies")
	}

	var results []serp.Result
	doc.Find("li.serp-item").Each(func(i int, s *goquery.Selection) {
		titleNode := s.Find("a.OrganicTitle-Link, .organic__title-wrapper a, h2 a")
		title := strings.TrimSpace(titleNode.Text())
		link, exists := titleNode.Attr("href")
		if !exists || link == "" {
			return
		}
		if strings.HasPrefix(link, "/") {
			link = "https://yandex.com" + link
		}
		snippet := strings.TrimSpace(s.Find(".OrganicText, .organic__text, .Organic-Text").Text())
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
