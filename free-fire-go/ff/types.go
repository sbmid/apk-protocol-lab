package ff

// Guest holds Garena guest account credentials and OAuth tokens.
type Guest struct {
	UID              uint64 `json:"uid"`
	Password         string `json:"password"`
	PasswordHash     string `json:"passwordHash"`
	OpenID           string `json:"openId"`
	AccessToken      string `json:"accessToken"`
	TokenType        string `json:"tokenType,omitempty"`
	ExpiresAt        any    `json:"expiresAt,omitempty"`
	RefreshExpiresAt any    `json:"refreshExpiresAt,omitempty"`
}

// Session holds an authenticated Free Fire MajorLogin session.
type Session struct {
	UID         uint64 `json:"uid"`
	OpenID      string `json:"openId"`
	AccessToken string `json:"accessToken"`
	AccountID   uint64 `json:"accountId"`
	Token       string `json:"token"`
	ServerURL   string `json:"serverUrl"`
	Key         string `json:"key,omitempty"`
	IV          string `json:"iv,omitempty"`
	LockRegion  string `json:"lockRegion,omitempty"`
	NotiRegion  string `json:"notiRegion,omitempty"`
	IPRegion    string `json:"ipRegion,omitempty"`
	TTL         uint64 `json:"ttl,omitempty"`
}

// SearchResult represents a player returned by FuzzySearchAccountByName.
type SearchResult struct {
	AccountID uint64 `json:"accountId"`
	Nickname  string `json:"nickname"`
	Region    string `json:"region"`
	Level     uint64 `json:"level"`
	Likes     uint64 `json:"likes"`
}

type ClanInfo struct {
	ClanID   uint64 `json:"clanId"`
	Name     string `json:"name"`
	LeaderID uint64 `json:"leaderId"`
}

type PetInfo struct {
	PetID   uint64 `json:"petId"`
	Name    string `json:"name"`
	Level   uint64 `json:"level"`
	Exp     uint64 `json:"exp"`
	SkillID uint64 `json:"skillId"`
	SkinID  uint64 `json:"skinId"`
}

type LeaderInfo struct {
	AccountID uint64 `json:"accountId"`
	Nickname  string `json:"nickname"`
	Region    string `json:"region"`
	Level     uint64 `json:"level"`
	Likes     uint64 `json:"likes"`
}

type ModeStat struct {
	Mode   uint64 `json:"mode"`
	Points uint64 `json:"points"`
}

// Profile holds a decoded GetPlayerPersonalShow player profile.
type Profile struct {
	AccountID      uint64      `json:"accountId"`
	Nickname       string      `json:"nickname"`
	Region         string      `json:"region"`
	Level          uint64      `json:"level"`
	Likes          uint64      `json:"likes"`
	CreatedAt      uint64      `json:"createdAt"`
	LastLoginAt    uint64      `json:"lastLoginAt"`
	ReleaseVersion string      `json:"releaseVersion"`
	Signature      string      `json:"signature"`
	CreditScore    uint64      `json:"creditScore"`
	Clan           *ClanInfo   `json:"clan"`
	ClanLeader     *LeaderInfo `json:"clanLeader"`
	Pet            *PetInfo    `json:"pet"`
	ModeStats      []ModeStat  `json:"modeStats,omitempty"`
}

type LookupAttempt struct {
	ServerURL string `json:"serverUrl"`
	Cluster   string `json:"cluster"`
	Message   string `json:"message"`
}

type LookupResult struct {
	AccountID uint64          `json:"accountId"`
	Cluster   string          `json:"cluster"`
	ServerURL string          `json:"serverUrl"`
	Profile   *Profile        `json:"profile"`
	Attempts  []LookupAttempt `json:"attempts"`
}

type RegisterResult struct {
	Success  bool   `json:"success"`
	Status   int    `json:"status"`
	Message  string `json:"message,omitempty"`
	Nickname string `json:"nickname"`
	Region   string `json:"region"`
	IP       string `json:"ip,omitempty"`
}

type AccountResult struct {
	Guest
	Nickname string   `json:"nickname"`
	Region   string   `json:"region"`
	Session  *Session `json:"session"`
}

type Options struct {
	ReleaseVersion string
	LoginURL       string
	Host           string
	IP             string
	StopOnError    bool
}
