package ylnime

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
	BaseURL   = "https://ylnime.com"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	epRe       = regexp.MustCompile(`href=["'][^"']*[?&]episode=([^"'&]+)`)
	titleRe    = regexp.MustCompile(`(?i)<h1[^>]*>([\s\S]*?)</h1>`)
	tagRe      = regexp.MustCompile(`<[^>]+>`)
	spaceRe    = regexp.MustCompile(`\s+`)
)

type StreamServer struct {
	Resolution string `json:"resolution"`
	ProviderID any    `json:"providerId,omitempty"`
	ID         any    `json:"id,omitempty"`
	Server     string `json:"server"`
	Type       string `json:"type"`
	URL        string `json:"url"`
}

type StreamResult struct {
	Slug                 string         `json:"slug"`
	Episode              string         `json:"episode"`
	Resolution           string         `json:"resolution"`
	RequestedResolution  string         `json:"requestedResolution"`
	AvailableResolutions []string       `json:"availableResolutions"`
	NextEpisode          any            `json:"nextEpisode,omitempty"`
	PreviousEpisode      any            `json:"previousEpisode,omitempty"`
	Streams              []StreamServer `json:"streams"`
}

type DetailResult struct {
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	URL          string   `json:"url"`
	EpisodeCount int      `json:"episodeCount"`
	Episodes     []string `json:"episodes"`
}

func fetchText(target string) (string, error) {
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", BaseURL+"/")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d on %s", resp.StatusCode, target)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func plainLink(link string) string {
	if len(link) == 0 || link[0] != '~' {
		return link
	}
	decoded, err := base64.StdEncoding.DecodeString(link[1:])
	if err != nil {
		return link
	}
	for i, j := 0, len(decoded)-1; i < j; i, j = i+1, j-1 {
		decoded[i], decoded[j] = decoded[j], decoded[i]
	}
	return string(decoded)
}

func Detail(slug string) (*DetailResult, error) {
	s := strings.TrimSpace(slug)
	if s == "" {
		return nil, fmt.Errorf("INVALID_INPUT: slug is required")
	}
	target := BaseURL + "/?series=" + url.QueryEscape(s)
	html, err := fetchText(target)
	if err != nil {
		return nil, err
	}
	tm := titleRe.FindStringSubmatch(html)
	if len(tm) < 2 {
		return nil, fmt.Errorf("NOT_FOUND: anime not found: %s", s)
	}
	title := strings.TrimSpace(spaceRe.ReplaceAllString(tagRe.ReplaceAllString(tm[1], " "), " "))
	seen := map[string]bool{}
	var eps []string
	for _, m := range epRe.FindAllStringSubmatch(html, -1) {
		id := m[1]
		if !seen[id] {
			seen[id] = true
			eps = append(eps, id)
		}
	}
	if len(eps) == 0 {
		return nil, fmt.Errorf("NOT_FOUND: no episodes found for %s", s)
	}
	return &DetailResult{
		Slug:         s,
		Title:        title,
		URL:          target,
		EpisodeCount: len(eps),
		Episodes:     eps,
	}, nil
}

func Stream(slug, episodeID, resolution string) (*StreamResult, error) {
	s := strings.TrimSpace(slug)
	ep := strings.TrimSpace(episodeID)
	if s == "" || ep == "" {
		return nil, fmt.Errorf("INVALID_INPUT: slug and episodeID are required")
	}
	reso := strings.ToLower(strings.TrimSpace(resolution))
	if reso == "" {
		reso = "720p"
	}
	q := url.Values{
		"yl_ep_json": {"1"},
		"episode":    {ep},
		"series":     {s},
		"reso":       {reso},
	}
	raw, err := fetchText(BaseURL + "/index.php?" + q.Encode())
	if err != nil {
		return nil, err
	}
	var data struct {
		OK         bool     `json:"ok"`
		Episode    string   `json:"episode"`
		ResoDipakai string  `json:"reso_dipakai"`
		ResoDiminta string  `json:"reso_diminta"`
		ResoAda    []string `json:"reso_ada"`
		NextEp     any      `json:"next_ep"`
		PrevEp     any      `json:"prev_ep"`
		Streams    []struct {
			Reso    string `json:"reso"`
			Provide any    `json:"provide"`
			ID      any    `json:"id"`
			Link    string `json:"link"`
		} `json:"streams"`
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, err
	}
	if !data.OK || len(data.Streams) == 0 {
		return nil, fmt.Errorf("NOT_FOUND: no streams for %s (%s)", ep, reso)
	}
	out := make([]StreamServer, 0, len(data.Streams))
	for _, it := range data.Streams {
		uStr := plainLink(it.Link)
		server := "Server"
		if u, err := url.Parse(uStr); err == nil && u.Hostname() != "" {
			server = strings.TrimPrefix(u.Hostname(), "www.")
		}
		typ := "embed"
		low := strings.ToLower(uStr)
		if strings.Contains(low, ".m3u8") {
			typ = "hls"
		} else if strings.Contains(low, ".mp4") || strings.Contains(low, "/api/file/") {
			typ = "mp4"
		}
		rLabel := it.Reso
		if rLabel == "" {
			rLabel = data.ResoDipakai
		}
		out = append(out, StreamServer{
			Resolution: rLabel,
			ProviderID: it.Provide,
			ID:         it.ID,
			Server:     server,
			Type:       typ,
			URL:        uStr,
		})
	}
	return &StreamResult{
		Slug:                 s,
		Episode:              data.Episode,
		Resolution:           data.ResoDipakai,
		RequestedResolution:  data.ResoDiminta,
		AvailableResolutions: data.ResoAda,
		NextEpisode:          data.NextEp,
		PreviousEpisode:      data.PrevEp,
		Streams:              out,
	}, nil
}
