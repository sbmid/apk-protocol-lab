package animeplay

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	BaseURL   = "https://anime-play.com"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	titleRe    = regexp.MustCompile(`(?i)<title>Nonton (.+?) Sub Indo`)
	epLinkRe   = regexp.MustCompile(`aria-label="([^"]*Episode (\d+)[^"]*)" title="Episode \d+" href="/([^"]+)/episode-(\d+)"`)
	sourceRe   = regexp.MustCompile(`\{"id":"[a-f0-9]+","label":"([^"]+)","quality":"([^"]+)","mode":"([^"]+)","url":"([^"]+)"(?:,"worker":(true))?\}`)
	epTitleRe  = regexp.MustCompile(`<h2>([^<]*Episode \d+)</h2>`)
	scoreRe    = regexp.MustCompile(`([\d.]+) / 10 Skor`)
)

type Source struct {
	Label   string `json:"label"`
	Quality string `json:"quality"`
	Mode    string `json:"mode"`
	URL     string `json:"url"`
	Worker  bool   `json:"worker,omitempty"`
}

type StreamResult struct {
	Slug      string   `json:"slug"`
	Episode   int      `json:"episode"`
	Title     string   `json:"title"`
	Servers   []Source `json:"servers"`
	Embeds    []Source `json:"embeds"`
	Downloads []Source `json:"downloads"`
	URL       string   `json:"url"`
}

type DetailResult struct {
	Slug         string `json:"slug"`
	Title        string `json:"title"`
	Score        string `json:"score,omitempty"`
	EpisodeCount int    `json:"episodeCount"`
	URL          string `json:"url"`
}

type RandomResult struct {
	Slug string `json:"slug"`
	URL  string `json:"url"`
}

func fetchHTML(path string) (string, error) {
	req, err := http.NewRequest("GET", BaseURL+path, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return "", fmt.Errorf("NOT_FOUND: %s", path)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d on %s", resp.StatusCode, path)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func Detail(slug string) (*DetailResult, error) {
	s := strings.TrimSpace(slug)
	if s == "" {
		return nil, fmt.Errorf("INVALID: slug is required")
	}
	html, err := fetchHTML("/" + url.PathEscape(s))
	if err != nil {
		return nil, err
	}
	title := s
	if m := titleRe.FindStringSubmatch(html); len(m) > 1 {
		title = m[1]
	}
	score := ""
	if m := scoreRe.FindStringSubmatch(html); len(m) > 1 {
		score = m[1]
	}
	eps := epLinkRe.FindAllStringSubmatch(html, -1)
	return &DetailResult{
		Slug:         s,
		Title:        title,
		Score:        score,
		EpisodeCount: len(eps),
		URL:          BaseURL + "/" + s,
	}, nil
}

func Stream(slug string, episode int) (*StreamResult, error) {
	s := strings.TrimSpace(slug)
	if s == "" {
		return nil, fmt.Errorf("INVALID: slug is required")
	}
	if episode <= 0 {
		episode = 1
	}
	path := fmt.Sprintf("/%s/episode-%d", url.PathEscape(s), episode)
	html, err := fetchHTML(path)
	if err != nil {
		return nil, err
	}
	title := ""
	if m := epTitleRe.FindStringSubmatch(html); len(m) > 1 {
		title = m[1]
	}
	unescaped := strings.ReplaceAll(strings.ReplaceAll(html, `\\"`, `"`), `\"`, `"`)
	var servers, embeds, downloads []Source
	for _, m := range sourceRe.FindAllStringSubmatch(unescaped, -1) {
		src := Source{
			Label:   m[1],
			Quality: m[2],
			Mode:    m[3],
			URL:     strings.ReplaceAll(m[4], `\/`, `/`),
			Worker:  m[5] == "true",
		}
		switch src.Mode {
		case "video":
			servers = append(servers, src)
		case "embed":
			embeds = append(embeds, src)
		case "external":
			downloads = append(downloads, src)
		}
	}
	if len(servers) == 0 && len(embeds) == 0 && len(downloads) == 0 {
		return nil, fmt.Errorf("NOT_LIVE: no stream sources found for %s episode %d", s, episode)
	}
	return &StreamResult{
		Slug:      s,
		Episode:   episode,
		Title:     title,
		Servers:   servers,
		Embeds:    embeds,
		Downloads: downloads,
		URL:       BaseURL + path,
	}, nil
}

func Random() (*RandomResult, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest("GET", BaseURL+"/api/random", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	loc := resp.Header.Get("Location")
	if loc == "" {
		return nil, fmt.Errorf("NOT_LIVE: /api/random returned HTTP %d without redirect", resp.StatusCode)
	}
	slug := strings.TrimPrefix(strings.SplitN(strings.SplitN(loc, "?", 2)[0], "#", 2)[0], "/")
	fullURL := loc
	if !strings.HasPrefix(fullURL, "http") {
		fullURL = BaseURL + loc
	}
	return &RandomResult{Slug: slug, URL: fullURL}, nil
}
