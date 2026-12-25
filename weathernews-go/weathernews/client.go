package weathernews

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	SiteURL   = "https://site.weathernews.jp"
	GVSURL    = "https://gvs.weathernews.jp"
	userAgent = "okhttp/4.12.0"
)

var httpClient = &http.Client{Timeout: 20 * time.Second}

func getJSON(target string) (map[string]any, error) {
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d on %s", resp.StatusCode, target)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func NewsTopics() (map[string]any, error) {
	return getJSON(SiteURL + "/app/json/topics/picup.json")
}

func TabMenu() (map[string]any, error) {
	return getJSON(SiteURL + "/app/android/tabmenu/tabmenu.json")
}

func LivecamDetail(cameraID string) (map[string]any, error) {
	id := strings.TrimSpace(cameraID)
	if id == "" {
		return nil, fmt.Errorf("INVALID_CAMERA: cameraId is required")
	}
	return getJSON(GVSURL + "/livecam/" + url.PathEscape(id) + "/detail.json")
}

func RegionalVideoURL(region string) (string, error) {
	valid := map[string]bool{
		"hokkaido": true, "tohoku": true, "kanto": true,
		"chubu": true, "kinki": true, "chugoku": true, "kyusyu": true,
	}
	r := strings.ToLower(strings.TrimSpace(region))
	if !valid[r] {
		return "", fmt.Errorf("INVALID_REGION: %s", region)
	}
	return "https://mwsgvs.weathernews.jp/jpmobile/update/" + r + ".mp4", nil
}
