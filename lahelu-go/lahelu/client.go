package lahelu

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	BaseURL   = "https://lahelu.com"
	userAgent = "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36"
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
	return out, nil
}

func withCursor(cursor string, extra map[string]string) url.Values {
	q := url.Values{}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	for k, v := range extra {
		if v != "" {
			q.Set(k, v)
		}
	}
	return q
}

func Constants() (map[string]any, error) {
	return getJSON("/api/basic/get-constant", nil)
}

func SearchMeme(query, cursor string) (map[string]any, error) {
	return getJSON("/api/post/get-search", withCursor(cursor, map[string]string{"query": strings.TrimSpace(query)}))
}

func HashtagPosts(hashtag, cursor string) (map[string]any, error) {
	return getJSON("/api/post/get-hashtag-posts", withCursor(cursor, map[string]string{"hashtag": strings.TrimPrefix(strings.TrimSpace(hashtag), "#")}))
}

func TopicPosts(topicID, cursor string) (map[string]any, error) {
	return getJSON("/api/post/get-topic-posts", withCursor(cursor, map[string]string{"topicId": topicID}))
}

func UserPosts(userID, cursor string) (map[string]any, error) {
	return getJSON("/api/post/get-user-posts", withCursor(cursor, map[string]string{"userId": userID}))
}

func SearchUser(query, cursor string) (map[string]any, error) {
	return getJSON("/api/user/get-search", withCursor(cursor, map[string]string{"query": strings.TrimSpace(query)}))
}

func Stalk(username string) (map[string]any, error) {
	return getJSON("/api/user/get-username", url.Values{"username": {strings.TrimSpace(username)}})
}

func Topics(cursor string) (map[string]any, error) {
	return getJSON("/api/topic/get-topics", withCursor(cursor, nil))
}

func SearchTopic(query, cursor string) (map[string]any, error) {
	return getJSON("/api/topic/get-search", withCursor(cursor, map[string]string{"query": strings.TrimSpace(query)}))
}

func Comments(postID, cursor string) (map[string]any, error) {
	return getJSON("/api/comment/get-post-comments", withCursor(cursor, map[string]string{"postId": postID}))
}

func Replies(commentID, cursor string) (map[string]any, error) {
	return getJSON("/api/comment/get-replies", withCursor(cursor, map[string]string{"commentId": commentID}))
}
