package seawar

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	BundleID      = "com.bw.ud.googleplay"
	AppVersion    = "1.178.0"
	VersionKey    = "MJ2_ANDROID_117800"
	VersionNumber = 117800
	StartupBase   = "https://a.portal-platform.tap4fun.com/b2/url_get/online/"
	PVCVer        = 182
)

const (
	cmdLoginReq       = 1
	cmdLoginAck       = 2
	cmdUserInfoReq    = 60
	cmdUserInfoAck    = 61
	cmdSearchNameReq  = 318
	cmdSearchNameAck  = 319
	cmdSearchUsersReq = 343
	cmdSearchUsersAck = 344
	cmdCommonAck      = 10000
	cmdHeartBeatReq   = 10005
	cmdSessionCtrlNtf = 10012
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func NewGuestIdentity() GuestIdentity {
	udid := newUUID()
	var dev [8]byte
	_, _ = rand.Read(dev[:])
	return GuestIdentity{
		UDID:      udid,
		DeviceID:  hex.EncodeToString(dev[:]),
		UserName:  "name" + udid,
		Password:  "pass" + udid,
		LoginName: "anonymous:name" + udid + ".2",
	}
}

func doRetry(reqFn func() (*http.Response, error)) (*http.Response, error) {
	var lastErr error
	for i := 0; i < 3; i++ {
		resp, err := reqFn()
		if err == nil {
			return resp, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func postJSON(targetURL string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := doRetry(func() (*http.Response, error) {
		return httpClient.Post(targetURL, "application/json", bytes.NewReader(body))
	})
	if err != nil {
		return fmt.Errorf("POST %s: %w", targetURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d %s", resp.StatusCode, targetURL)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func GetStartup(udid string) (*StartupResponse, error) {
	if udid == "" {
		udid = newUUID()
	}
	target := fmt.Sprintf("%s%s?appVersion=%d&udid=%s", StartupBase, VersionKey, VersionNumber, url.QueryEscape(udid))
	resp, err := doRetry(func() (*http.Response, error) {
		return httpClient.Get(target)
	})
	if err != nil {
		return nil, fmt.Errorf("GET startup: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d startup", resp.StatusCode)
	}
	var out StartupResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if out.Error != "" {
		return nil, fmt.Errorf("startup: %s", out.Error)
	}
	return &out, nil
}

func GetServerList(authAddr, udid string) (map[string]any, error) {
	if udid == "" {
		udid = newUUID()
	}
	var out map[string]any
	err := postJSON("https://"+authAddr+"/serverlist", map[string]any{
		"bundle_id":     BundleID,
		"locale":        "en",
		"openUdid":      udid,
		"clientVersion": VersionKey,
		"publishArea":   "",
	}, &out)
	return out, err
}

func GuestAuth(authAddr string, identity GuestIdentity) (*AuthResponse, error) {
	var out AuthResponse
	err := postJSON("https://"+authAddr+"/auth", map[string]any{
		"action_type":    1,
		"login_name":     identity.LoginName,
		"pwd":            identity.Password,
		"device_id":      identity.DeviceID,
		"open_udid":      "",
		"platform_id":    1,
		"locale":         "ID",
		"server_id":      0,
		"user_id":        0,
		"mode":           0,
		"appid":          "",
		"captcha":        "",
		"bit_flag":       1,
		"os_version":     "Android OS 14 / API-34",
		"device_name":    "",
		"device_id_type": 4,
		"ask_verify":     true,
		"last_vtime":     0,
		"bundle_id":      BundleID,
		"appChan":        2,
		"publishArea":    "",
		"share_app_ids":  nil,
		"locale_lang":    "en",
		"appVer":         AppVersion,
	}, &out)
	if err != nil {
		return nil, err
	}
	if out.Code != 0 {
		return nil, fmt.Errorf("auth code %d", out.Code)
	}
	return &out, nil
}

func GetRoleList(authAddr string, identity GuestIdentity, auth *AuthResponse) (map[string]any, error) {
	var out map[string]any
	err := postJSON("https://"+authAddr+"/rolelist", map[string]any{
		"token":      auth.Token,
		"login_name": identity.LoginName,
		"account_id": auth.AccountID,
	}, &out)
	return out, err
}

func parseUserInfo(r *Reader) UserInfo {
	var u UserInfo
	u.ID = r.I64()
	u.LocationServerID = r.I16()
	u.HomeServerID = r.I16()
	u.Name = r.Str()
	u.Level = r.I16()
	u.Icon = r.I16()
	u.Power = r.I64()
	u.KillCount = r.I64()
	u.CityID = r.I64()
	u.X = r.I16()
	u.Y = r.I16()
	al := NewReader(r.Sized())
	if len(al.b) >= 2 {
		u.Alliance = &AllianceRef{ID: al.I32(), Name: al.Str(), Abbr: al.Str()}
	}
	u.PowerRank = r.I32()
	u.VIP = r.I16()
	_ = r.I64()
	r.SkipSized()
	u.JID = r.Str()
	u.LikeNum = r.I32()
	u.IsLiked = r.Bool()
	u.Sign = r.Str()
	u.Avatar = r.Str()
	u.Lang = r.I8()
	u.NationalFlag = r.I16()
	u.BitFlag = r.I16()
	u.NewRole = r.Bool()
	u.CityEnergy = r.I32()
	_ = r.Str()
	r.SkipSized()
	u.CurrentAvatarFrame = r.I16()
	u.BindRewardState = r.I8()
	u.NewSign = r.Str()
	u.FavorAgent = r.I16()
	u.Skin = r.I32()
	u.AgentPose = r.I16()
	u.Faction = r.I16()
	u.CitySkin = r.I16()
	r.SkipSized()
	u.VIPSwitch = r.Bool()
	u.ArchiveLevel = r.I16()
	u.BitLabel = r.I64()
	u.CityNameplate = r.I16()
	u.ChatBubble = r.I16()
	r.SkipSized()
	u.ServerMap = r.Str()
	u.HQLevel = r.I16()
	u.CityEffect = r.I16()
	r.SkipSized()
	u.MainMarchSkin = r.I32()
	u.KillScore = r.I64()
	r.SkipSized()
	u.BriefBackground = r.I32()
	u.BriefBackgroundEffect = r.I32()
	u.MainConqueredCitySkin = r.I16()
	r.SkipSized()
	u.UserNtfTime = r.I16()
	u.UserNtfedTime = r.I16()
	u.AdChannel = r.Str()
	u.SkinAchvLevel = r.I16()
	u.DailyHelpPutoutFireCount = r.I32()
	u.DailyHelpPutoutFireNextReset = r.I64()
	return u
}

func parseRankInfo(r *Reader) RankInfo {
	return RankInfo{
		Rank:          r.I32(),
		Alliance:      r.Str(),
		Name:          r.Str(),
		Power:         r.I64(),
		ServerID:      r.I16(),
		Icon:          r.I16(),
		Avatar:        r.Str(),
		AvatarFrame:   r.I16(),
		AllianceLogo:  r.I16(),
		AllianceColor: r.I16(),
		ID:            r.I64(),
		VIPLevel:      r.I16(),
		FavorAgent:    r.I16(),
		Skin:          r.I32(),
	}
}

func parseAllianceBrief(r *Reader) AllianceBrief {
	var a AllianceBrief
	a.ServerID = r.I16()
	a.AllianceID = r.I32()
	a.Force = r.I64()
	a.FounderID = r.I64()
	a.FounderName = r.Str()
	a.OwnerID = r.I64()
	a.OwnerName = r.Str()
	a.OwnerServerID = r.I16()
	a.OwnerIcon = r.I16()
	a.OwnerAvatar = r.Str()
	a.Color = r.I16()
	a.Logo = r.I16()
	a.Name = r.Str()
	a.Abbr = r.Str()
	a.Lang = r.Str()
	a.Desc = r.Str()
	a.Headline = r.Str()
	a.Open = r.Bool()
	a.MemberCount = r.I16()
	a.MaxMemberCount = r.I16()
	a.GiftLevel = r.I16()
	a.GiftPoints = r.I64()
	a.GiftFortunePoints = r.I64()
	a.LandCount = r.I64()
	a.Glory = r.I16()
	r.SkipSized()
	a.GameInstructor = r.Bool()
	a.Power = r.I64()
	a.Level = r.I32()
	r.SkipSized()
	r.SkipSized()
	a.Funds = r.I64()
	a.Cash = r.I64()
	r.SkipSized()
	a.MaxCash = r.I64()
	a.DescEditor = r.Str()
	a.DescEditTime = r.I64()
	r.SkipSized()
	a.KvkCash = r.I64()
	a.KvkMaxCash = r.I64()
	a.JoinHQLevel = r.I16()
	a.JoinPower = r.I64()
	a.CurAsBoardDifficulty = r.I8()
	a.IsMercenary = r.Bool()
	return a
}

func parseAllianceMember(r *Reader) AllianceMember {
	var m AllianceMember
	m.UserID = r.I64()
	m.Name = r.Str()
	m.Rank = r.I16()
	m.Force = r.I64()
	m.Title = r.I16()
	m.Icon = r.I16()
	m.Avatar = r.Str()
	r.SkipSized()
	m.KillCount = r.I64()
	m.LastOfflineTime = r.I64()
	m.LandCount = r.I64()
	pos := NewReader(r.Sized())
	m.ServerID = pos.I16()
	tile := NewReader(pos.Sized())
	m.X = tile.I16()
	m.Y = tile.I16()
	m.MapGUID = tile.I64()
	m.AvatarFrame = r.I16()
	r.SkipSized()
	m.MonumentID = r.I64()
	m.CityID = r.I64()
	m.WeeklyDonate = r.I64()
	m.WeeklyHelp = r.I64()
	m.LandResFull = r.Bool()
	m.VIP = r.I16()
	r.SkipSized()
	m.KvkLandResFull = r.Bool()
	m.IsMinor = r.Bool()
	m.StrongNtfTimestamp = r.I64()
	return m
}

type waiter struct {
	api int16
	ch  chan []byte
	err chan error
}

type Session struct {
	Host     string
	Port     int
	Identity GuestIdentity
	Auth     *AuthResponse
	Me       *UserInfo

	conn      net.Conn
	enc       *Pike
	dec       *Pike
	writeMu   sync.Mutex
	waitersMu sync.Mutex
	waiters   map[uint16]*waiter
	ctrlDone  chan struct{}
	closeOnce sync.Once
	closed    chan struct{}
}

func NewSession(host string, port int, identity GuestIdentity, auth *AuthResponse) *Session {
	return &Session{
		Host:     host,
		Port:     port,
		Identity: identity,
		Auth:     auth,
		waiters:  make(map[uint16]*waiter),
		ctrlDone: make(chan struct{}),
		closed:   make(chan struct{}),
	}
}

func (s *Session) connect() error {
	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)
	conn, err := net.DialTimeout("tcp", addr, 15*time.Second)
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	s.conn = conn
	go s.readLoop()
	select {
	case <-s.ctrlDone:
		return nil
	case <-time.After(20 * time.Second):
		return fmt.Errorf("timeout waiting SESSION_CTRL")
	case <-s.closed:
		return fmt.Errorf("connection closed before SESSION_CTRL")
	}
}

func (s *Session) readLoop() {
	defer s.Close()
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(s.conn, hdr[:]); err != nil {
			return
		}
		length := int(binary.BigEndian.Uint16(hdr[:]))
		if length == 0xffff {
			var ext [4]byte
			if _, err := io.ReadFull(s.conn, ext[:]); err != nil {
				return
			}
			length = int(int32(binary.BigEndian.Uint32(ext[:])))
		}
		body := make([]byte, length)
		if _, err := io.ReadFull(s.conn, body); err != nil {
			return
		}
		if s.dec != nil {
			body = s.dec.Codec(body)
		}
		if len(body) < 4 {
			continue
		}
		cmd := binary.BigEndian.Uint16(body[2:4])
		payload := body[4:]

		if cmd == 777 || cmd == 1342 {
			origSize := int(int32(binary.BigEndian.Uint32(payload[0:4])))
			var compLen, offset int
			if cmd == 777 {
				compLen = int(binary.BigEndian.Uint16(payload[4:6]))
				offset = 6
			} else {
				compLen = int(int32(binary.BigEndian.Uint32(payload[4:8])))
				offset = 8
			}
			inner := lz4Decompress(payload[offset:offset+compLen], origSize)
			cmd = binary.BigEndian.Uint16(inner[2:4])
			payload = inner[4:]
		}

		if cmd == cmdSessionCtrlNtf {
			r := NewReader(payload)
			_ = r.I32()
			tu := r.I16()
			td := r.I16()
			upInner := r.Sized()
			upLen := int(binary.BigEndian.Uint16(upInner[0:2]))
			up := upInner[2 : 2+upLen]
			downInner := r.Sized()
			downLen := int(binary.BigEndian.Uint16(downInner[0:2]))
			down := downInner[2 : 2+downLen]
			if tu == 2 {
				s.enc = NewPike(up)
			}
			if td == 2 {
				s.dec = NewPike(down)
			}
			select {
			case <-s.ctrlDone:
			default:
				close(s.ctrlDone)
			}
			continue
		}

		s.waitersMu.Lock()
		if w, ok := s.waiters[cmd]; ok {
			delete(s.waiters, cmd)
			s.waitersMu.Unlock()
			w.ch <- payload
			continue
		}
		if cmd == cmdCommonAck {
			r := NewReader(payload)
			api := r.I16()
			code := r.I16()
			for c, w := range s.waiters {
				if w.api == api {
					delete(s.waiters, c)
					w.err <- fmt.Errorf("gate api %d code %d", api, code)
				}
			}
		}
		s.waitersMu.Unlock()
	}
}

func (s *Session) send(cmd uint16, payload []byte) error {
	body := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint16(body[2:4], cmd)
	copy(body[4:], payload)
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.enc != nil {
		body = s.enc.Codec(body)
	}
	frame := make([]byte, 2+len(body))
	binary.BigEndian.PutUint16(frame[0:2], uint16(len(body)))
	copy(frame[2:], body)
	_, err := s.conn.Write(frame)
	return err
}

func (s *Session) request(reqCmd, ackCmd uint16, payload []byte, timeout time.Duration) ([]byte, error) {
	w := &waiter{
		api: int16(reqCmd),
		ch:  make(chan []byte, 1),
		err: make(chan error, 1),
	}
	s.waitersMu.Lock()
	s.waiters[ackCmd] = w
	s.waitersMu.Unlock()

	if err := s.send(reqCmd, payload); err != nil {
		s.waitersMu.Lock()
		delete(s.waiters, ackCmd)
		s.waitersMu.Unlock()
		return nil, err
	}

	select {
	case p := <-w.ch:
		return p, nil
	case err := <-w.err:
		return nil, err
	case <-time.After(timeout):
		s.waitersMu.Lock()
		delete(s.waiters, ackCmd)
		s.waitersMu.Unlock()
		return nil, fmt.Errorf("timeout cmd %d", reqCmd)
	case <-s.closed:
		return nil, fmt.Errorf("connection closed waiting cmd %d", reqCmd)
	}
}

func (s *Session) Login(serverID int16) (*UserInfo, error) {
	if err := s.connect(); err != nil {
		return nil, err
	}
	w := NewWriter()
	w.U32(PVCVer).I8(1).Str(s.Auth.Token).Str(s.Identity.LoginName).Str("0.0.0.0").
		Str(AppVersion).Str("Android OS 14 / API-34").Str("").Str(s.Identity.DeviceID).I32(4).
		Str("en").Str("").I16(1).I64(s.Auth.UserID).I8(0).I16(serverID).Str("").
		Str(BundleID).I32(37).Str("ID").I8(0).I8(0).Str("").Str("").Str("").Str("").Str("").
		I32(0).I32(0).I32(0).Str("").Str("").Str("")

	payload, err := s.request(cmdLoginReq, cmdLoginAck, w.Bytes(), 30*time.Second)
	if err != nil {
		return nil, err
	}
	me := parseUserInfo(NewReader(payload))
	s.Me = &me

	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_ = s.send(cmdHeartBeatReq, nil)
			case <-s.closed:
				return
			}
		}
	}()
	return s.Me, nil
}

func (s *Session) SearchName(prefix string, typ, mode int16) (*SearchNameResult, error) {
	payload, err := s.request(cmdSearchNameReq, cmdSearchNameAck, NewWriter().Str(prefix).I16(typ).I16(mode).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	r := NewReader(payload)
	resType := r.I16()
	list := ListOf(r, func(in *Reader) SearchNameEntry {
		return SearchNameEntry{Name: in.Str(), ID: in.I64()}
	})
	return &SearchNameResult{Type: resType, List: list}, nil
}

func (s *Session) SearchUsers(prefix string) ([]SearchUserBrief, error) {
	payload, err := s.request(cmdSearchUsersReq, cmdSearchUsersAck, NewWriter().Str(prefix).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	return ListOf(NewReader(payload), func(u *Reader) SearchUserBrief {
		return SearchUserBrief{
			ID:           u.I64(),
			Name:         u.Str(),
			Icon:         u.I16(),
			Power:        u.I64(),
			KillCount:    u.I64(),
			AllianceID:   u.I32(),
			AllianceName: u.Str(),
			AllianceAbbr: u.Str(),
			ServerID:     u.I16(),
			HQLevel:      u.I16(),
			Avatar:       u.Str(),
			AvatarFrame:  u.I16(),
		}
	}), nil
}

func (s *Session) UserInfo(id int64) (*UserInfo, error) {
	payload, err := s.request(cmdUserInfoReq, cmdUserInfoAck, NewWriter().I64(id).I64(0).I32(0).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	u := parseUserInfo(NewReader(payload))
	return &u, nil
}

func (s *Session) PowerRanklist(start, count int32) ([]RankInfo, error) {
	payload, err := s.request(135, 136, NewWriter().I32(start).I32(count).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	return ListOf(NewReader(payload), parseRankInfo), nil
}

func (s *Session) SearchAlliance(prefix string, typ, mode int16) (*SearchAllianceResult, error) {
	payload, err := s.request(353, 354, NewWriter().Str(prefix).I16(typ).I16(mode).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	r := NewReader(payload)
	resType := r.I16()
	list := ListOf(r, parseAllianceBrief)
	return &SearchAllianceResult{Type: resType, List: list}, nil
}

func (s *Session) AllianceList() ([]AllianceBrief, error) {
	payload, err := s.request(50, 51, nil, 15*time.Second)
	if err != nil {
		return nil, err
	}
	return ListOf(NewReader(payload), parseAllianceBrief), nil
}

func (s *Session) AllianceMembers(allianceID int32) (*AllianceMembersResult, error) {
	payload, err := s.request(58, 59, NewWriter().I32(allianceID).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	r := NewReader(payload)
	brief := parseAllianceBrief(NewReader(r.Sized()))
	members := ListOf(r, parseAllianceMember)
	return &AllianceMembersResult{Brief: brief, Members: members}, nil
}

func (s *Session) UserStatistics(id int64) (*UserStatistics, error) {
	payload, err := s.request(423, 424, NewWriter().I64(id).Bytes(), 15*time.Second)
	if err != nil {
		return nil, err
	}
	r := NewReader(payload)
	userID := r.I64()
	infos := ListOf(r, func(in *Reader) StatEntry {
		return StatEntry{Type: in.I16(), Value: in.I64()}
	})
	return &UserStatistics{UserID: userID, Infos: infos}, nil
}

func (s *Session) Close() {
	s.closeOnce.Do(func() {
		close(s.closed)
		if s.conn != nil {
			_ = s.conn.Close()
		}
	})
}

type LoginResult struct {
	Startup  *StartupResponse
	Auth     *AuthResponse
	Identity GuestIdentity
	Session  *Session
	Me       *UserInfo
}

func LoginAsGuest(identity *GuestIdentity) (*LoginResult, error) {
	var id GuestIdentity
	if identity == nil {
		id = NewGuestIdentity()
	} else {
		id = *identity
	}
	startup, err := GetStartup(id.UDID)
	if err != nil {
		return nil, err
	}
	auth, err := GuestAuth(startup.AuthAddr, id)
	if err != nil {
		return nil, err
	}
	gateAddr := startup.AddrList["addr_en"]
	if gateAddr == "" {
		gateAddr = "b2.skyline.tap4fun.com:30350"
	}
	parts := strings.Split(gateAddr, ":")
	host := parts[0]
	port := 30350
	if len(parts) > 1 {
		_, _ = fmt.Sscanf(parts[1], "%d", &port)
	}
	session := NewSession(host, port, id, auth)
	me, err := session.Login(auth.ServerID)
	if err != nil {
		session.Close()
		return nil, err
	}
	return &LoginResult{
		Startup:  startup,
		Auth:     auth,
		Identity: id,
		Session:  session,
		Me:       me,
	}, nil
}
