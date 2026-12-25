package kompas

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	tagRe      = regexp.MustCompile(`<[^>]+>`)
	spaceRe    = regexp.MustCompile(`\s+`)
	locRe      = regexp.MustCompile(`<loc>(?:<!\[CDATA\[)?([^<\]]+)(?:\]\]>)?</loc>`)
	prayerRe   = regexp.MustCompile(`Subuh (\d{2}:\d{2}) Terbit (\d{2}:\d{2}) Dzuhur (\d{2}:\d{2}) Ashar (\d{2}:\d{2}) Maghrib (\d{2}:\d{2}) Isya (\d{2}:\d{2})`)
	monthlyRe  = regexp.MustCompile(`(Senin|Selasa|Rabu|Kamis|Jumat|Sabtu|Minggu) (\d{2}/\d{2}/\d{4}) (\d{2}:\d{2}) (\d{2}:\d{2}) (\d{2}:\d{2}) (\d{2}:\d{2}) (\d{2}:\d{2}) (\d{2}:\d{2})`)
)

var Channels = []string{
	"nasional", "money", "tekno", "bola", "lifestyle", "health", "travel",
	"regional", "tren", "hype", "edukasi", "properti", "food", "sains", "kolom",
}

type SitemapResult struct {
	Total int      `json:"total"`
	URLs  []string `json:"urls"`
}

type MostCommentedItem struct {
	Title        string `json:"title"`
	URL          string `json:"url"`
	Comments     any    `json:"comments"`
	Image        string `json:"image,omitempty"`
	ChannelLabel string `json:"channelLabel,omitempty"`
}

type MostCommentedResult struct {
	Total int                 `json:"total"`
	Items []MostCommentedItem `json:"items"`
}

type PrayerDay struct {
	Day     string `json:"day,omitempty"`
	Date    string `json:"date,omitempty"`
	Subuh   string `json:"subuh"`
	Terbit  string `json:"terbit"`
	Dzuhur  string `json:"dzuhur"`
	Ashar   string `json:"ashar"`
	Maghrib string `json:"maghrib"`
	Isya    string `json:"isya"`
}

type JadwalSholatResult struct {
	City    string      `json:"city"`
	Today   PrayerDay   `json:"today"`
	Monthly []PrayerDay `json:"monthly"`
	URL     string      `json:"url"`
}

func stripText(html string) string {
	s := tagRe.ReplaceAllString(html, " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

func fetch(target string) (string, error) {
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d on %s", resp.StatusCode, target)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func Sitemap() (*SitemapResult, error) {
	raw, err := fetch("https://www.kompas.com/sitemap.xml")
	if err != nil {
		return nil, err
	}
	matches := locRe.FindAllStringSubmatch(raw, -1)
	urls := make([]string, 0, len(matches))
	for _, m := range matches {
		urls = append(urls, strings.TrimSpace(m[1]))
	}
	return &SitemapResult{Total: len(urls), URLs: urls}, nil
}

func MostCommented() (*MostCommentedResult, error) {
	raw, err := fetch("https://apiscomment.kompas.com/most-commented")
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data []struct {
			Title     string `json:"title"`
			URLPage   string `json:"url_page"`
			Total     any    `json:"total"`
			Thumbnail string `json:"thumbnail"`
			Kanal     string `json:"kanal"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, err
	}
	items := make([]MostCommentedItem, 0, len(payload.Data))
	for _, x := range payload.Data {
		items = append(items, MostCommentedItem{
			Title:        x.Title,
			URL:          x.URLPage,
			Comments:     x.Total,
			Image:        x.Thumbnail,
			ChannelLabel: x.Kanal,
		})
	}
	return &MostCommentedResult{Total: len(items), Items: items}, nil
}

func JadwalSholat(city string) (*JadwalSholatResult, error) {
	slug := strings.ToLower(strings.TrimSpace(city))
	if slug == "" {
		slug = "jakarta"
	}
	slug = strings.ReplaceAll(slug, " ", "-")
	target := "https://www.kompas.com/jadwal-sholat/kota-" + url.PathEscape(slug)
	raw, err := fetch(target)
	if err != nil {
		return nil, err
	}
	t := stripText(raw)
	todayMatch := prayerRe.FindStringSubmatch(t)
	if len(todayMatch) < 7 {
		return nil, fmt.Errorf("NOT_FOUND: prayer schedule not found for %s", city)
	}
	var monthly []PrayerDay
	for _, m := range monthlyRe.FindAllStringSubmatch(t, -1) {
		monthly = append(monthly, PrayerDay{
			Day: m[1], Date: m[2], Subuh: m[3], Terbit: m[4],
			Dzuhur: m[5], Ashar: m[6], Maghrib: m[7], Isya: m[8],
		})
	}
	return &JadwalSholatResult{
		City: slug,
		Today: PrayerDay{
			Subuh: todayMatch[1], Terbit: todayMatch[2], Dzuhur: todayMatch[3],
			Ashar: todayMatch[4], Maghrib: todayMatch[5], Isya: todayMatch[6],
		},
		Monthly: monthly,
		URL:     target,
	}, nil
}
