package cnn

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	BaseURL   = "https://www.cnnindonesia.com"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	tagRe      = regexp.MustCompile(`<[^>]+>`)
	spaceRe    = regexp.MustCompile(`\s+`)
)

var Channels = []string{
	"nasional", "internasional", "ekonomi", "olahraga", "teknologi",
	"hiburan", "gaya-hidup", "tv", "edukasi", "otomotif",
}

type RSSItem struct {
	Title       string `xml:"title" json:"title"`
	URL         string `xml:"link" json:"url"`
	PublishedAt string `xml:"pubDate" json:"publishedAt"`
	Summary     string `xml:"description" json:"summary"`
	Enclosure   struct {
		URL string `xml:"url,attr"`
	} `xml:"enclosure" json:"-"`
	Image string `json:"image,omitempty"`
}

type RSSFeed struct {
	URL   string    `json:"url"`
	Total int       `json:"total"`
	Items []RSSItem `json:"items"`
}

type SitemapItem struct {
	URL     string `xml:"loc" json:"url"`
	LastMod string `xml:"lastmod" json:"lastmod,omitempty"`
}

type SitemapResult struct {
	Total int           `json:"total"`
	Items []SitemapItem `json:"items"`
}

func clean(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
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

func RSS(channel string) (*RSSFeed, error) {
	target := BaseURL + "/rss"
	if ch := strings.ToLower(strings.TrimSpace(channel)); ch != "" {
		target = BaseURL + "/" + ch + "/rss"
	}
	raw, err := fetch(target)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Channel struct {
			Items []RSSItem `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	for i := range doc.Channel.Items {
		doc.Channel.Items[i].Title = clean(doc.Channel.Items[i].Title)
		doc.Channel.Items[i].Summary = clean(doc.Channel.Items[i].Summary)
		doc.Channel.Items[i].Image = doc.Channel.Items[i].Enclosure.URL
	}
	return &RSSFeed{
		URL:   target,
		Total: len(doc.Channel.Items),
		Items: doc.Channel.Items,
	}, nil
}

func Sitemap() (*SitemapResult, error) {
	raw, err := fetch(BaseURL + "/sitemap.xml")
	if err != nil {
		return nil, err
	}
	var doc struct {
		Sitemaps []SitemapItem `xml:"sitemap"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	for i := range doc.Sitemaps {
		doc.Sitemaps[i].URL = strings.TrimSpace(doc.Sitemaps[i].URL)
		doc.Sitemaps[i].LastMod = strings.TrimSpace(doc.Sitemaps[i].LastMod)
	}
	return &SitemapResult{Total: len(doc.Sitemaps), Items: doc.Sitemaps}, nil
}
