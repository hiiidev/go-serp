package engines

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
	"github.com/hiiidev/go-serp"
)

// DuckDuckGo represents the DuckDuckGo search engine.
type DuckDuckGo struct {
	// Cache the most recent vqd token for pagination.
	// We use sync.Map for concurrent safety when multiple goroutines query the same engine instance.
	vqdCache sync.Map
}

// NewDuckDuckGo creates a new DuckDuckGo engine interface.
func NewDuckDuckGo() *DuckDuckGo {
	return &DuckDuckGo{}
}

// Name returns the engine identifier.
func (e *DuckDuckGo) Name() serp.EngineName {
	return serp.EngineDuckDuckGo
}

// Search performs a query on DuckDuckGo using HTML parsing.
func (e *DuckDuckGo) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
	var body io.ReadCloser
	var err error

	if opts.Page > 1 {
		// Attempt pagination using POST with vqd token
		var vqd string
		if val, ok := e.vqdCache.Load(query); ok {
			vqd = val.(string)
		} else {
			// If we don't have the token, we must fetch page 1 first to get it
			_, err = e.Search(ctx, httpClient, query, serp.SearchOptions{Page: 1})
			if err != nil {
				return nil, fmt.Errorf("failed to fetch initial page for pagination: %w", err)
			}
			if val, ok := e.vqdCache.Load(query); ok {
				vqd = val.(string)
			}
		}

		s := fmt.Sprintf("%d", (opts.Page-1)*30) // DDG offset is usually ~30 per page

		postData := url.Values{}
		postData.Set("q", query)
		postData.Set("s", s)
		postData.Set("nextParams", "")
		postData.Set("vqd", vqd)
		postData.Set("b", "")

		req, err := http.NewRequestWithContext(ctx, "POST", "https://html.duckduckgo.com/html/", strings.NewReader(postData.Encode()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", httpClient.UserAgent)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Referer", "https://html.duckduckgo.com/")

		resp, err := httpClient.Client.Do(req)
		if err != nil {
			return nil, err
		}
		body = resp.Body
	} else {
		// Page 1 GET request
		searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))
		body, err = httpClient.Get(ctx, searchURL)
		if err != nil {
			return nil, err
		}
	}
	defer func() {
		_ = body.Close()
	}()

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	// Cache the vqd token for future pagination
	if vqd, exists := doc.Find("input[name='vqd']").Attr("value"); exists && vqd != "" {
		e.vqdCache.Store(query, vqd)
	}

	var results []serp.Result
	doc.Find(".result").Each(func(i int, s *goquery.Selection) {
		titleNode := s.Find(".result__a")
		title := strings.TrimSpace(titleNode.Text())
		link, exists := titleNode.Attr("href")
		if !exists {
			return
		}

		// DuckDuckGo sometimes wraps actual URLs behind a redirect.
		// Ex: //duckduckgo.com/l/?uddg=https://...
		if strings.HasPrefix(link, "//duckduckgo.com/l/?uddg=") {
			if parsed, err := url.Parse("https:" + link); err == nil {
				enc := parsed.Query().Get("uddg")
				if enc != "" {
					link = enc
				}
			}
		}

		snippet := strings.TrimSpace(s.Find(".result__snippet").Text())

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
