package unison

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	LimipediaBase = "https://limipedia.en.unisonleague.com"
	userAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	equipRe    = regexp.MustCompile(`equip_detail/(\d+)\.html"[^>]*>([^<]+)</a>`)
	abilityRe  = regexp.MustCompile(`ability_detail/(\d+)\.html"[^>]*>([^<]+)</a>`)
)

type CatalogItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

func fetchHTML(path string) (string, error) {
	target := LimipediaBase + "/" + strings.TrimPrefix(path, "/")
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

func parseUnique(html string, re *regexp.Regexp, detailPath string) []CatalogItem {
	seen := map[string]bool{}
	var out []CatalogItem
	for _, m := range re.FindAllStringSubmatch(html, -1) {
		id := m[1]
		name := strings.TrimSpace(m[2])
		if name == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, CatalogItem{
			ID:   id,
			Name: name,
			URL:  LimipediaBase + "/" + detailPath + "/" + id + ".html",
		})
	}
	return out
}

// EquipList fetches anonymous Limipedia equip catalog (category: 1=weapon, 23=protector, 4=monster; rarity: R/SR/SSR/UR).
func EquipList(categoryCode int, rarity string) ([]CatalogItem, error) {
	r := strings.ToUpper(strings.TrimSpace(rarity))
	if r == "" {
		r = "UR"
	}
	html, err := fetchHTML(fmt.Sprintf("equip_list/%d_%s.html", categoryCode, r))
	if err != nil {
		return nil, err
	}
	return parseUnique(html, equipRe, "equip_detail"), nil
}

func AbilityList() ([]CatalogItem, error) {
	html, err := fetchHTML("ability_list/index.html")
	if err != nil {
		return nil, err
	}
	return parseUnique(html, abilityRe, "ability_detail"), nil
}
