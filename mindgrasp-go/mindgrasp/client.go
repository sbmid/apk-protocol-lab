package mindgrasp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	APIBase    = "https://api.mindgrasp.ai"
	NewEraBase = "https://api-backend-newera.mindgrasp.ai"
	Origin     = "https://www.mindgrasp.ai"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	ytRe       = regexp.MustCompile(`(?i)(youtube\.com/(watch|embed|live|shorts)|youtu\.be/)`)
	vimeoRe    = regexp.MustCompile(`(?i)vimeo\.com/\d+`)
	httpRe     = regexp.MustCompile(`(?i)^https?://`)
)

type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

type ToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Live        bool   `json:"live"`
}

func Tools() []ToolInfo {
	return []ToolInfo{
		{"summarize", "AI Summarizer (text, article URL, YouTube, file)", "/ai-summarizer/text", true},
		{"transcribeYoutube", "AI Transcriber (YouTube URL)", "/ai-transcriber", true},
		{"notes", "AI Notes", "/note-taking/smart-notes", true},
		{"flashcards", "AI Flashcard Maker", "/flashcard-maker", true},
		{"quiz", "AI Quiz Maker", "/quiz-maker", true},
		{"paraphrase", "Paraphraser", "/paraphraser", true},
		{"grammarCheck", "Grammar Checker", "/grammar-checker", true},
		{"plagiarismReview", "Plagiarism Checker (originality review)", "/plagiarism-checker", true},
		{"homeworkHelper", "Homework Helper", "/learning-tools/homework-helper", true},
		{"mathSolver", "Math Solver", "/learning-tools/math-solver", true},
		{"questionGenerator", "Question Generator", "/learning-tools/question-generator", true},
		{"practiceTest", "Practice Test", "/learning-tools/practice-test", true},
		{"essayWriter", "Essay Writer", "/learning-tools/essay-writer", true},
		{"thesisGenerator", "Thesis Generator", "/learning-tools/thesis-generator", true},
		{"academicWriter", "Academic Writer", "/learning-tools/academic-writer", true},
		{"studySession", "Study session app (upload, chat tutor, saved sessions)", "https://app.mindgrasp.ai/", false},
		{"pdfReader", "PDF Reader chat", "/learning-tools/pdf-reader", false},
	}
}

type Options struct {
	Language  string
	TimeoutMs int
}

func langOf(o *Options) string {
	if o != nil && o.Language != "" {
		return o.Language
	}
	return "en"
}

func timeoutOf(o *Options) time.Duration {
	if o != nil && o.TimeoutMs > 0 {
		return time.Duration(o.TimeoutMs) * time.Millisecond
	}
	return 180 * time.Second
}

func sourceOf(input string) (map[string]any, error) {
	t := strings.TrimSpace(input)
	if t == "" {
		return nil, &APIError{"INVALID_INPUT", "Input is empty"}
	}
	if httpRe.MatchString(t) {
		if ytRe.MatchString(t) {
			return map[string]any{"type": "multimedia", "source_type": "video/youtube", "url": t}, nil
		}
		if vimeoRe.MatchString(t) {
			return map[string]any{"type": "multimedia", "source_type": "video/vimeo", "url": t}, nil
		}
		return map[string]any{"type": "url", "url": t}, nil
	}
	return map[string]any{"type": "text", "content": t}, nil
}

func postJSON(base, path string, body any) (map[string]any, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", base+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", Origin)
	req.Header.Set("Referer", Origin+"/")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, &APIError{"NETWORK", "Mindgrasp unreachable: " + err.Error()}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	text := string(raw)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == 429 {
			code := "RATE_LIMIT"
			if strings.Contains(strings.ToLower(text), "limit for this tool") {
				code = "QUOTA"
			}
			return nil, &APIError{code, "Mindgrasp guest quota (2x per tool per 24h) exceeded or rate limited"}
		}
		if resp.StatusCode == 404 {
			return nil, &APIError{"NOT_FOUND", "Mindgrasp tool or task not found"}
		}
		if resp.StatusCode == 400 || resp.StatusCode == 422 {
			return nil, &APIError{"INVALID_INPUT", fmt.Sprintf("Input rejected (%d): %s", resp.StatusCode, text)}
		}
		return nil, &APIError{"NOT_LIVE", fmt.Sprintf("Mindgrasp returned %d: %s", resp.StatusCode, text)}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, &APIError{"NOT_LIVE", "Invalid JSON response from Mindgrasp"}
	}
	return out, nil
}

func pollTask(base, taskID string, timeout time.Duration) (map[string]any, error) {
	deadline := time.Now().Add(timeout)
	target := base + "/public/task/status/" + url.PathEscape(taskID)
	for time.Now().Before(deadline) {
		req, err := http.NewRequest("GET", target, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Origin", Origin)
		resp, err := httpClient.Do(req)
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == 404 {
			return nil, &APIError{"NOT_FOUND", "Mindgrasp task not found"}
		}
		var data struct {
			Status string         `json:"status"`
			Result map[string]any `json:"result"`
		}
		_ = json.Unmarshal(raw, &data)
		if data.Status == "SUCCESS" {
			return data.Result, nil
		}
		if data.Status == "FAILURE" {
			return nil, &APIError{"NOT_LIVE", "Mindgrasp task failed to process"}
		}
		time.Sleep(2 * time.Second)
	}
	return nil, &APIError{"TIMEOUT", "Mindgrasp task polling timed out"}
}

func runTask(base, path string, body map[string]any, opts *Options) (map[string]any, error) {
	created, err := postJSON(base, path, body)
	if err != nil {
		return nil, err
	}
	taskID, _ := created["task_id"].(string)
	if taskID == "" {
		return nil, &APIError{"NOT_LIVE", "Mindgrasp did not return a task_id"}
	}
	return pollTask(base, taskID, timeoutOf(opts))
}

func Summarize(input string, opts *Options) (map[string]any, error) {
	src, err := sourceOf(input)
	if err != nil {
		return nil, err
	}
	return runTask(NewEraBase, "/public/summary", map[string]any{
		"source":   src,
		"language": langOf(opts),
	}, opts)
}

func TranscribeYouTube(youtubeURL string, opts *Options) (map[string]any, error) {
	return Summarize(youtubeURL, opts)
}

func Notes(input string, opts *Options) (map[string]any, error) {
	src, err := sourceOf(input)
	if err != nil {
		return nil, err
	}
	return runTask(APIBase, "/public/notes", map[string]any{
		"source":   src,
		"language": langOf(opts),
	}, opts)
}

func Flashcards(input string, opts *Options) (map[string]any, error) {
	src, err := sourceOf(input)
	if err != nil {
		return nil, err
	}
	return runTask(APIBase, "/public/flashcards", map[string]any{
		"source":   src,
		"language": langOf(opts),
	}, opts)
}

func Quiz(input string, quantity int, opts *Options) (map[string]any, error) {
	if quantity <= 0 {
		quantity = 5
	}
	src, err := sourceOf(input)
	if err != nil {
		return nil, err
	}
	return runTask(APIBase, "/public/quiz", map[string]any{
		"source":         src,
		"language":       langOf(opts),
		"quantity":       quantity,
		"question_types": []string{"multiple_choice", "true_false"},
	}, opts)
}

func runTool(name, input string, extra map[string]any, opts *Options) (string, error) {
	src, err := sourceOf(input)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"source":   src,
		"language": langOf(opts),
	}
	for k, v := range extra {
		body[k] = v
	}
	res, err := runTask(APIBase, "/public/tools/"+name, body, opts)
	if err != nil {
		return "", err
	}
	content, _ := res["content"].(string)
	return content, nil
}

func Paraphrase(input string, opts *Options) (string, error) {
	return runTool("paraphrase", input, map[string]any{
		"style":           "clear",
		"length":          "similar",
		"explain_changes": false,
	}, opts)
}

func GrammarCheck(input string, opts *Options) (string, error) {
	return runTool("grammar-check", input, map[string]any{
		"writing_type":      "general",
		"mode":              "grammar-clarity",
		"show_explanations": true,
	}, opts)
}

func PlagiarismReview(input string, opts *Options) (string, error) {
	return runTool("plagiarism-review", input, map[string]any{
		"mode":        "originality",
		"has_sources": false,
	}, opts)
}

func HomeworkHelper(input string, opts *Options) (string, error) {
	return runTool("homework-helper", input, map[string]any{
		"subject": "Any Subject",
	}, opts)
}

func MathSolver(input string, opts *Options) (string, error) {
	return runTool("math-solver", input, map[string]any{
		"math_topic": "Auto-Detect",
	}, opts)
}

func QuestionGenerator(input string, count int, opts *Options) (string, error) {
	if count <= 0 {
		count = 5
	}
	return runTool("question-generator", input, map[string]any{
		"question_type":  "Mixed",
		"question_count": count,
		"difficulty":     "Easy",
	}, opts)
}

func PracticeTest(input string, count int, opts *Options) (string, error) {
	if count <= 0 {
		count = 5
	}
	return runTool("practice-test", input, map[string]any{
		"test_format":    "mixed",
		"question_count": count,
	}, opts)
}

func EssayWriter(input string, opts *Options) (string, error) {
	return runTool("essay-writer", input, map[string]any{
		"citation_format":  "APA",
		"search_citations": false,
	}, opts)
}

func ThesisGenerator(input string, opts *Options) (string, error) {
	return runTool("thesis-generator", input, map[string]any{
		"essay_type": "Argumentative",
	}, opts)
}

func AcademicWriter(input string, opts *Options) (string, error) {
	return runTool("academic-writer", input, map[string]any{
		"paper_type":      "research-paper",
		"citation_format": "APA",
		"page_length":     5,
	}, opts)
}
