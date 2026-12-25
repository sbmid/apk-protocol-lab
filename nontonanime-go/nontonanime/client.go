package nontonanime

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	BaseURL   = "https://nontonanime.id"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	epArrayRe  = regexp.MustCompile(`const allEpisodes = (\[[\s\S]*?\]);`)
	ogTitleRe  = regexp.MustCompile(`(?i)<meta property="og:title" content="Nonton (.+?) Subtitle Indonesia"`)
	descRe     = regexp.MustCompile(`(?i)<meta name="description" content="([^"]+)"`)
	streamV2Re = regexp.MustCompile(`/stream/v2/([A-Za-z0-9+/=]+)`)
)

type DownloadLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Episode struct {
	ID            any            `json:"id"`
	Number        float64        `json:"number"`
	Title         string         `json:"title,omitempty"`
	Thumbnail     string         `json:"thumbnail,omitempty"`
	Duration      any            `json:"duration,omitempty"`
	AirDate       string         `json:"airDate,omitempty"`
	Views         any            `json:"views,omitempty"`
	RequiredRole  string         `json:"requiredRole,omitempty"`
	URL           string         `json:"url"`
	Downloads     []DownloadLink `json:"downloads,omitempty"`
}

type StreamServer struct {
	Name      string `json:"name"`
	EmbedURL  string `json:"embedUrl"`
	DirectURL string `json:"directUrl,omitempty"`
	Format    string `json:"format"`
	Host      string `json:"host,omitempty"`
}

type DetailResult struct {
	Slug              string `json:"slug"`
	Title             string `json:"title"`
	URL               string `json:"url"`
	Synopsis          string `json:"synopsis,omitempty"`
	EpisodesAvailable int    `json:"episodesAvailable"`
}

type StreamResult struct {
	Slug    string         `json:"slug"`
	Episode Episode        `json:"episode"`
	Servers []StreamServer `json:"servers"`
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

func parseRawEpisodes(html string) []map[string]any {
	m := epArrayRe.FindStringSubmatch(html)
	if len(m) < 2 {
		return nil
	}
	var out []map[string]any
	if err := json.Unmarshal([]byte(m[1]), &out); err != nil {
		return nil
	}
	return out
}

func strField(m map[string]any, key string) string {
	if s, ok := m[key].(string); ok {
		return s
	}
	return ""
}

func toEpisode(slug string, raw map[string]any) Episode {
	num, _ := raw["episode_number"].(float64)
	var dls []DownloadLink
	for i := 1; i <= 6; i++ {
		lbl := strField(raw, fmt.Sprintf("download_label_%d", i))
		u := strField(raw, fmt.Sprintf("download_url_%d", i))
		if lbl != "" && u != "" {
			dls = append(dls, DownloadLink{Label: lbl, URL: u})
		}
	}
	return Episode{
		ID:           raw["id"],
		Number:       num,
		Title:        strField(raw, "title"),
		Thumbnail:    strField(raw, "thumbnail"),
		Duration:     raw["duration"],
		AirDate:      strField(raw, "air_date"),
		Views:        raw["views"],
		RequiredRole: strField(raw, "required_role"),
		URL:          fmt.Sprintf("%s/%s-episode-%v", BaseURL, slug, num),
		Downloads:    dls,
	}
}

func decodeDirectURL(embedURL string) string {
	m := streamV2Re.FindStringSubmatch(embedURL)
	if len(m) < 2 {
		return ""
	}
	dec, err := base64.StdEncoding.DecodeString(m[1])
	if err != nil {
		return ""
	}
	decoded := string(dec)
	if nested := streamV2Re.FindStringSubmatch(decoded); len(nested) > 1 {
		if dec2, err := base64.StdEncoding.DecodeString(nested[1]); err == nil {
			decoded = string(dec2)
		}
	}
	if strings.HasPrefix(decoded, "http://") || strings.HasPrefix(decoded, "https://") {
		return decoded
	}
	return ""
}

func Detail(slug string) (*DetailResult, error) {
	html, err := fetchHTML("/anime/" + url.PathEscape(strings.TrimSpace(slug)))
	if err != nil {
		return nil, err
	}
	title := slug
	if m := ogTitleRe.FindStringSubmatch(html); len(m) > 1 {
		title = m[1]
	}
	synopsis := ""
	if m := descRe.FindStringSubmatch(html); len(m) > 1 {
		synopsis = m[1]
	}
	eps := parseRawEpisodes(html)
	return &DetailResult{
		Slug:              slug,
		Title:             title,
		URL:               BaseURL + "/anime/" + slug,
		Synopsis:          synopsis,
		EpisodesAvailable: len(eps),
	}, nil
}

func Episodes(slug string) ([]Episode, error) {
	html, err := fetchHTML("/anime/" + url.PathEscape(strings.TrimSpace(slug)))
	if err != nil {
		return nil, err
	}
	raws := parseRawEpisodes(html)
	out := make([]Episode, 0, len(raws))
	for _, r := range raws {
		out = append(out, toEpisode(slug, r))
	}
	return out, nil
}

func Stream(slug string, episodeNumber float64) (*StreamResult, error) {
	html, err := fetchHTML("/anime/" + url.PathEscape(strings.TrimSpace(slug)))
	if err != nil {
		return nil, err
	}
	var target map[string]any
	for _, r := range parseRawEpisodes(html) {
		if n, _ := r["episode_number"].(float64); n == episodeNumber {
			target = r
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("NOT_FOUND: episode %v not found for %s", episodeNumber, slug)
	}
	var servers []StreamServer
	for i := 1; i <= 3; i++ {
		embedKey := "video_url"
		if i > 1 {
			embedKey = fmt.Sprintf("video_url%d", i)
		}
		embedURL := strField(target, embedKey)
		if embedURL == "" {
			continue
		}
		name := strField(target, fmt.Sprintf("server%d_name", i))
		if name == "" {
			name = fmt.Sprintf("HD-%d", i)
		}
		direct := decodeDirectURL(embedURL)
		format := "embed"
		hostSrc := embedURL
		if direct != "" {
			format = "mp4"
			hostSrc = direct
		}
		host := ""
		if u, err := url.Parse(hostSrc); err == nil {
			host = u.Hostname()
		}
		servers = append(servers, StreamServer{
			Name:      name,
			EmbedURL:  embedURL,
			DirectURL: direct,
			Format:    format,
			Host:      host,
		})
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("NOT_LIVE: no stream server published for %s episode %v", slug, episodeNumber)
	}
	return &StreamResult{
		Slug:    slug,
		Episode: toEpisode(slug, target),
		Servers: servers,
	}, nil
}
