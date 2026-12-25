package doomsday

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	GameID         = "11201299071"
	UMSBaseURL     = "https://apis-dsa.9458.com"
	GPCHmacSecret  = "xCKiHZhATFsS4ynqXopFTcMM5zJpnGxhSeeDUN4l"
	GPCFamily      = "bmbkf3"
	GPCVersion     = "3.4"
	GPCEvo         = "1;gpc=s2"
	NativeGameVer  = "1.64.0"
)

var Opcodes = map[string]uint16{
	"PACKAGE":                        0x04b3,
	"LS_LOGIN_REQUEST":               0x279d,
	"LS_LOGIN_REPLY":                 0x279e,
	"GS_LOGIN_REQUEST":               0x279f,
	"GS_LOGIN_REPLY":                 0x27a0,
	"ENTER_GAME":                     0x27a1,
	"PLAYER_SHOW_INFO_REQUEST":       0x347b,
	"PLAYER_SHOW_INFO_EXTEND_REQ":    0x3899,
	"GUILD_SEARCH_PLAYER_REQUEST":    0x298b,
	"PLAYER_LORD_INFO_REQUEST":       0x280d,
	"KILL_REQUEST":                   0x280b,
	"BATTLE_STATISTICS_REQUEST":      0x280f,
	"WORLD_PLAYER_CITY_INFO_REQ":     0x273d,
	"KINGDOM_PLAYER_CITY_INFO_REQ":   0x273b,
	"RANK_QUERY_BOARD_REQUEST":       0x2931,
	"HERO_QUERY_REQUEST":             0x2dca,
	"PET_QUERY_REQUEST":              0x3706,
	"TROOP_EQUIP_QUERY_REQUEST":      0x3a49,
	"POMPEII_PERSON_INFO_REQUEST":    0x2fb0,
	"SOCIAL_LIKE_TARGET_INFO_REQ":    0x36b9,
	"TEACHING_GROWTH_INFO_REQUEST":   0x39df,
	"FREE_ARENA_PLAYER_RANK_REQUEST": 0x3333,
	"CROSS_ARENA_PLAYER_RANK_REQ":    0x2ebf,
	"GUILD_SEARCH_INVITEE_REQUEST":   0x276b,
}

type GuestAccount struct {
	Account     any    `json:"account"`
	AccessToken string `json:"accessToken"`
	GuestID     string `json:"guestId"`
	UDID        string `json:"udid"`
	UIID        string `json:"uiid"`
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func newTraceID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func CreateGuest() (*GuestAccount, error) {
	guestID := newUUID()
	udid := newUUID()
	uiid := newUUID()
	target := UMSBaseURL + "/ums/member/guest"
	parsed, _ := url.Parse(target)
	body := "guest_id=" + url.QueryEscape(guestID)

	now := time.Now().UTC()
	dateStr := now.Format(http.TimeFormat)
	ts := fmt.Sprintf("%d", now.Unix())
	nBig, _ := rand.Int(rand.Reader, big.NewInt(1999999999))
	nonce := fmt.Sprintf("%d", nBig.Int64()+1)

	sum := sha256.Sum256([]byte(body))
	digest := "SHA-256=" + base64.StdEncoding.EncodeToString(sum[:])
	reqLine := "POST " + parsed.Path + parsed.RawQuery
	canonical := strings.Join([]string{
		"date: " + dateStr,
		"digest: " + digest,
		"x-gpc-udid: " + udid,
		"x-gpc-uiid: " + uiid,
		"x-gpc-game-id: " + GameID,
		"x-gpc-nonce: " + nonce,
		"x-gpc-evo: " + GPCEvo,
		reqLine,
	}, "\n")

	mac := hmac.New(sha256.New, []byte(GPCHmacSecret))
	mac.Write([]byte(canonical))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	req, err := http.NewRequest("POST", target, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Date", dateStr)
	req.Header.Set("x-gpc-udid", udid)
	req.Header.Set("x-gpc-uiid", uiid)
	req.Header.Set("x-gpc-game-id", GameID)
	req.Header.Set("x-gpc-nonce", nonce)
	req.Header.Set("x-gpc-evo", GPCEvo)
	req.Header.Set("x-gpc-trace-id", newTraceID())
	req.Header.Set("x-gpc-family", GPCFamily)
	req.Header.Set("x-gpc-ver", GPCVersion)
	req.Header.Set("x-gpc-timestamp", ts)
	req.Header.Set("x-gpc-config-ver", "")
	req.Header.Set("x-gpc-sign-v2", "")
	req.Header.Set("x-gpc-guest-id", guestID)
	req.Header.Set("User-Agent", fmt.Sprintf("Unity/2022.3.62f2 (Windows NT 10.0.26200; Windows) GPC/1.0 (Game/%s_%s+0; SDK/gpcsdk-unity_0.21.0-su.23-beta.1.0+286)", GameID, NativeGameVer))
	req.Header.Set("Digest", digest)
	req.Header.Set("Authorization", fmt.Sprintf(`hmac username="%s", algorithm="hmac-sha256", headers="date digest x-gpc-udid x-gpc-uiid x-gpc-game-id x-gpc-nonce x-gpc-evo request-line", signature="%s"`, GameID, sig))
	req.Header.Set("x-gpc-sign", sig)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("guest creation failed: HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var payload struct {
		Data struct {
			UserID      any    `json:"user_id"`
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	if payload.Data.AccessToken == "" || payload.Data.UserID == nil {
		return nil, fmt.Errorf("guest creation failed: missing credentials")
	}
	return &GuestAccount{
		Account:     payload.Data.UserID,
		AccessToken: payload.Data.AccessToken,
		GuestID:     guestID,
		UDID:        udid,
		UIID:        uiid,
	}, nil
}
