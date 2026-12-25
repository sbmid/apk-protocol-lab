package y2mate

import (
	"bytes"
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
	SiteURL = "https://real-y2mate.com"
	HubURL  = "https://hub.convert1s.com"
	MetaURL = "https://yt-meta.convert1s.com"
	DMCAURL = "https://dmca.ytmp3.gg"
	UA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	ytIDRe     = regexp.MustCompile(`^[\w-]{11}$`)
)

func doJSON(method, target string, body any) (map[string]any, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, target, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UA)
	req.Header.Set("Origin", SiteURL)
	req.Header.Set("Referer", SiteURL+"/")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("UPSTREAM: %s answered HTTP %d", target, resp.StatusCode)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("UPSTREAM: %s did not return valid JSON", target)
	}
	return out, nil
}

func VideoID(input string) string {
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

func VideoInfo(input string) (map[string]any, error) {
	id := VideoID(input)
	if id == "" {
		return nil, fmt.Errorf("NOT_FOUND: not a valid YouTube URL or ID")
	}
	target := "https://www.youtube.com/oembed?url=" + url.QueryEscape("https://www.youtube.com/watch?v="+id) + "&format=json"
	return doJSON("GET", target, nil)
}

func AppPolicy(input string) (map[string]any, error) {
	return doJSON("GET", HubURL+"/api/app-policy?url="+url.QueryEscape(input), nil)
}

func CheckBlocked(input string) (map[string]any, error) {
	return doJSON("GET", DMCAURL+"/api/check?url="+url.QueryEscape(input), nil)
}

func Search(query string) (map[string]any, error) {
	return doJSON("GET", MetaURL+"/search?q="+url.QueryEscape(strings.TrimSpace(query)), nil)
}

func Playlist(idOrURL string) (map[string]any, error) {
	id := strings.TrimSpace(idOrURL)
	if u, err := url.Parse(id); err == nil {
		if l := u.Query().Get("list"); l != "" {
			id = l
		}
	}
	if id == "" {
		return nil, fmt.Errorf("VALIDATION_ERROR: playlist ID or URL is required")
	}
	return doJSON("GET", MetaURL+"/playlist?id="+url.QueryEscape(id), nil)
}

func Resolve(input, outType, format, quality, bitrate string) (map[string]any, error) {
	if VideoID(input) == "" {
		return nil, fmt.Errorf("UNSUPPORTED: only YouTube URLs are supported")
	}
	if outType == "" {
		outType = "audio"
	}
	if format == "" {
		if outType == "video" {
			format = "mp4"
		} else {
			format = "mp3"
		}
	}
	output := map[string]any{"type": outType, "format": format}
	if quality != "" {
		output["quality"] = quality
	}
	body := map[string]any{
		"url":    input,
		"os":     "windows",
		"output": output,
	}
	if outType == "audio" {
		if bitrate == "" {
			bitrate = "128k"
		}
		body["audio"] = map[string]any{"bitrate": bitrate}
	}
	job, err := doJSON("POST", HubURL+"/api/download", body)
	if err != nil {
		return nil, err
	}
	if _, ok := job["downloadUrl"]; ok {
		return job, nil
	}
	statusURL, _ := job["statusUrl"].(string)
	if statusURL == "" {
		return nil, fmt.Errorf("NOT_LIVE: hub did not return downloadUrl or statusUrl")
	}
	deadline := time.Now().Add(180 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(1500 * time.Millisecond)
		st, err := doJSON("GET", statusURL, nil)
		if err != nil {
			continue
		}
		if _, ok := st["downloadUrl"]; ok {
			return st, nil
		}
		if s, _ := st["status"].(string); strings.EqualFold(s, "failed") || strings.EqualFold(s, "error") {
			return nil, fmt.Errorf("UPSTREAM: conversion job failed")
		}
	}
	return nil, fmt.Errorf("TIMEOUT: conversion job did not complete in time")
}
