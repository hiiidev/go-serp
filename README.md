# go-serp

[![Go Version](https://img.shields.io/badge/go-1.25+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)

[English](#english) | [中文](#中文)

---

<a name="english"></a>

## English

Go SERP (Search Engine Results Page) SDK. Scrapes results from multiple search engines using pure HTTP + HTML parsing.

### Supported Engines

| Engine        | Pagination              | Notes                       |
| ------------- | ----------------------- | --------------------------- |
| DuckDuckGo    | ✅ `vqd` stateful cache | Token may expire            |
| Bing          | ✅ `first` parameter    |                             |
| Yandex        | ✅ `p` parameter        | Often triggers CAPTCHA      |
| Brave Search  | ✅ `offset` parameter   |                             |
| SearX/SearXNG | ✅ `pageno` parameter   | Public instances may rate-limit; self-hosting recommended |

### Install

```bash
go get github.com/hiiidev/go-serp
```

### Quick Start

#### Multi-Engine Client

```go
client := serp.NewClient(serp.ClientOptions{Timeout: 10 * time.Second})
client.Register(engines.NewDuckDuckGo())
client.Register(engines.NewBing())
client.Register(engines.NewYandex())
client.Register(engines.NewBrave())
client.Register(engines.NewSearX("https://searx.be"))

results, err := client.Search(ctx, serp.EngineBing, "golang", serp.SearchOptions{Page: 2})
```

#### Single-Engine Client (simpler API)

```go
svc := serp.NewEngineClient(engines.NewDuckDuckGo(), serp.ClientOptions{})
results, err := svc.Search(ctx, "golang", serp.SearchOptions{Page: 2})
```

### Custom Engine

```go
type MyEngine struct{}

func (e *MyEngine) Name() serp.EngineName { return "MyEngine" }

func (e *MyEngine) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
    body, err := httpClient.Get(ctx, "https://myengine.com/search?q=" + url.QueryEscape(query))
    // ... parse with goquery
}
```

### Disclaimer

> [!CAUTION]
> **Legal & Ethical Risks**
> Scraping search engines without permission may violate their Terms of Service. Use this SDK responsibly, only for personal research or use cases where scraping is explicitly allowed. The authors are not responsible for misuse, account bans, or IP blocks caused by using this library.

> [!WARNING]
> **Anti-Bot Detection**
> Search engines actively detect and block scrapers. Results may be empty or blocked if requests are too frequent. Consider:
>
> - Adding delays between requests
> - Rotating `User-Agent` strings
> - Using residential proxies for production-scale use
> - DuckDuckGo's `vqd` token may expire — if pagination fails, re-run from page 1

---

<a name="中文"></a>

## 中文

Go 语言 SERP SDK，通过纯 HTTP + HTML 解析抓取多个搜索引擎结果。

### 支持引擎

| 引擎          | 分页              | 备注                   |
| ------------- | ----------------- | ---------------------- |
| DuckDuckGo    | ✅ `vqd` 状态缓存 | Token 可能过期         |
| Bing          | ✅ `first` 参数   |                        |
| Yandex        | ✅ `p` 参数       | 极易触发人机验证       |
| Brave Search  | ✅ `offset` 参数  |                        |
| SearX/SearXNG | ✅ `pageno` 参数  | 公共实例容易限流，建议自建 |

### 安装

```bash
go get github.com/hiiidev/go-serp
```

### 快速开始

#### 多引擎客户端

```go
client := serp.NewClient(serp.ClientOptions{Timeout: 10 * time.Second})
client.Register(engines.NewDuckDuckGo())
client.Register(engines.NewBing())
client.Register(engines.NewYandex())
client.Register(engines.NewBrave())
client.Register(engines.NewSearX("https://searx.be"))

results, err := client.Search(ctx, serp.EngineBing, "golang", serp.SearchOptions{Page: 2})
```

#### 单引擎客户端（更简洁的 API）

```go
svc := serp.NewEngineClient(engines.NewDuckDuckGo(), serp.ClientOptions{})
results, err := svc.Search(ctx, "golang", serp.SearchOptions{Page: 2})
```

### 自定义引擎

```go
type MyEngine struct{}

func (e *MyEngine) Name() serp.EngineName { return "MyEngine" }

func (e *MyEngine) Search(ctx context.Context, httpClient *serp.HTTPClient, query string, opts serp.SearchOptions) ([]serp.Result, error) {
    body, err := httpClient.Get(ctx, "https://myengine.com/search?q=" + url.QueryEscape(query))
    // ... 使用 goquery 解析 HTML
}
```

### 风险提示

> [!CAUTION]
> **法律与合规风险**
> 未经授权爬取搜索引擎可能违反其服务条款（ToS）。请仅用于个人研究或明确允许的场景。作者不对由此引发的封号、封 IP 等后果负责。

> [!WARNING]
> **反爬风险**
> 搜索引擎会主动检测并封锁爬虫行为。请求过于频繁可能导致返回空结果或被封锁。
>
> 建议：
> - 请求之间添加适当延迟
> - 轮换 `User-Agent`
> - 生产使用时考虑代理
> - DuckDuckGo 的 `vqd` Token 可能会过期，翻页失败时请从第一页重新开始

## License

MIT License
