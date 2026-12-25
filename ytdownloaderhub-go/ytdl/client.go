package ytdl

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
	BaseURL   = "https://ytdownloaderhub.com"
	userAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	jobIDRe    = regexp.MustCompile(`^[a-f0-9]{32}$`)
)

type Option struct {
	FormatID      string  `json:"format_id"`
	Label         string  `json:"label"`
	Kind          string  `json:"kind,omitempty"`
	Ext           string  `json:"ext,omitempty"`
	QualityLabel  string  `json:"quality_label,omitempty"`
	Resolution    string  `json:"resolution,omitempty"`
	QualityHeight int     `json:"quality_height,omitempty"`
	HasAudio      *bool   `json:"has_audio,omitempty"`
	Filesize      int64   `json:"filesize,omitempty"`
	FilesizeMb    float64 `json:"filesize_mb,omitempty"`
}

type InfoResult struct {
	Platform  string   `json:"platform"`
	Title     string   `json:"title"`
	Uploader  string   `json:"uploader"`
	Duration  any      `json:"duration,omitempty"`
	Thumbnail string   `json:"thumbnail,omitempty"`
	Options   []Option `json:"options"`
}

type Job struct {
	ID              string  `json:"id"`
	Status          string  `json:"status"`
	Stage           string  `json:"stage,omitempty"`
	Progress        any     `json:"progress,omitempty"`
	QueuePosition   any     `json:"queue_position,omitempty"`
	Filename        string  `json:"filename,omitempty"`
	Filesize        int64   `json:"filesize,omitempty"`
	FilesizeMb      float64 `json:"filesize_mb,omitempty"`
	DownloadedBytes int64   `json:"downloaded_bytes,omitempty"`
	DownloadURL     string  `json:"download_url,omitempty"`
	Error           string  `json:"error,omitempty"`
}

func doJSON(method, path string, body any) (map[string]any, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, BaseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Origin", BaseURL)
	req.Header.Set("Referer", BaseURL+"/")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("HTTP %d: invalid JSON response", resp.StatusCode)
	}
	if ok, exists := data["ok"].(bool); exists && !ok {
		msg, _ := data["error"].(string)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("YTDownloaderHub_NOT_LIVE: %s", msg)
	}
	if resp.StatusCode >= 400 {
		msg, _ := data["error"].(string)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("YTDownloaderHub_NOT_LIVE: %s", msg)
	}
	return data, nil
}

func Health() (map[string]any, error) {
	return doJSON("GET", "/health", nil)
}

func Info(targetURL string) (*InfoResult, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		return nil, fmt.Errorf("BAD_URL: valid HTTPS video URL is required")
	}
	data, err := doJSON("POST", "/api/info", map[string]string{"url": u})
	if err != nil {
		return nil, err
	}
	b, _ := json.Marshal(data)
	var out InfoResult
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func normalizeJob(raw any) (*Job, error) {
	b, _ := json.Marshal(raw)
	var j Job
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, err
	}
	if j.DownloadURL != "" && strings.HasPrefix(j.DownloadURL, "/") {
		j.DownloadURL = BaseURL + j.DownloadURL
	}
	return &j, nil
}

func StartDownload(targetURL, formatID string) (*Job, error) {
	if formatID == "" {
		return nil, fmt.Errorf("BAD_FORMAT: formatId is required")
	}
	data, err := doJSON("POST", "/api/download", map[string]string{
		"url":       strings.TrimSpace(targetURL),
		"format_id": formatID,
	})
	if err != nil {
		return nil, err
	}
	return normalizeJob(data["job"])
}

func JobStatus(id string) (*Job, error) {
	if !jobIDRe.MatchString(id) {
		return nil, fmt.Errorf("BAD_JOB: job id must be 32 hex chars")
	}
	data, err := doJSON("GET", "/api/jobs/"+id, nil)
	if err != nil {
		return nil, err
	}
	return normalizeJob(data["job"])
}

func CancelJob(id string) (*Job, error) {
	if !jobIDRe.MatchString(id) {
		return nil, fmt.Errorf("BAD_JOB: job id must be 32 hex chars")
	}
	data, err := doJSON("DELETE", "/api/jobs/"+id, nil)
	if err != nil {
		return nil, err
	}
	if j, ok := data["job"]; ok && j != nil {
		return normalizeJob(j)
	}
	return &Job{ID: id, Status: "cancelled"}, nil
}

func WaitJob(id string, timeout, interval time.Duration) (*Job, error) {
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		j, err := JobStatus(id)
		if err != nil {
			return nil, err
		}
		if j.Status == "completed" {
			return j, nil
		}
		if j.Status == "failed" || j.Status == "cancelled" || j.Status == "expired" {
			return nil, fmt.Errorf("job %s: %s", j.Status, j.Error)
		}
		time.Sleep(interval)
	}
	return nil, fmt.Errorf("TIMEOUT: job %s not finished", id)
}

func FileURL(id string) (string, error) {
	if !jobIDRe.MatchString(id) {
		return "", fmt.Errorf("BAD_JOB: job id must be 32 hex chars")
	}
	return BaseURL + "/api/files/" + id, nil
}
