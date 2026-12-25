package ff

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	apiKey            = "2ee44819e9b4598845141067b281621874d0d5d7af9d8f7e00c1e54715b7d1e3"
	clientID          = "100067"
	ReleaseVersion    = "OB55"
	defaultLoginURL   = "https://loginbp.ggblueshark.com/MajorLogin"
	guestRegisterJSON = "https://100067.connect.garena.com/api/v2/oauth/guest:register"
	guestRegisterForm = "https://ffmconnect.live.gop.garenanow.com/oauth/guest/register"
	versionURL        = "https://version.common.redflamenco.com/live/ver.php"
	registerHost      = "https://loginbp.ggblueshark.com"
	unityUA           = "Dalvik/2.1.0 (Linux; U; Android 13; A063 Build/TKQ1.221220.001)"
	msdkUA            = "GarenaMSDK/4.0.19P9(A063 ;Android 13;en;IN;)"
)

var tokenHosts = []string{
	"https://ffmconnect.live.gop.garenanow.com/oauth/guest/token/grant",
	"https://auth.garena.com/oauth/guest/token/grant",
}

var clusters = []struct {
	cluster string
	host    string
}{
	{"IND", "https://clientbp.freefireind.in"},
	{"IND", "https://client.ind.freefiremobile.com"},
	{"EUROPE", "https://clientbp.ppmainecoonghj.com"},
	{"US", "https://client.us.freefiremobile.com"},
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

func doReq(method, target string, body []byte, headers map[string]string) (int, []byte, error) {
	req, err := http.NewRequest(method, target, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	var reader io.Reader = resp.Body
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		if gz, err := gzip.NewReader(resp.Body); err == nil {
			defer gz.Close()
			reader = gz
		}
	}
	raw, err := io.ReadAll(reader)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, raw, nil
}

func optRelease(o *Options) string {
	if o != nil && o.ReleaseVersion != "" {
		return o.ReleaseVersion
	}
	return ReleaseVersion
}

func GetVersion(version, region, lang string) (map[string]any, error) {
	if version == "" {
		version = "1.132.1"
	}
	if region == "" {
		region = "VN"
	}
	if lang == "" {
		lang = "vi"
	}
	target := fmt.Sprintf("%s?version=%s&lang=%s&device=android&region=%s",
		versionURL, url.QueryEscape(version), url.QueryEscape(lang), url.QueryEscape(region))
	status, raw, err := doReq("GET", target, nil, map[string]string{
		"User-Agent":      unityUA,
		"Accept-Encoding": "gzip",
	})
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("version lookup failed: HTTP %d", status)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func GrantToken(uid uint64, password string) (*Guest, error) {
	form := url.Values{
		"uid":           {strconv.FormatUint(uid, 10)},
		"password":      {password},
		"response_type": {"token"},
		"client_type":   {"2"},
		"client_secret": {apiKey},
		"client_id":     {clientID},
	}.Encode()

	var lastErr error
	for _, endpoint := range tokenHosts {
		status, raw, err := doReq("POST", endpoint, []byte(form), map[string]string{
			"Content-Type":    "application/x-www-form-urlencoded",
			"User-Agent":      msdkUA,
			"Accept-Encoding": "gzip",
		})
		if err != nil {
			lastErr = err
			continue
		}
		if status != 200 {
			lastErr = fmt.Errorf("token grant failed: HTTP %d", status)
			continue
		}
		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			lastErr = err
			continue
		}
		accessToken, _ := data["access_token"].(string)
		openID, _ := data["open_id"].(string)
		if accessToken == "" || openID == "" {
			lastErr = fmt.Errorf("token grant failed: missing access_token or open_id")
			continue
		}
		tokenType, _ := data["token_type"].(string)
		if tokenType == "" {
			tokenType = "Bearer"
		}
		return &Guest{
			UID:              uid,
			Password:         password,
			PasswordHash:     password,
			OpenID:           openID,
			AccessToken:      accessToken,
			TokenType:        tokenType,
			ExpiresAt:        data["expiry_time"],
			RefreshExpiresAt: data["refresh_expiry_time"],
		}, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("token grant failed")
	}
	return nil, lastErr
}

func registerGuest() (uint64, string, error) {
	password := makePassword()
	appID, _ := strconv.Atoi(clientID)
	payloadBytes, _ := json.Marshal(map[string]any{
		"app_id":      appID,
		"client_type": 2,
		"password":    password,
		"source":      2,
	})
	payload := string(payloadBytes)
	sig := hmacSHA256Hex(apiKey, payload)

	status, raw, err := doReq("POST", guestRegisterJSON, payloadBytes, map[string]string{
		"Content-Type":  "application/json; charset=utf-8",
		"Accept":        "application/json",
		"User-Agent":    msdkUA,
		"Authorization": "Signature " + sig,
	})
	if err == nil && status == 200 {
		var resp struct {
			Data struct {
				UID uint64 `json:"uid"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &resp) == nil && resp.Data.UID > 0 {
			return resp.Data.UID, password, nil
		}
	}

	form := url.Values{
		"password":    {password},
		"client_type": {"2"},
		"source":      {"2"},
		"app_id":      {clientID},
	}.Encode()
	formSig := hmacSHA256Hex(apiKey, form)
	status, raw, err = doReq("POST", guestRegisterForm, []byte(form), map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"Accept":        "application/json",
		"User-Agent":    msdkUA,
		"Authorization": "Signature " + formSig,
	})
	if err != nil {
		return 0, "", err
	}
	var resp struct {
		UID  uint64 `json:"uid"`
		Data struct {
			UID uint64 `json:"uid"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err == nil {
		uid := resp.UID
		if uid == 0 {
			uid = resp.Data.UID
		}
		if status == 200 && uid > 0 {
			return uid, password, nil
		}
	}
	return 0, "", fmt.Errorf("guest register failed: HTTP %d", status)
}

func CreateGuest() (*Guest, error) {
	uid, password, err := registerGuest()
	if err != nil {
		return nil, err
	}
	return GrantToken(uid, password)
}

func Login(uid uint64, password string, opts *Options) (*Session, error) {
	if uid == 0 || strings.TrimSpace(password) == "" {
		return nil, fmt.Errorf("uid and password are required")
	}
	tok, err := GrantToken(uid, strings.TrimSpace(password))
	if err != nil {
		return nil, err
	}
	loginURL := defaultLoginURL
	if opts != nil && opts.LoginURL != "" {
		loginURL = opts.LoginURL
	}
	plain := EncodeProto([]ProtoField{
		{22, tok.OpenID},
		{23, "4"},
		{29, tok.AccessToken},
		{77, "4"},
		{99, "4"},
	})
	enc, err := EncryptAES(plain)
	if err != nil {
		return nil, err
	}
	status, raw, err := doReq("POST", loginURL, enc, map[string]string{
		"User-Agent":      unityUA,
		"X-GA":            "v1 1",
		"X-GA-SV":         "1",
		"Content-Type":    "application/x-www-form-urlencoded",
		"Accept-Encoding": "gzip",
		"Authorization":   "Bearer",
		"X-Unity-Version": "2018.4.11f1",
		"ReleaseVersion":  optRelease(opts),
	})
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("major login failed: HTTP %d", status)
	}
	fields := decodeWithOffset(raw, func(f map[int][]any) bool {
		return hasUint(f, 1) && isJWT(firstBytes(f, 8))
	}, 1024)
	if fields == nil {
		return nil, fmt.Errorf("major login failed: unexpected response")
	}
	key := firstBytes(fields, 22)
	iv := firstBytes(fields, 23)
	s := &Session{
		UID:         tok.UID,
		OpenID:      tok.OpenID,
		AccessToken: tok.AccessToken,
		AccountID:   firstUint(fields, 1),
		Token:       firstStr(fields, 8),
		ServerURL:   firstStr(fields, 10),
		LockRegion:  firstStr(fields, 2),
		NotiRegion:  firstStr(fields, 3),
		IPRegion:    firstStr(fields, 4),
		TTL:         firstUint(fields, 9),
	}
	if len(key) > 0 {
		s.Key = base64.StdEncoding.EncodeToString(key)
	}
	if len(iv) > 0 {
		s.IV = base64.StdEncoding.EncodeToString(iv)
	}
	return s, nil
}

func gameHeaders(s *Session, opts *Options) map[string]string {
	return map[string]string{
		"User-Agent":      unityUA,
		"Connection":      "Keep-Alive",
		"Accept-Encoding": "gzip",
		"X-Unity-Version": "2018.4.11f1",
		"X-GA":            "v1 1",
		"ReleaseVersion":  optRelease(opts),
		"Content-Type":    "application/x-www-form-urlencoded",
		"Authorization":   "Bearer " + s.Token,
	}
}

func requireSession(s *Session) (string, error) {
	if s == nil || s.Token == "" {
		return "", fmt.Errorf("a valid session from Login() is required")
	}
	if s.ServerURL == "" {
		return "", fmt.Errorf("session has no serverUrl; account is not bound to a region yet")
	}
	return strings.TrimRight(s.ServerURL, "/"), nil
}

func Search(keyword string, s *Session, opts *Options) ([]SearchResult, error) {
	base, err := requireSession(s)
	if err != nil {
		return nil, err
	}
	if len(keyword) < 3 {
		return nil, fmt.Errorf("keyword must be at least 3 characters")
	}
	enc, err := EncryptAES(EncodeProto([]ProtoField{{1, keyword}}))
	if err != nil {
		return nil, err
	}
	status, raw, err := doReq("POST", base+"/FuzzySearchAccountByName", enc, gameHeaders(s, opts))
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("search failed: HTTP %d", status)
	}
	found := decodeWithOffset(raw, func(f map[int][]any) bool {
		for _, v := range f[1] {
			if _, ok := v.([]byte); ok {
				return true
			}
		}
		return false
	}, 160)
	if found == nil {
		return []SearchResult{}, nil
	}
	var out []SearchResult
	for _, v := range found[1] {
		b, ok := v.([]byte)
		if !ok {
			continue
		}
		entry := DecodeProtoAt(b, 0)
		if entry == nil {
			continue
		}
		out = append(out, SearchResult{
			AccountID: firstUint(entry, 1),
			Nickname:  firstStr(entry, 3),
			Region:    firstStr(entry, 5),
			Level:     firstUint(entry, 6),
			Likes:     firstUint(entry, 7),
		})
	}
	return out, nil
}

func Stalk(accountID uint64, s *Session, opts *Options) (*Profile, error) {
	base, err := requireSession(s)
	if err != nil {
		return nil, err
	}
	if accountID == 0 {
		return nil, fmt.Errorf("a valid accountId is required")
	}
	enc, err := EncryptAES(EncodeProto([]ProtoField{{1, accountID}, {2, 7}, {3, 1}}))
	if err != nil {
		return nil, err
	}
	status, raw, err := doReq("POST", base+"/GetPlayerPersonalShow", enc, gameHeaders(s, opts))
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("stalk failed: HTTP %d", status)
	}
	found := decodeWithOffset(raw, func(f map[int][]any) bool {
		return len(f[1]) > 0 && func() bool { _, ok := f[1][0].([]byte); return ok }()
	}, 160)
	fields := found
	if fields == nil {
		fields = DecodeProto(raw)
	}
	basic := subMap(fields, 1)
	clanMap := subMap(fields, 6)
	leaderMap := subMap(fields, 7)
	petMap := subMap(fields, 8)
	socialMap := subMap(fields, 9)
	creditMap := subMap(fields, 11)

	sig := firstStr(socialMap, 9)
	if sig == "" {
		sig = firstStr(socialMap, 14)
	}
	p := &Profile{
		AccountID:      firstUint(basic, 1),
		Nickname:       firstStr(basic, 3),
		Region:         firstStr(basic, 5),
		Level:          firstUint(basic, 6),
		Likes:          firstUint(basic, 7),
		CreatedAt:      firstUint(basic, 44),
		LastLoginAt:    firstUint(basic, 24),
		ReleaseVersion: firstStr(basic, 50),
		Signature:      sig,
		CreditScore:    firstUint(creditMap, 1),
	}
	if p.AccountID == 0 {
		p.AccountID = accountID
	}
	if cid := firstUint(clanMap, 1); cid > 0 {
		p.Clan = &ClanInfo{ClanID: cid, Name: firstStr(clanMap, 2), LeaderID: firstUint(clanMap, 3)}
	}
	if lid := firstUint(leaderMap, 1); lid > 0 {
		p.ClanLeader = &LeaderInfo{
			AccountID: lid,
			Nickname:  firstStr(leaderMap, 3),
			Region:    firstStr(leaderMap, 5),
			Level:     firstUint(leaderMap, 6),
			Likes:     firstUint(leaderMap, 7),
		}
	}
	if pid := firstUint(petMap, 1); pid > 0 {
		p.Pet = &PetInfo{
			PetID:   pid,
			Name:    firstStr(petMap, 2),
			Level:   firstUint(petMap, 3),
			Exp:     firstUint(petMap, 4),
			SkillID: firstUint(petMap, 6),
			SkinID:  firstUint(petMap, 9),
		}
	}
	for _, m := range subList(fields, 14) {
		p.ModeStats = append(p.ModeStats, ModeStat{Mode: firstUint(m, 1), Points: firstUint(m, 2)})
	}
	return p, nil
}

func clusterOf(s *Session) string {
	host := strings.ToLower(strings.TrimRight(s.ServerURL, "/"))
	for _, c := range clusters {
		if c.host == host {
			return c.cluster
		}
	}
	if s.LockRegion != "" {
		return s.LockRegion
	}
	return "UNKNOWN"
}

func Lookup(accountID uint64, sessions []*Session, opts *Options) (*LookupResult, error) {
	seen := map[string]bool{}
	var attempts []LookupAttempt
	validCount := 0
	for _, s := range sessions {
		if s == nil || s.Token == "" || s.ServerURL == "" {
			continue
		}
		validCount++
		base := strings.TrimRight(s.ServerURL, "/")
		if seen[base] {
			continue
		}
		seen[base] = true
		p, err := Stalk(accountID, s, opts)
		if err == nil {
			return &LookupResult{
				AccountID: p.AccountID,
				Cluster:   clusterOf(s),
				ServerURL: base,
				Profile:   p,
				Attempts:  attempts,
			}, nil
		}
		attempts = append(attempts, LookupAttempt{ServerURL: base, Cluster: clusterOf(s), Message: err.Error()})
		if opts != nil && opts.StopOnError && !strings.Contains(err.Error(), "BR_ACCOUNT_NOT_FOUND") {
			break
		}
	}
	if validCount == 0 {
		return nil, fmt.Errorf("lookup requires at least one session with a serverUrl")
	}
	return nil, nil
}

const ob55DeviceBlobHex = "1a13323032352d31312d32362030313a35313a3238220966726565206669726528013a07312e3133322e314232416e64726f6964204f532039202f204150492d3238202850492f72656c2e636a772e32303232303531382e313134313333294a0848616e6468656c64520c4d544e2f537061636574656c5a045749464960800a68d00572033234307a2d7838362d3634205353453320535345342e3120535345342e32204156582041565832207c2032343030207c20348001e61e8a010f416472656e6f2028544d292036343092010d4f70656e474c20455320332e329a012b476f6f676c657c36323566373136662d393161372d343935622d396631362d303866653964336336353333a2010e3137362e32382e3133392e313835aa01026172b201203433303632343537393364653836646134323561353263616164663231656564ba010134c2010848616e6468656c64ca010d4f6e65506c7573204135303130ea014063363961653230386661643732373338623637346232383437623530613361316466613235643161313966616537343566633736616334613065343134633934f00101ca020c4d544e2f537061636574656cd2020457494649ca03203161633462383065636630343738613434323033626638666163363132306635e003b5ee02e8039a8002f003af13f80384078004a78f028804b5ee029004a78f029804b5ee02b00404c80401d2043d2f646174612f6170702f636f6d2e6474732e667265656669726574682d66705843537068495636644b43376a4c2d574f7952413d3d2f6c69622f61726de00401ea045f65363261623933353464386662356662303831646233333861636233333439317c2f646174612f6170702f636f6d2e6474732e667265656669726574682d66705843537068495636644b43376a4c2d574f7952413d3d2f626173652e61706bf00406f804018a050233329a050a32303139313139303236a80503b205094f70656e474c455332b805ff01c00504e005be7eea05093372645f7061727479f205704b717348543857393347646347335a6f7a454e6646775648746d377171316552554e6149444e67526f626f7a4942744c4f695943633459367a767670634943787a514632734f453463627974774c7334785a62526e70524d706d5752514b6d654f35766333386e51594268777148374bf805e7e4068806019006019a060134a2060134b2062213521146500e590349510e460900115843395f005b510f685b560a6107576d0f0366"

func resolveDeviceIP(opts *Options) string {
	if opts != nil && opts.IP != "" {
		return opts.IP
	}
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get("https://api.ipify.org?format=json")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var data struct {
		IP string `json:"ip"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&data)
	return data.IP
}

func RegisterGame(guest *Guest, nickname, region string, opts *Options) (*RegisterResult, error) {
	tok := guest
	if tok.AccessToken == "" {
		var err error
		tok, err = GrantToken(guest.UID, guest.Password)
		if err != nil {
			return nil, err
		}
	}
	regionCode := strings.ToUpper(strings.TrimSpace(region))
	if regionCode == "" {
		regionCode = "IND"
	}
	host := registerHost
	if opts != nil && opts.Host != "" {
		host = strings.TrimRight(opts.Host, "/")
	}
	name := strings.TrimSpace(nickname)
	if len(name) < 4 || len(name) > 12 {
		return nil, fmt.Errorf("nickname must be between 4 and 12 characters")
	}
	ip := resolveDeviceIP(opts)
	blob, _ := hex.DecodeString(ob55DeviceBlobHex)
	fields := DecodeProto(blob)
	fields[1] = []any{name}
	fields[2] = []any{tok.AccessToken}
	fields[3] = []any{tok.OpenID}
	fields[5] = []any{102000007}
	fields[6] = []any{4}
	fields[7] = []any{1}
	fields[13] = []any{1}
	fields[14] = []any{xorOpenID(tok.OpenID)}
	fields[15] = []any{regionCode}
	fields[16] = []any{1}
	fields[19] = []any{"Google|" + newUUID()}
	fields[20] = []any{ip}
	fields[22] = []any{tok.OpenID}
	fields[23] = []any{"4"}
	fields[29] = []any{tok.AccessToken}
	fields[99] = []any{"4"}

	enc, err := EncryptAES(EncodeProtoMap(fields))
	if err != nil {
		return nil, err
	}
	status, raw, err := doReq("POST", host+"/MajorRegister", enc, map[string]string{
		"User-Agent":      "UnityPlayer/2018.4.12f1 (UnityWebRequest/1.0, libcurl/8.5.0-DEV)",
		"Accept":          "*/*",
		"Accept-Encoding": "gzip",
		"Authorization":   "Bearer " + tok.AccessToken,
		"Connection":      "Keep-Alive",
		"Content-Type":    "application/x-www-form-urlencoded",
		"X-GA":            "v1 1",
		"X-GA-SV":         strconv.FormatInt(time.Now().Unix(), 10),
		"X-Unity-Version": "2018.4.11f1",
		"ReleaseVersion":  optRelease(opts),
	})
	if err != nil {
		return nil, err
	}
	msg := ""
	if status != 200 {
		msg = strings.TrimSpace(string(raw))
	}
	return &RegisterResult{
		Success:  status == 200,
		Status:   status,
		Message:  msg,
		Nickname: name,
		Region:   regionCode,
		IP:       ip,
	}, nil
}

func CreateAccount(nickname, region string, opts *Options) (*AccountResult, error) {
	guest, err := CreateGuest()
	if err != nil {
		return nil, err
	}
	if nickname == "" {
		nickname = fmt.Sprintf("Player%d", rand.Intn(900000)+100000)
	}
	if region == "" {
		region = "IND"
	}
	reg, err := RegisterGame(guest, nickname, region, opts)
	if err != nil {
		return nil, err
	}
	if !reg.Success {
		return nil, fmt.Errorf("game registration rejected: HTTP %d %s", reg.Status, reg.Message)
	}
	sess, err := Login(guest.UID, guest.Password, opts)
	if err != nil {
		return nil, err
	}
	return &AccountResult{
		Guest:    *guest,
		Nickname: nickname,
		Region:   reg.Region,
		Session:  sess,
	}, nil
}
