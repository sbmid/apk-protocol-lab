package freemake

import (
	"crypto/rand"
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
	PageURL   = "https://m.freemake.com/free_video_downloader_keen/"
	APIBase   = "https://downloader.freemake.com/"
	userAgent = "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36"
)

var (
	httpClient   = &http.Client{Timeout: 60 * time.Second}
	idRe         = regexp.MustCompile(`^[\w-]{11}$`)
	countryRe    = regexp.MustCompile(`data-country-code="([A-Z]{2})"`)
	countryCache string
)

type Quality struct {
	Itag         int    `json:"itag"`
	Type         string `json:"type"`
	Format       string `json:"format,omitempty"`
	Quality      string `json:"quality,omitempty"`
	AudioBitrate int    `json:"audioBitrate,omitempty"`
	SizeBytes    int64  `json:"sizeBytes,omitempty"`
	URL          string `json:"url"`
	IsDash       bool   `json:"isDash"`
	HasHLS       bool   `json:"hasHls"`
}

type ResolveResult struct {
	Platform        string    `json:"platform"`
	VideoID         string    `json:"videoId"`
	Title           string    `json:"title"`
	DurationSeconds int       `json:"durationSeconds"`
	IsLive          bool      `json:"isLive"`
	Thumbnail       string    `json:"thumbnail,omitempty"`
	Step            string    `json:"step"`
	Qualities       []Quality `json:"qualities"`
	Note            string    `json:"note"`
}

type DownloadResult struct {
	Quality
	Title   string `json:"title"`
	VideoID string `json:"videoId"`
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func Platforms() []string {
	return []string{"youtube"}
}

func Formats() []string {
	return []string{"MP4", "M4A"}
}

func VideoID(input string) string {
	text := strings.TrimSpace(input)
	if idRe.MatchString(text) {
		return text
	}
	u, err := url.Parse(text)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	parts := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	if host == "youtu.be" {
		if len(parts) > 0 && idRe.MatchString(parts[0]) {
			return parts[0]
		}
		return ""
	}
	if host != "youtube.com" && host != "m.youtube.com" && host != "music.youtube.com" {
		return ""
	}
	if v := u.Query().Get("v"); idRe.MatchString(v) {
		return v
	}
	if len(parts) >= 2 {
		switch parts[0] {
		case "embed", "e", "shorts", "live", "v":
			if idRe.MatchString(parts[1]) {
				return parts[1]
			}
		}
	}
	return ""
}

func DetectPlatform(input string) string {
	if VideoID(input) != "" {
		return "youtube"
	}
	return ""
}

func detectCountry() string {
	if countryCache != "" {
		return countryCache
	}
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequest("GET", PageURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", userAgent)
		if resp, err := client.Do(req); err == nil {
			defer resp.Body.Close()
			if raw, err := io.ReadAll(resp.Body); err == nil {
				if m := countryRe.FindSubmatch(raw); len(m) > 1 {
					countryCache = string(m[1])
					return countryCache
				}
			}
		}
	}
	countryCache = "US"
	return countryCache
}

type apiResponse struct {
	VideoID  string `json:"videoId"`
	Status   string `json:"status"`
	MetaInfo struct {
		Title         string `json:"title"`
		Duration      int    `json:"duration"`
		IsLive        bool   `json:"isLive"`
		ThumbnailURLs struct {
			HQ      string `json:"hq"`
			MQ      string `json:"mq"`
			Default string `json:"default"`
		} `json:"thumbnailUrls"`
	} `json:"metaInfo"`
	Qualities []struct {
		URL         string `json:"url"`
		Length      int64  `json:"length"`
		IsDash      bool   `json:"isDash"`
		HasHLS      bool   `json:"hasHls"`
		QualityInfo struct {
			Itag         int    `json:"itag"`
			Type         int    `json:"type"`
			Format       string `json:"format"`
			QualityLabel string `json:"qualityLabel"`
			AudioBitrate int    `json:"audioBitrate"`
		} `json:"qualityInfo"`
	} `json:"qualities"`
}

func fetchInfo(id, step, country string) (*apiResponse, error) {
	if country == "" {
		country = detectCountry()
	}
	target := fmt.Sprintf("%sapi/VideoInfo/%s/CascadeSteps/%s?atn=0", APIBase, id, step)
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", PageURL)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Analytics-Header", "UA-18256617-1")
	req.Header.Set("X-CF-Country", country)
	req.Header.Set("X-User-Browser", "Chrome")
	req.Header.Set("X-User-Platform", "Linux")
	req.Header.Set("X-User-Id", "")
	req.Header.Set("X-Session-Id", "-1")
	req.Header.Set("X-Request-Attempt", "0")
	req.Header.Set("X-Remote-Host", "m.freemake.com")
	req.Header.Set("X-Processing-Id", newUUID())
	req.Header.Set("X-Requested-With", "XMLHttpRequest")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("NOT_LIVE: Freemake API unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		code := "NOT_LIVE"
		if resp.StatusCode == 404 {
			code = "NOT_FOUND"
		}
		return nil, fmt.Errorf("%s: Freemake API returned HTTP %d", code, resp.StatusCode)
	}
	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("NOT_LIVE: invalid JSON from Freemake: %w", err)
	}
	return &data, nil
}

func Resolve(input string) (*ResolveResult, error) {
	id := VideoID(input)
	if id == "" {
		return nil, fmt.Errorf("UNSUPPORTED: only YouTube video URLs or IDs are supported")
	}
	var lastErr error
	for _, step := range []string{"fwd1", "fwd2"} {
		data, err := fetchInfo(id, step, "")
		if err != nil {
			lastErr = err
			continue
		}
		if data.VideoID != id {
			lastErr = fmt.Errorf("NOT_LIVE: mismatched videoId in response")
			continue
		}
		var qualities []Quality
		for _, item := range data.Qualities {
			if item.URL == "" {
				continue
			}
			qi := item.QualityInfo
			isAudio := qi.Type == 3
			typ := "video"
			label := qi.QualityLabel
			if isAudio {
				typ = "audio"
				if label == "" && qi.AudioBitrate > 0 {
					label = fmt.Sprintf("%dkbps", qi.AudioBitrate)
				}
			}
			qualities = append(qualities, Quality{
				Itag:         qi.Itag,
				Type:         typ,
				Format:       strings.ToUpper(qi.Format),
				Quality:      label,
				AudioBitrate: qi.AudioBitrate,
				SizeBytes:    item.Length,
				URL:          item.URL,
				IsDash:       item.IsDash,
				HasHLS:       item.HasHLS,
			})
		}
		if data.Status != "Success" || len(qualities) == 0 {
			lastErr = fmt.Errorf("NOT_LIVE: Freemake failed to resolve video (status: %s)", data.Status)
			continue
		}
		thumb := data.MetaInfo.ThumbnailURLs.HQ
		if thumb == "" {
			thumb = data.MetaInfo.ThumbnailURLs.MQ
		}
		if thumb == "" {
			thumb = data.MetaInfo.ThumbnailURLs.Default
		}
		return &ResolveResult{
			Platform:        "youtube",
			VideoID:         id,
			Title:           data.MetaInfo.Title,
			DurationSeconds: data.MetaInfo.Duration,
			IsLive:          data.MetaInfo.IsLive,
			Thumbnail:       thumb,
			Step:            step,
			Qualities:       qualities,
			Note:            "Temporary IP-bound googlevideo URLs; video and audio streams are separate (no merged MP3).",
		}, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("NOT_LIVE: Freemake failed to resolve video")
	}
	return nil, lastErr
}

func DownloadURL(input, quality string) (*DownloadResult, error) {
	res, err := Resolve(input)
	if err != nil {
		return nil, err
	}
	wanted := strings.ToLower(strings.TrimSpace(quality))
	var video, audio []Quality
	for _, q := range res.Qualities {
		if q.Type == "audio" {
			audio = append(audio, q)
		} else {
			video = append(video, q)
		}
	}
	var picked *Quality
	if wanted == "audio" || wanted == "mp3" || wanted == "m4a" || strings.HasSuffix(wanted, "kbps") {
		for i := range audio {
			if strings.ToLower(audio[i].Quality) == wanted {
				picked = &audio[i]
				break
			}
		}
		if picked == nil && len(audio) > 0 {
			picked = &audio[0]
		}
	} else if wanted != "" {
		for i := range video {
			if strings.ToLower(video[i].Quality) == wanted {
				picked = &video[i]
				break
			}
		}
		if picked == nil {
			return nil, fmt.Errorf("NOT_FOUND: quality %s not available", quality)
		}
	} else if len(video) > 0 {
		picked = &video[0]
	} else if len(audio) > 0 {
		picked = &audio[0]
	}
	if picked == nil {
		return nil, fmt.Errorf("NOT_LIVE: no download URL returned")
	}
	return &DownloadResult{Quality: *picked, Title: res.Title, VideoID: res.VideoID}, nil
}
