package galaxyarena

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	TitleID   = "F69AF"
	BaseURL   = "https://" + TitleID + ".playfabapi.com"
	userAgent = "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36"
)

var (
	Statistics = []string{"ArenaScore", "Level", "Victories"}
	httpClient = &http.Client{Timeout: 20 * time.Second}
)

type Session struct {
	DeviceID      string `json:"deviceId"`
	SessionTicket string `json:"sessionTicket"`
	PlayFabID     string `json:"playFabId"`
	NewlyCreated  bool   `json:"newlyCreated"`
}

func randomDeviceID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func call(path string, body any, ticket string) (map[string]any, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if ticket != "" {
		req.Header.Set("X-Authorization", ticket)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var envelope struct {
		Code         int            `json:"code"`
		Error        string         `json:"error"`
		ErrorMessage string         `json:"errorMessage"`
		Data         map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 || envelope.Code != 200 {
		return nil, fmt.Errorf("%s: %s", envelope.Error, envelope.ErrorMessage)
	}
	return envelope.Data, nil
}

func Login(deviceID string) (*Session, error) {
	if deviceID == "" {
		deviceID = randomDeviceID()
	}
	data, err := call("/Client/LoginWithAndroidDeviceID", map[string]any{
		"TitleId":         TitleID,
		"AndroidDeviceId": deviceID,
		"CreateAccount":   true,
	}, "")
	if err != nil {
		return nil, err
	}
	ticket, _ := data["SessionTicket"].(string)
	pfID, _ := data["PlayFabId"].(string)
	newly, _ := data["NewlyCreated"].(bool)
	return &Session{
		DeviceID:      deviceID,
		SessionTicket: ticket,
		PlayFabID:     pfID,
		NewlyCreated:  newly,
	}, nil
}

func (s *Session) SearchPlayer(displayName string) (map[string]any, error) {
	return call("/Client/GetAccountInfo", map[string]any{"TitleDisplayName": displayName}, s.SessionTicket)
}

func (s *Session) Stalk(playFabID string) (map[string]any, error) {
	acc, err := call("/Client/GetAccountInfo", map[string]any{"PlayFabId": playFabID}, s.SessionTicket)
	if err != nil {
		return nil, err
	}
	stats := map[string]any{}
	for _, st := range Statistics {
		board, err := call("/Client/GetLeaderboardAroundPlayer", map[string]any{
			"StatisticName":      st,
			"PlayFabId":          playFabID,
			"MaxResultsCount":    1,
			"ProfileConstraints": map[string]bool{"ShowDisplayName": true},
		}, s.SessionTicket)
		if err != nil {
			stats[st] = nil
			continue
		}
		if rows, ok := board["Leaderboard"].([]any); ok && len(rows) > 0 {
			if row, ok := rows[0].(map[string]any); ok {
				stats[st] = map[string]any{"position": row["Position"], "value": row["StatValue"]}
			}
		}
	}
	return map[string]any{"account": acc["AccountInfo"], "statistics": stats}, nil
}

func (s *Session) Leaderboard(statistic string, start, limit int) (map[string]any, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return call("/Client/GetLeaderboard", map[string]any{
		"StatisticName":      statistic,
		"StartPosition":      start,
		"MaxResultsCount":    limit,
		"ProfileConstraints": map[string]bool{"ShowDisplayName": true},
	}, s.SessionTicket)
}

func (s *Session) AroundPlayer(playFabID, statistic string, limit int) (map[string]any, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	return call("/Client/GetLeaderboardAroundPlayer", map[string]any{
		"StatisticName":      statistic,
		"PlayFabId":          playFabID,
		"MaxResultsCount":    limit,
		"ProfileConstraints": map[string]bool{"ShowDisplayName": true},
	}, s.SessionTicket)
}

func (s *Session) TitleData() (map[string]any, error) {
	return call("/Client/GetTitleData", map[string]any{}, s.SessionTicket)
}

func (s *Session) Catalog(version string) (map[string]any, error) {
	if version == "" {
		version = "1"
	}
	return call("/Client/GetCatalogItems", map[string]any{"CatalogVersion": version}, s.SessionTicket)
}

func (s *Session) ServerTime() (map[string]any, error) {
	return call("/Client/GetTime", map[string]any{}, s.SessionTicket)
}
