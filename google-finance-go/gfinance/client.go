package gfinance

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"

var httpClient = &http.Client{Timeout: 20 * time.Second}

type NewsItem struct {
	Title       string `xml:"title" json:"title"`
	URL         string `xml:"link" json:"url"`
	PublishedAt string `xml:"pubDate" json:"publishedAt"`
	Source      string `xml:"source" json:"source,omitempty"`
}

type NewsResult struct {
	Query string     `json:"query"`
	Total int        `json:"total"`
	Items []NewsItem `json:"items"`
}

type SuggestionsResult struct {
	Query       string   `json:"query"`
	Suggestions []string `json:"suggestions"`
}

func QuoteURL(symbol, exchange string) string {
	sym := strings.ToUpper(strings.TrimSpace(symbol))
	ex := strings.ToUpper(strings.TrimSpace(exchange))
	if ex != "" {
		return "https://www.google.com/finance/quote/" + sym + ":" + ex
	}
	return "https://www.google.com/finance/quote/" + sym
}

func fetch(target string) ([]byte, error) {
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d on %s", resp.StatusCode, target)
	}
	return io.ReadAll(resp.Body)
}

func News(query string, limit int) (*NewsResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("INVALID_INPUT: query is required")
	}
	target := "https://news.google.com/rss/search?q=" + url.QueryEscape(q) + "&hl=en-US&gl=US&ceid=US:en"
	raw, err := fetch(target)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Channel struct {
			Items []NewsItem `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	items := doc.Channel.Items
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return &NewsResult{Query: q, Total: len(items), Items: items}, nil
}

func SearchSuggestions(query string) (*SuggestionsResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("INVALID_INPUT: query is required")
	}
	target := "https://suggestqueries.google.com/complete/search?client=firefox&q=" + url.QueryEscape(q)
	raw, err := fetch(target)
	if err != nil {
		return nil, err
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err != nil || len(arr) < 2 {
		return nil, fmt.Errorf("invalid suggestion response")
	}
	var sug []string
	if err := json.Unmarshal(arr[1], &sug); err != nil {
		return nil, err
	}
	return &SuggestionsResult{Query: q, Suggestions: sug}, nil
}
