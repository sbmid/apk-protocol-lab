package seawar

type GuestIdentity struct {
	UDID      string `json:"udid"`
	DeviceID  string `json:"deviceId"`
	UserName  string `json:"userName"`
	Password  string `json:"password"`
	LoginName string `json:"loginName"`
}

type StartupResponse struct {
	AuthAddr string            `json:"AuthAddr"`
	AddrList map[string]string `json:"AddrList"`
	Error    string            `json:"Error,omitempty"`
}

type AuthResponse struct {
	Code      int    `json:"code"`
	Token     string `json:"token"`
	AccountID any    `json:"account_id"`
	UserID    int64  `json:"user_id"`
	ServerID  int16  `json:"server_id"`
}

type AllianceRef struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Abbr string `json:"abbr"`
}

type UserInfo struct {
	ID                            int64        `json:"id"`
	LocationServerID              int16        `json:"locationServerId"`
	HomeServerID                  int16        `json:"homeServerId"`
	Name                          string       `json:"name"`
	Level                         int16        `json:"level"`
	Icon                          int16        `json:"icon"`
	Power                         int64        `json:"power"`
	KillCount                     int64        `json:"killCount"`
	CityID                        int64        `json:"cityId"`
	X                             int16        `json:"x"`
	Y                             int16        `json:"y"`
	Alliance                      *AllianceRef `json:"alliance"`
	PowerRank                     int32        `json:"powerRank"`
	VIP                           int16        `json:"vip"`
	JID                           string       `json:"jid"`
	LikeNum                       int32        `json:"likeNum"`
	IsLiked                       bool         `json:"isLiked"`
	Sign                          string       `json:"sign"`
	Avatar                        string       `json:"avatar"`
	Lang                          int8         `json:"lang"`
	NationalFlag                  int16        `json:"nationalFlag"`
	BitFlag                       int16        `json:"bitFlag"`
	NewRole                       bool         `json:"newRole"`
	CityEnergy                    int32        `json:"cityEnergy"`
	CurrentAvatarFrame            int16        `json:"currentAvatarFrame"`
	BindRewardState               int8         `json:"bindRewardState"`
	NewSign                       string       `json:"newSign"`
	FavorAgent                    int16        `json:"favorAgent"`
	Skin                          int32        `json:"skin"`
	AgentPose                     int16        `json:"agentPose"`
	Faction                       int16        `json:"faction"`
	CitySkin                      int16        `json:"citySkin"`
	VIPSwitch                     bool         `json:"vipSwitch"`
	ArchiveLevel                  int16        `json:"archiveLevel"`
	BitLabel                      int64        `json:"bitLabel"`
	CityNameplate                 int16        `json:"cityNameplate"`
	ChatBubble                    int16        `json:"chatBubble"`
	ServerMap                     string       `json:"serverMap"`
	HQLevel                       int16        `json:"hqLevel"`
	CityEffect                    int16        `json:"cityEffect"`
	MainMarchSkin                 int32        `json:"mainMarchSkin"`
	KillScore                     int64        `json:"killScore"`
	BriefBackground               int32        `json:"briefBackground"`
	BriefBackgroundEffect         int32        `json:"briefBackgroundEffect"`
	MainConqueredCitySkin         int16        `json:"mainConqueredCitySkin"`
	UserNtfTime                   int16        `json:"userNtfTime"`
	UserNtfedTime                 int16        `json:"userNtfedTime"`
	AdChannel                     string       `json:"adChannel"`
	SkinAchvLevel                 int16        `json:"skinAchvLevel"`
	DailyHelpPutoutFireCount      int32        `json:"dailyHelpPutoutFireCount"`
	DailyHelpPutoutFireNextReset  int64        `json:"dailyHelpPutoutFireNextResetDt"`
}

type SearchNameEntry struct {
	Name string `json:"name"`
	ID   int64  `json:"id"`
}

type SearchNameResult struct {
	Type int16             `json:"type"`
	List []SearchNameEntry `json:"list"`
}

type SearchUserBrief struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Icon         int16  `json:"icon"`
	Power        int64  `json:"power"`
	KillCount    int64  `json:"killCount"`
	AllianceID   int32  `json:"allianceId"`
	AllianceName string `json:"allianceName"`
	AllianceAbbr string `json:"allianceAbbr"`
	ServerID     int16  `json:"serverId"`
	HQLevel      int16  `json:"hqLevel"`
	Avatar       string `json:"avatar"`
	AvatarFrame  int16  `json:"avatarFrame"`
}

type RankInfo struct {
	Rank          int32  `json:"rank"`
	Alliance      string `json:"alliance"`
	Name          string `json:"name"`
	Power         int64  `json:"power"`
	ServerID      int16  `json:"serverId"`
	Icon          int16  `json:"icon"`
	Avatar        string `json:"avatar"`
	AvatarFrame   int16  `json:"avatarFrame"`
	AllianceLogo  int16  `json:"allianceLogo"`
	AllianceColor int16  `json:"allianceColor"`
	ID            int64  `json:"id"`
	VIPLevel      int16  `json:"vipLevel"`
	FavorAgent    int16  `json:"favorAgent"`
	Skin          int32  `json:"skin"`
}

type AllianceBrief struct {
	ServerID             int16  `json:"serverId"`
	AllianceID           int32  `json:"allianceId"`
	Force                int64  `json:"force"`
	FounderID            int64  `json:"founderId"`
	FounderName          string `json:"founderName"`
	OwnerID              int64  `json:"ownerId"`
	OwnerName            string `json:"ownerName"`
	OwnerServerID        int16  `json:"ownerServerId"`
	OwnerIcon            int16  `json:"ownerIcon"`
	OwnerAvatar          string `json:"ownerAvatar"`
	Color                int16  `json:"color"`
	Logo                 int16  `json:"logo"`
	Name                 string `json:"name"`
	Abbr                 string `json:"abbr"`
	Lang                 string `json:"lang"`
	Desc                 string `json:"desc"`
	Headline             string `json:"headline"`
	Open                 bool   `json:"open"`
	MemberCount          int16  `json:"memberCount"`
	MaxMemberCount       int16  `json:"maxMemberCount"`
	GiftLevel            int16  `json:"giftLevel"`
	GiftPoints           int64  `json:"giftPoints"`
	GiftFortunePoints    int64  `json:"giftFortunePoints"`
	LandCount            int64  `json:"landCount"`
	Glory                int16  `json:"glory"`
	GameInstructor       bool   `json:"gameInstructor"`
	Power                int64  `json:"power"`
	Level                int32  `json:"level"`
	Funds                int64  `json:"funds"`
	Cash                 int64  `json:"cash"`
	MaxCash              int64  `json:"maxCash"`
	DescEditor           string `json:"descEditor"`
	DescEditTime         int64  `json:"descEditTime"`
	KvkCash              int64  `json:"kvkCash"`
	KvkMaxCash           int64  `json:"kvkMaxCash"`
	JoinHQLevel          int16  `json:"joinHqLevel"`
	JoinPower            int64  `json:"joinPower"`
	CurAsBoardDifficulty int8   `json:"curAsBoardDifficulty"`
	IsMercenary          bool   `json:"isMercenary"`
}

type AllianceMember struct {
	UserID             int64  `json:"userId"`
	Name               string `json:"name"`
	Rank               int16  `json:"rank"`
	Force              int64  `json:"force"`
	Title              int16  `json:"title"`
	Icon               int16  `json:"icon"`
	Avatar             string `json:"avatar"`
	KillCount          int64  `json:"killCount"`
	LastOfflineTime    int64  `json:"lastOfflineTime"`
	LandCount          int64  `json:"landCount"`
	ServerID           int16  `json:"serverId"`
	X                  int16  `json:"x"`
	Y                  int16  `json:"y"`
	MapGUID            int64  `json:"mapGuid"`
	AvatarFrame        int16  `json:"avatarFrame"`
	MonumentID         int64  `json:"monumentId"`
	CityID             int64  `json:"cityId"`
	WeeklyDonate       int64  `json:"weeklyDonate"`
	WeeklyHelp         int64  `json:"weeklyHelp"`
	LandResFull        bool   `json:"landResFull"`
	VIP                int16  `json:"vip"`
	KvkLandResFull     bool   `json:"kvkLandResFull"`
	IsMinor            bool   `json:"isMinor"`
	StrongNtfTimestamp int64  `json:"strongNtfTimestamp"`
}

type SearchAllianceResult struct {
	Type int16           `json:"type"`
	List []AllianceBrief `json:"list"`
}

type AllianceMembersResult struct {
	Brief   AllianceBrief    `json:"brief"`
	Members []AllianceMember `json:"members"`
}

type StatEntry struct {
	Type  int16 `json:"type"`
	Value int64 `json:"value"`
}

type UserStatistics struct {
	UserID int64       `json:"userId"`
	Infos  []StatEntry `json:"infos"`
}
