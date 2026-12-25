package pintarnya

import (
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
	BaseURL   = "https://api.pintarnya.com"
	userAgent = "okhttp/4.12.0"
)

var httpClient = &http.Client{Timeout: 20 * time.Second}

func getJSON(path string, params url.Values) (map[string]any, error) {
	target := BaseURL + path
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d on %s", resp.StatusCode, target)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if d, ok := out["data"].(map[string]any); ok {
		return d, nil
	}
	return out, nil
}

func SearchJobs(query string, page, pageSize int, extra map[string]string) (map[string]any, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	q := url.Values{
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(pageSize)},
	}
	if s := strings.TrimSpace(query); s != "" {
		q.Set("search", s)
	}
	for k, v := range extra {
		if v != "" {
			q.Set(k, v)
		}
	}
	return getJSON("/api/pk/job", q)
}

func SimilarJobs(jobID any) (map[string]any, error) {
	return getJSON("/api/pk/similar-job/"+url.PathEscape(fmt.Sprint(jobID)), nil)
}

func EmployerJobs(employerID any, page, pageSize int) (map[string]any, error) {
	return SearchJobs("", page, pageSize, map[string]string{"employer_id": fmt.Sprint(employerID)})
}

func Filters() (map[string]any, error) {
	return getJSON("/api/pk/job-filters", nil)
}

func Categories() (map[string]any, error) {
	return getJSON("/api/pk/job-category", nil)
}

func Locations(page, pageSize int) (map[string]any, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 100
	}
	return getJSON("/api/location", url.Values{
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(pageSize)},
	})
}

func SearchSuggestions() (map[string]any, error) {
	return getJSON("/api/pk/search-suggestions", nil)
}

func Merchandising() (map[string]any, error) {
	return getJSON("/api/pk/merchandising", nil)
}
