package pss

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

const BaseURL = "https://api.pixelstarships.com"

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	attrRe     = regexp.MustCompile(`(\w+)="([^"]*)"`)
	elemRe     = regexp.MustCompile(`<(Alliance|StarSystem|User|Setting)\s+([^>]*)/?>`)
)

func getXML(path string, params url.Values) (string, error) {
	target := BaseURL + path
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	resp, err := httpClient.Get(target)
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

func parseAttrs(s string) map[string]string {
	out := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(s, -1) {
		out[m[1]] = m[2]
	}
	return out
}

func parseElements(xmlBody, tag string) []map[string]string {
	var out []map[string]string
	for _, m := range elemRe.FindAllStringSubmatch(xmlBody, -1) {
		if m[1] == tag {
			out = append(out, parseAttrs(m[2]))
		}
	}
	return out
}

func GetLatestVersion(deviceType string) (map[string]string, error) {
	if deviceType == "" {
		deviceType = "DeviceTypeAndroid"
	}
	xmlBody, err := getXML("/SettingService/GetLatestVersion3", url.Values{
		"deviceType":  {deviceType},
		"languageKey": {"en"},
	})
	if err != nil {
		return nil, err
	}
	items := parseElements(xmlBody, "Setting")
	if len(items) == 0 {
		return nil, fmt.Errorf("no Setting element in response")
	}
	return items[0], nil
}

func ListAlliancesByRanking(skip, take int) ([]map[string]string, error) {
	if take <= 0 {
		take = 5
	}
	xmlBody, err := getXML("/AllianceService/ListAlliancesByRanking", url.Values{
		"skip": {strconv.Itoa(skip)},
		"take": {strconv.Itoa(take)},
	})
	if err != nil {
		return nil, err
	}
	return parseElements(xmlBody, "Alliance"), nil
}

func ListStarSystems() ([]map[string]string, error) {
	xmlBody, err := getXML("/GalaxyService/ListStarSystems", url.Values{
		"languageKey":   {"en"},
		"designVersion": {"0"},
	})
	if err != nil {
		return nil, err
	}
	return parseElements(xmlBody, "StarSystem"), nil
}
