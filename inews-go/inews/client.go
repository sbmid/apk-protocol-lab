package inews

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	BaseURL   = "https://www.inews.id"
	userAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	Channels   = []string{"news", "inews-tv", "finance", "sport", "lifestyle", "travel", "otomotif", "techno", "multimedia", "regional"}
	Multimedia = []string{"video", "photo", "infografis", "short"}
	tagRe      = regexp.MustCompile(`<[^>]+>`)
	spaceRe    = regexp.MustCompile(`\s+`)
	locRe      = regexp.MustCompile(`<loc>([^<]+)</loc>`)
	audioRe    = regexp.MustCompile(`https://audio\.mncportal\.id/[^"' ]+\.mp3`)
)

type RSSItem struct {
	ID          string `xml:"idnews" json:"id,omitempty"`
	Title       string `xml:"title" json:"title"`
	URL         string `xml:"link" json:"url"`
	Description string `xml:"description" json:"description"`
	PublishedAt string `xml:"pubDate" json:"publishedAt"`
}

type RSSFeed struct {
	Channel string    `json:"channel,omitempty"`
	Count   int       `json:"count"`
	Items   []RSSItem `json:"items"`
}

type SitemapResult struct {
	Path  string   `json:"path,omitempty"`
	Count int      `json:"count"`
	URLs  []string `json:"urls"`
}

type StreamingInfo struct {
	Channel   string `json:"channel"`
	URL       string `json:"url"`
	EmbedURL  string `json:"embedUrl,omitempty"`
	StreamURL string `json:"streamUrl,omitempty"`
	Note      string `json:"note"`
}

type SearchResult struct {
	Keyword string           `json:"keyword"`
	Offset  int              `json:"offset"`
	Count   int              `json:"count"`
	Items   []map[string]any `json:"items"`
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if u, err := url.Parse(s); err == nil && u.Host != "" {
		s = u.Path
	}
	return strings.Trim(s, "/")
}

func clean(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

func fetch(path string) (string, error) {
	target := path
	if !strings.HasPrefix(path, "http") {
		target = BaseURL + path
	}
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/json,*/*")
	req.Header.Set("Referer", BaseURL+"/")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	body := string(raw)
	if resp.StatusCode == 403 && strings.Contains(strings.ToLower(body), "cloudflare") {
		return "", fmt.Errorf("INEWS_BLOCKED: Cloudflare 403 on %s", target)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d on %s", resp.StatusCode, target)
	}
	return body, nil
}

func RSS(channel string) (*RSSFeed, error) {
	path := "/feed"
	if channel != "" {
		path = "/feed/" + slugify(channel)
	}
	raw, err := fetch(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Channel struct {
			Items []RSSItem `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	for i := range doc.Channel.Items {
		doc.Channel.Items[i].Title = clean(doc.Channel.Items[i].Title)
		doc.Channel.Items[i].Description = clean(doc.Channel.Items[i].Description)
	}
	return &RSSFeed{
		Channel: channel,
		Count:   len(doc.Channel.Items),
		Items:   doc.Channel.Items,
	}, nil
}

func Sitemap(path string) (*SitemapResult, error) {
	target := "/sitemap.xml"
	if path != "" {
		target = "/" + slugify(path) + "/sitemap.xml"
	}
	raw, err := fetch(target)
	if err != nil {
		return nil, err
	}
	matches := locRe.FindAllStringSubmatch(raw, -1)
	urls := make([]string, 0, len(matches))
	for _, m := range matches {
		urls = append(urls, strings.TrimSpace(m[1]))
	}
	return &SitemapResult{Path: path, Count: len(urls), URLs: urls}, nil
}

func Search(keyword string, offset int, channel string) (*SearchResult, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return nil, fmt.Errorf("keyword is required")
	}
	q := url.Values{
		"q":      {kw},
		"offset": {fmt.Sprintf("%d", offset)},
	}
	if channel != "" {
		q.Set("channel", slugify(channel))
	}
	raw, err := fetch("/api/v1/search?" + q.Encode())
	if err != nil {
		return nil, err
	}
	var data struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, err
	}
	return &SearchResult{
		Keyword: kw,
		Offset:  offset,
		Count:   len(data.Data),
		Items:   data.Data,
	}, nil
}

func Audio(articleID string) ([]string, error) {
	raw, err := fetch("/audio/" + strings.TrimSpace(articleID))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range audioRe.FindAllString(raw, -1) {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out, nil
}

func Streaming(name string) (*StreamingInfo, error) {
	ch := slugify(name)
	if ch == "" {
		ch = "inews"
	}
	switch ch {
	case "inews":
		return &StreamingInfo{
			Channel:  ch,
			URL:      BaseURL + "/streaming/",
			EmbedURL: "https://embed.rctiplus.com/live/inews/inewsid",
			Note:     "Signed HLS behind embed is geo/IP-gated from non-ID egress",
		}, nil
	case "idxchannel":
		return &StreamingInfo{
			Channel: ch,
			URL:     BaseURL + "/streaming/idxchannel",
			Note:    "YouTube embed on page; fetch page for current embed ID",
		}, nil
	case "rcti", "mnctv", "gtv":
		return &StreamingInfo{
			Channel: ch,
			URL:     BaseURL + "/streaming/" + ch,
			Note:    "UNVERIFIED: live page is Cloudflare-gated from non-ID egress",
		}, nil
	default:
		return nil, fmt.Errorf("unknown streaming channel: %s", ch)
	}
}
