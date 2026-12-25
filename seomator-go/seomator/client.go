package seomator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	BaseURL              = "https://seomator.com"
	SchemaProfileVersion = "2026-06-27"
	userAgent            = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	nonSlugRe  = regexp.MustCompile(`[^a-z0-9]+`)
)

type ToolInfo struct {
	Name string `json:"name"`
	Live bool   `json:"live"`
}

func Tools() []ToolInfo {
	return []ToolInfo{
		{"domain-authority", true}, {"page-authority", true}, {"backlink-summary", true},
		{"keyword-suggestions", true}, {"keyword-competition", true}, {"ranked-keywords", true},
		{"organic-traffic", true}, {"google-serp", true}, {"bing-serp", true},
		{"youtube-serp", true}, {"google-ai-overview", true}, {"google-ai-mode", true},
		{"ai-brand-visibility", true}, {"meta-tags", true}, {"redirect-chain", true},
		{"bulk-status", true}, {"link-analysis", true}, {"keyword-density", true},
		{"mobile-support", true}, {"robots", true}, {"sitemap-finder", true},
		{"crawlability", true}, {"fetch-as-google", true}, {"schema-generate", true},
		{"slug-generator", true},
	}
}

func CallTool(name string, payload map[string]any) (map[string]any, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", BaseURL+"/api/tools/"+name, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Origin", BaseURL)
	req.Header.Set("Referer", BaseURL+"/")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == 429 {
		return nil, fmt.Errorf("DAILY_LIMIT: %s", strings.TrimSpace(string(raw)))
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d on %s: %s", resp.StatusCode, name, strings.TrimSpace(string(raw)))
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func DomainAuthority(domain string) (map[string]any, error) {
	return CallTool("domain-authority", map[string]any{"domain": strings.TrimSpace(domain)})
}

func PageAuthority(targetURL string) (map[string]any, error) {
	return CallTool("page-authority", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func BacklinkSummary(target string) (map[string]any, error) {
	return CallTool("backlink-summary", map[string]any{"target": strings.TrimSpace(target)})
}

func KeywordSuggestions(keyword string, locCode int, lang string) (map[string]any, error) {
	if locCode == 0 {
		locCode = 2840
	}
	if lang == "" {
		lang = "en"
	}
	return CallTool("keyword-suggestions", map[string]any{
		"keyword": strings.TrimSpace(keyword), "locationCode": locCode, "languageCode": lang,
	})
}

func KeywordCompetition(keyword string, locCode int, lang string) (map[string]any, error) {
	if locCode == 0 {
		locCode = 2840
	}
	if lang == "" {
		lang = "en"
	}
	return CallTool("keyword-competition", map[string]any{
		"keyword": strings.TrimSpace(keyword), "locationCode": locCode, "languageCode": lang,
	})
}

func RankedKeywords(target string, locCode int, lang string) (map[string]any, error) {
	if locCode == 0 {
		locCode = 2840
	}
	if lang == "" {
		lang = "en"
	}
	return CallTool("ranked-keywords", map[string]any{
		"target": strings.TrimSpace(target), "locationCode": locCode, "languageCode": lang,
	})
}

func OrganicTraffic(target string, locCode int, lang string) (map[string]any, error) {
	if locCode == 0 {
		locCode = 2840
	}
	if lang == "" {
		lang = "en"
	}
	return CallTool("organic-traffic", map[string]any{
		"target": strings.TrimSpace(target), "locationCode": locCode, "languageCode": lang,
	})
}

func GoogleSERP(keyword string, depth int) (map[string]any, error) {
	if depth <= 0 {
		depth = 10
	}
	return CallTool("google-serp", map[string]any{
		"keyword": strings.TrimSpace(keyword), "locationCode": 2840, "languageCode": "en", "device": "desktop", "depth": depth,
	})
}

func BingSERP(keyword string, depth int) (map[string]any, error) {
	if depth <= 0 {
		depth = 10
	}
	return CallTool("bing-serp", map[string]any{
		"keyword": strings.TrimSpace(keyword), "locationCode": 2840, "languageCode": "en", "device": "desktop", "depth": depth,
	})
}

func YouTubeSERP(keyword string) (map[string]any, error) {
	return CallTool("youtube-serp", map[string]any{
		"keyword": strings.TrimSpace(keyword), "locationCode": 2840, "languageCode": "en",
	})
}

func GoogleAIOverview(keyword string) (map[string]any, error) {
	return CallTool("google-ai-overview", map[string]any{
		"keyword": strings.TrimSpace(keyword), "locationCode": 2840, "languageCode": "en",
	})
}

func GoogleAIMode(keyword string) (map[string]any, error) {
	return CallTool("google-ai-mode", map[string]any{
		"keyword": strings.TrimSpace(keyword), "location_code": 2840, "language_code": "en",
	})
}

func AIBrandVisibility(brand string, limit int) (map[string]any, error) {
	if limit <= 0 {
		limit = 10
	}
	return CallTool("ai-brand-visibility", map[string]any{
		"brand": strings.TrimSpace(brand), "limit": limit,
	})
}

func MetaTags(targetURL string) (map[string]any, error) {
	return CallTool("meta-tags", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func RedirectChain(targetURL string) (map[string]any, error) {
	return CallTool("redirect-chain", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func HTTPHeaders(urls []string) (map[string]any, error) {
	return CallTool("bulk-status", map[string]any{"urls": urls})
}

func InternalLinks(targetURL string) (map[string]any, error) {
	return CallTool("link-analysis", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func KeywordDensity(targetURL string) (map[string]any, error) {
	return CallTool("keyword-density", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func MobileSupport(targetURL string) (map[string]any, error) {
	return CallTool("mobile-support", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func RobotsTxt(targetURL string) (map[string]any, error) {
	return CallTool("robots", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func SitemapFinder(targetURL string) (map[string]any, error) {
	return CallTool("sitemap-finder", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func Crawlability(targetURL string) (map[string]any, error) {
	return CallTool("crawlability", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func FetchAsGoogle(targetURL string) (map[string]any, error) {
	return CallTool("fetch-as-google", map[string]any{"url": strings.TrimSpace(targetURL)})
}

func SchemaGenerate(input string) (map[string]any, error) {
	return CallTool("schema-generate", map[string]any{
		"mode": "url", "input": strings.TrimSpace(input), "locale": "en", "profileVersion": SchemaProfileVersion,
	})
}

func SlugGenerator(text string) string {
	s := strings.ToLower(strings.TrimSpace(text))
	s = nonSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
