package imagetools

import (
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
	BaseURL = "https://www.imagetools.org"
	APIBase = "https://api.imagetools.org"
	UA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	ytIDRe     = regexp.MustCompile(`^[\w-]{11}$`)
)

type ExtractedImage struct {
	Index     int    `json:"index"`
	URL       string `json:"url"`
	Filename  string `json:"filename,omitempty"`
	Extension string `json:"extension,omitempty"`
}

type ExtractResult struct {
	URL    string           `json:"url"`
	Title  string           `json:"title,omitempty"`
	Total  int              `json:"total"`
	Images []ExtractedImage `json:"images"`
}

type YouTubeThumbs struct {
	VideoID       string            `json:"videoId"`
	Thumbnails    map[string]string `json:"thumbnails"`
}

func ExtractImages(targetURL string) (*ExtractResult, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		return nil, fmt.Errorf("BAD_INPUT: URL is required")
	}
	endpoint := APIBase + "/api/extract-images?url=" + url.QueryEscape(u)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UA)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", BaseURL)
	req.Header.Set("Referer", BaseURL+"/")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("IMAGETOOLSORG_EXTRACT_FAILED: HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var res ExtractResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	if res.URL == "" {
		res.URL = u
	}
	if res.Total == 0 {
		res.Total = len(res.Images)
	}
	return &res, nil
}

func GalleryDownloader(targetURL string) (*ExtractResult, error)   { return ExtractImages(targetURL) }
func PinterestDownloader(targetURL string) (*ExtractResult, error) { return ExtractImages(targetURL) }
func RedditDownloader(targetURL string) (*ExtractResult, error)    { return ExtractImages(targetURL) }
func TwitterDownloader(targetURL string) (*ExtractResult, error)   { return ExtractImages(targetURL) }

func extractYouTubeID(input string) string {
	s := strings.TrimSpace(input)
	if ytIDRe.MatchString(s) {
		return s
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	if strings.Contains(strings.ToLower(u.Hostname()), "youtu.be") {
		id := strings.Trim(u.Path, "/")
		if ytIDRe.MatchString(id) {
			return id
		}
	}
	if v := u.Query().Get("v"); ytIDRe.MatchString(v) {
		return v
	}
	parts := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	if len(parts) >= 2 && ytIDRe.MatchString(parts[1]) {
		return parts[1]
	}
	return ""
}

func YouTubeThumbnail(urlOrID string) (*YouTubeThumbs, error) {
	id := extractYouTubeID(urlOrID)
	if id == "" {
		return nil, fmt.Errorf("BAD_INPUT: invalid YouTube URL or ID")
	}
	base := "https://img.youtube.com/vi/" + id + "/"
	return &YouTubeThumbs{
		VideoID: id,
		Thumbnails: map[string]string{
			"maxres": base + "maxresdefault.jpg",
			"sd":     base + "sddefault.jpg",
			"hq":     base + "hqdefault.jpg",
			"mq":     base + "mqdefault.jpg",
			"default": base + "default.jpg",
		},
	}, nil
}

func DownloadImage(imageURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", strings.TrimSpace(imageURL), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UA)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d downloading image", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}
