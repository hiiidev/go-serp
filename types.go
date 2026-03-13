package serp

// EngineName defines the type for search engine identifiers.
type EngineName string

const (
	EngineDuckDuckGo EngineName = "DuckDuckGo"
	EngineBing       EngineName = "Bing"
	EngineYandex     EngineName = "Yandex"
	EngineBrave      EngineName = "Brave"
	EngineSearX      EngineName = "SearX"
)

// Result represents a single search result.
type Result struct {
	Title   string
	URL     string
	Snippet string
}

// SearchOptions represents options for a search query.
type SearchOptions struct {
	Page int // 1-indexed page number. Default is 1.
}
