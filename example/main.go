package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hiiidev/go-serp"
	"github.com/hiiidev/go-serp/engines"
)

func main() {
	opts := serp.ClientOptions{
		Timeout:   15 * time.Second,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36",
	}

	client := serp.NewClient(opts)

	// Register engines
	client.Register(engines.NewDuckDuckGo())
	client.Register(engines.NewBing())
	client.Register(engines.NewYandex())
	client.Register(engines.NewBrave())
	client.Register(engines.NewSearX("https://searx.tiekoetter.com/"))

	ctx := context.Background()
	query := "golang generics"

	fmt.Println("=== Searching on DuckDuckGo (Page 1) ===")
	searchEngine(ctx, client, serp.EngineDuckDuckGo, query, serp.SearchOptions{Page: 1})

	fmt.Println("\n=== Searching on DuckDuckGo (Page 2) ===")
	searchEngine(ctx, client, serp.EngineDuckDuckGo, query, serp.SearchOptions{Page: 2})

	fmt.Println("\n=== Searching on Bing (Page 1) ===")
	searchEngine(ctx, client, serp.EngineBing, query, serp.SearchOptions{Page: 1})

	fmt.Println("\n=== Searching on Bing (Page 2) ===")
	searchEngine(ctx, client, serp.EngineBing, query, serp.SearchOptions{Page: 2})

	fmt.Println("\n=== Searching on Yandex (Page 1) ===")
	searchEngine(ctx, client, serp.EngineYandex, query, serp.SearchOptions{Page: 1})

	fmt.Println("\n=== Searching on Brave (Page 1) ===")
	searchEngine(ctx, client, serp.EngineBrave, query, serp.SearchOptions{Page: 1})

	fmt.Println("\n=== Searching on SearX (Page 1) ===")
	searchEngine(ctx, client, serp.EngineSearX, query, serp.SearchOptions{Page: 1})

	// --- EngineClient: simpler single-engine usage ---
	fmt.Println("\n=== EngineClient: Bing simple usage ===")
	bingSvc := serp.NewEngineClient(engines.NewBing(), opts)
	if results, err := bingSvc.Search(ctx, query, serp.SearchOptions{}); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		for i, r := range results {
			fmt.Printf("%d. %s — %s\n", i+1, r.Title, r.URL)
		}
	}
}

func searchEngine(ctx context.Context, client *serp.Client, engineName serp.EngineName, query string, opts serp.SearchOptions) {
	results, err := client.Search(ctx, engineName, query, opts)
	if err != nil {
		fmt.Printf("Error searching %s (Page %d): %v\n", engineName, opts.Page, err)
		return
	}

	for i, res := range results {
		fmt.Printf("%d. %s\n", (opts.Page-1)*10+i+1, res.Title)
		fmt.Printf("   URL: %s\n", res.URL)
		fmt.Printf("   Snippet: %s\n\n", res.Snippet)
	}
}
