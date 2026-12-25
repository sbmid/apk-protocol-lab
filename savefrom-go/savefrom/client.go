package savefrom

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	SiteURL       = "https://savefrom.co.id"
	APIURL        = "https://api-wh.savefrom.co.id"
	SignKeyHex    = "4a3401383aee16de8728a84fb3922e592fef9e34b7c98d68f7186cba714145fb"
	SignTimestamp = int64(1797587411061)
	SignVersion   = 2
	userAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

func SignMessage(message string, ts int64) (string, error) {
	key, err := hex.DecodeString(SignKeyHex)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message + strconv.FormatInt(ts, 10) + SignKeyHex))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func Convert(targetURL string) (map[string]any, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		return nil, fmt.Errorf("NOT_VALID: url is required")
	}
	ts := time.Now().UnixMilli()
	sig, err := SignMessage(u, ts)
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"sf_url": {u},
		"ts":     {strconv.FormatInt(ts, 10)},
		"_ts":    {strconv.FormatInt(SignTimestamp, 10)},
		"_tsc":   {"0"},
		"_sv":    {strconv.Itoa(SignVersion)},
		"_s":     {sig},
	}.Encode()

	req, err := http.NewRequest("POST", APIURL+"/api/convert", strings.NewReader(form))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", SiteURL+"/")
	req.Header.Set("Origin", SiteURL)
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}
	return out, nil
}
