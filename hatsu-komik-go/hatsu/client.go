package hatsu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	BaseURL   = "https://new.hatsu.to"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"
)

var (
	httpClient = &http.Client{Timeout: 20 * time.Second}
	tagRe      = regexp.MustCompile(`<[^>]+>`)
	spaceRe    = regexp.MustCompile(`\s+`)
	slugRe     = regexp.MustCompile(`/manga/([^/?#]+)`)
)

type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

type GenreRef struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Genre struct {
	ID    any    `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count any    `json:"count"`
	URL   string `json:"url"`
}

type ChapterRef struct {
	ID        any    `json:"id"`
	Number    any    `json:"number"`
	Title     string `json:"title,omitempty"`
	Slug      string `json:"slug,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

type Card struct {
	ID            any         `json:"id"`
	Slug          string      `json:"slug"`
	Title         string      `json:"title"`
	URL           string      `json:"url"`
	Cover         string      `json:"cover,omitempty"`
	Type          string      `json:"type,omitempty"`
	Status        string      `json:"status,omitempty"`
	IsAdult       any         `json:"isAdult"`
	Score         any         `json:"score"`
	Views         any         `json:"views"`
	Genres        []GenreRef  `json:"genres"`
	LatestChapter *ChapterRef `json:"latestChapter"`
	ChaptersCount any         `json:"chaptersCount"`
	CreatedAt     string      `json:"createdAt,omitempty"`
	UpdatedAt     string      `json:"updatedAt,omitempty"`
}

type ProjectResult struct {
	Total any    `json:"total"`
	Items []Card `json:"items"`
}

type HomeResult struct {
	Featured    []Card        `json:"featured"`
	New         []Card        `json:"new"`
	Updated     []Card        `json:"updated"`
	Project     ProjectResult `json:"project"`
	Genres      []Genre       `json:"genres"`
	TotalGenres int           `json:"totalGenres"`
}

type SearchResult struct {
	Query string `json:"query"`
	Page  int    `json:"page"`
	Total int    `json:"total"`
	Items []Card `json:"items"`
}

type CatalogOptions struct {
	Query    string
	Genre    string
	Author   string
	Artist   string
	Type     string
	Status   string
	YearFrom int
	YearTo   int
	Page     int
	SortBy   string
	Sort     string
}

type CatalogResult struct {
	Page  int    `json:"page"`
	Total any    `json:"total"`
	Items []Card `json:"items"`
}

type ByGenreOptions struct {
	Page   int
	Limit  int
	Type   string
	Status string
	Sort   string
}

type ByGenreResult struct {
	Genre      *GenreDetail `json:"genre"`
	Page       any          `json:"page"`
	Total      any          `json:"total"`
	TotalPages any          `json:"totalPages"`
	Items      []Card       `json:"items"`
}

type GenreDetail struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description,omitempty"`
}

type Person struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Detail struct {
	ID              any          `json:"id"`
	Slug            string       `json:"slug"`
	Title           string       `json:"title"`
	URL             string       `json:"url"`
	Synopsis        string       `json:"synopsis,omitempty"`
	Cover           string       `json:"cover,omitempty"`
	Background      string       `json:"background,omitempty"`
	Type            string       `json:"type,omitempty"`
	Status          string       `json:"status,omitempty"`
	IsProject       any          `json:"isProject"`
	IsAdult         any          `json:"isAdult"`
	AlternateTitles []any        `json:"alternateTitles"`
	Genres          []GenreRef   `json:"genres"`
	Authors         []Person     `json:"authors"`
	Artists         []Person     `json:"artists"`
	Score           any          `json:"score"`
	Views           any          `json:"views"`
	Rank            any          `json:"rank"`
	ChaptersCount   any          `json:"chaptersCount"`
	FirstChapter    *ChapterRef  `json:"firstChapter"`
	LatestChapter   *ChapterRef  `json:"latestChapter"`
	Chapters        []ChapterRef `json:"chapters"`
	CreatedAt       string       `json:"createdAt,omitempty"`
	UpdatedAt       string       `json:"updatedAt,omitempty"`
}

type ChaptersResult struct {
	Slug  string       `json:"slug"`
	Total int          `json:"total"`
	Items []ChapterRef `json:"items"`
}

type PageImage struct {
	Page  any    `json:"page"`
	Image string `json:"image"`
}

type ChapterManga struct {
	ID      any    `json:"id"`
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Cover   string `json:"cover,omitempty"`
	IsAdult any    `json:"isAdult"`
}

type Chapter struct {
	ID          any           `json:"id"`
	Slug        string        `json:"slug"`
	Title       string        `json:"title"`
	Number      any           `json:"number"`
	URL         string        `json:"url"`
	Manga       *ChapterManga `json:"manga"`
	IsAdult     any           `json:"isAdult"`
	TotalPages  int           `json:"totalPages"`
	Pages       []PageImage   `json:"pages"`
	PrevChapter *ChapterRef   `json:"prevChapter"`
	NextChapter *ChapterRef   `json:"nextChapter"`
	CreatedAt   string        `json:"createdAt,omitempty"`
	UpdatedAt   string        `json:"updatedAt,omitempty"`
}

func api(path string, query map[string]string) (any, error) {
	u, err := url.Parse(BaseURL + path)
	if err != nil {
		return nil, &APIError{"NOT_LIVE", err.Error()}
	}
	q := u.Query()
	for k, v := range query {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, &APIError{"NOT_LIVE", err.Error()}
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, &APIError{"NOT_LIVE", "Hatsu is unreachable from this network"}
	}
	defer resp.Body.Close()

	var body struct {
		Success bool   `json:"success"`
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    any    `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, &APIError{"NOT_LIVE", "Hatsu response is not valid JSON"}
	}
	if !body.Success {
		if body.Code == 404 {
			msg := body.Message
			if msg == "" {
				msg = "Not found"
			}
			return nil, &APIError{"NOT_FOUND", msg}
		}
		msg := body.Message
		if msg == "" {
			msg = "Hatsu request failed"
		}
		return nil, &APIError{"NOT_LIVE", msg}
	}
	return body.Data, nil
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func asSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func str(m map[string]any, k string) string {
	if s, ok := m[k].(string); ok {
		return s
	}
	return ""
}

func cleanHTML(html string) string {
	if html == "" {
		return ""
	}
	s := tagRe.ReplaceAllString(html, " ")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

func parseGenres(v any) []GenreRef {
	var out []GenreRef
	for _, it := range asSlice(v) {
		m := asMap(it)
		out = append(out, GenreRef{Name: str(m, "name"), Slug: str(m, "slug")})
	}
	if out == nil {
		return []GenreRef{}
	}
	return out
}

func parseChapterRef(v any) *ChapterRef {
	m, ok := v.(map[string]any)
	if !ok || m == nil {
		return nil
	}
	return &ChapterRef{
		ID:        m["id"],
		Number:    m["number"],
		Title:     str(m, "title"),
		Slug:      str(m, "slug"),
		CreatedAt: str(m, "createdAt"),
	}
}

func parseCard(v any) Card {
	item := asMap(v)
	manga := item
	if inner, ok := item["manga"].(map[string]any); ok && inner != nil {
		manga = inner
	}
	meta := asMap(manga["metadata"])
	if len(meta) == 0 {
		meta = asMap(item["metadata"])
	}
	score := meta["score"]
	if score == nil {
		score = item["score"]
	}
	rawGenres := meta["genre"]
	if rawGenres == nil {
		rawGenres = item["genre"]
	}
	var latest *ChapterRef
	if chs := asSlice(manga["chapter"]); len(chs) > 0 {
		latest = parseChapterRef(chs[0])
	}
	updatedAt := str(manga, "updatedAt")
	if updatedAt == "" {
		updatedAt = str(manga, "lastUpdated")
	}
	slug := str(manga, "slug")
	return Card{
		ID:            manga["id"],
		Slug:          slug,
		Title:         str(manga, "title"),
		URL:           BaseURL + "/manga/" + slug,
		Cover:         str(manga, "featuredImage"),
		Type:          str(manga, "type"),
		Status:        str(manga, "status"),
		IsAdult:       manga["isAdult"],
		Score:         score,
		Views:         meta["views"],
		Genres:        parseGenres(rawGenres),
		LatestChapter: latest,
		ChaptersCount: manga["chaptersCount"],
		CreatedAt:     str(manga, "createdAt"),
		UpdatedAt:     updatedAt,
	}
}

func parseCards(v any) []Card {
	var out []Card
	for _, it := range asSlice(v) {
		if it != nil {
			out = append(out, parseCard(it))
		}
	}
	if out == nil {
		return []Card{}
	}
	return out
}

func slugOf(input string) (string, error) {
	raw := strings.TrimSpace(input)
	if m := slugRe.FindStringSubmatch(raw); len(m) > 1 {
		raw = m[1]
	}
	slug := strings.Trim(raw, "/")
	if slug == "" {
		return "", &APIError{"INVALID_INPUT", "Comic slug is required"}
	}
	if dec, err := url.PathUnescape(slug); err == nil {
		return dec, nil
	}
	return slug, nil
}

func Featured() ([]Card, error) {
	d, err := api("/api/public/manga/featured", nil)
	if err != nil {
		return nil, err
	}
	return parseCards(d), nil
}

func NewReleases() ([]Card, error) {
	d, err := api("/api/public/manga/new", nil)
	if err != nil {
		return nil, err
	}
	return parseCards(d), nil
}

func Updated() ([]Card, error) {
	d, err := api("/api/public/manga/updated", nil)
	if err != nil {
		return nil, err
	}
	return parseCards(d), nil
}

func Project(limit int) (*ProjectResult, error) {
	if limit <= 0 {
		limit = 12
	}
	d, err := api("/api/public/manga/project", map[string]string{
		"layout": "vertical",
		"limit":  strconv.Itoa(limit),
	})
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	return &ProjectResult{Total: m["total"], Items: parseCards(m["project"])}, nil
}

func Genres() ([]Genre, error) {
	d, err := api("/api/user/genres", nil)
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	var out []Genre
	for _, it := range asSlice(m["allGenres"]) {
		g := asMap(it)
		slug := str(g, "slug")
		out = append(out, Genre{
			ID:    g["id"],
			Name:  str(g, "name"),
			Slug:  slug,
			Count: g["count"],
			URL:   BaseURL + "/genre/" + slug,
		})
	}
	return out, nil
}

func Home() (*HomeResult, error) {
	feat, err := Featured()
	if err != nil {
		return nil, err
	}
	newItems, err := NewReleases()
	if err != nil {
		return nil, err
	}
	upd, err := Updated()
	if err != nil {
		return nil, err
	}
	proj, err := Project(12)
	if err != nil {
		return nil, err
	}
	gs, err := Genres()
	if err != nil {
		return nil, err
	}
	top := gs
	if len(top) > 12 {
		top = top[:12]
	}
	return &HomeResult{
		Featured:    feat,
		New:         newItems,
		Updated:     upd,
		Project:     *proj,
		Genres:      top,
		TotalGenres: len(gs),
	}, nil
}

func QuickSearch(query string) ([]Card, error) {
	q := strings.TrimSpace(query)
	if len(q) < 3 {
		return nil, &APIError{"INVALID_INPUT", "Query must be at least 3 characters"}
	}
	d, err := api("/api/public/quick-search", map[string]string{"query": q})
	if err != nil {
		return nil, err
	}
	return parseCards(d), nil
}

func Search(query string, page int) (*SearchResult, error) {
	q := strings.TrimSpace(query)
	if len(q) < 3 {
		return nil, &APIError{"INVALID_INPUT", "Query must be at least 3 characters"}
	}
	if page <= 0 {
		page = 1
	}
	d, err := api("/api/public/manga/search", map[string]string{"q": q, "page": strconv.Itoa(page)})
	if err != nil {
		return nil, err
	}
	items := parseCards(d)
	return &SearchResult{Query: q, Page: page, Total: len(items), Items: items}, nil
}

func Catalog(opts CatalogOptions) (*CatalogResult, error) {
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	q := map[string]string{"page": strconv.Itoa(page)}
	if len(strings.TrimSpace(opts.Query)) >= 3 {
		q["query"] = strings.TrimSpace(opts.Query)
	}
	if opts.Genre != "" {
		gs, err := Genres()
		if err != nil {
			return nil, err
		}
		want := strings.ToLower(opts.Genre)
		var found *Genre
		for i := range gs {
			if gs[i].Slug == want || strings.ToLower(gs[i].Name) == want || fmt.Sprint(gs[i].ID) == opts.Genre {
				found = &gs[i]
				break
			}
		}
		if found == nil {
			return nil, &APIError{"NOT_FOUND", "Genre not found: " + opts.Genre}
		}
		q["genre"] = fmt.Sprint(found.ID)
	}
	if opts.Author != "" {
		q["author"] = opts.Author
	}
	if opts.Artist != "" {
		q["artist"] = opts.Artist
	}
	if opts.Type != "" {
		q["type"] = strings.ToUpper(opts.Type)
	}
	if opts.Status != "" {
		q["status"] = strings.ToUpper(opts.Status)
	}
	if opts.YearFrom > 0 {
		q["yearFrom"] = strconv.Itoa(opts.YearFrom)
	}
	if opts.YearTo > 0 {
		q["yearTo"] = strconv.Itoa(opts.YearTo)
	}
	if opts.SortBy != "" {
		q["sortBy"] = opts.SortBy
	}
	if opts.Sort != "" {
		q["sort"] = opts.Sort
	}
	d, err := api("/api/public/library/search", q)
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	return &CatalogResult{Page: page, Total: m["total"], Items: parseCards(m["mangas"])}, nil
}

func ByGenre(slug string, opts ByGenreOptions) (*ByGenreResult, error) {
	clean := strings.ToLower(strings.TrimSpace(slug))
	if clean == "" {
		return nil, &APIError{"INVALID_INPUT", "Genre slug is required"}
	}
	page := opts.Page
	if page <= 0 {
		page = 1
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 24
	}
	sortVal := opts.Sort
	if sortVal == "" {
		sortVal = "popular"
	}
	d, err := api("/api/public/group/genre", map[string]string{
		"slug":   clean,
		"page":   strconv.Itoa(page),
		"limit":  strconv.Itoa(limit),
		"type":   strings.ToUpper(opts.Type),
		"status": strings.ToUpper(opts.Status),
		"sort":   sortVal,
	})
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	var gd *GenreDetail
	if gm, ok := m["genre"].(map[string]any); ok && gm != nil {
		gd = &GenreDetail{Name: str(gm, "name"), Slug: str(gm, "slug"), Description: str(gm, "description")}
	}
	return &ByGenreResult{
		Genre:      gd,
		Page:       m["page"],
		Total:      m["total"],
		TotalPages: m["totalPages"],
		Items:      parseCards(m["items"]),
	}, nil
}

func GetDetail(input string) (*Detail, error) {
	slug, err := slugOf(input)
	if err != nil {
		return nil, err
	}
	d, err := api("/api/public/manga/"+url.PathEscape(slug), nil)
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	meta := asMap(m["metadata"])
	chWrap := asMap(m["chapters"])
	chList := []ChapterRef{}
	for _, it := range asSlice(chWrap["chapters"]) {
		if ref := parseChapterRef(it); ref != nil {
			chList = append(chList, *ref)
		}
	}
	authors := []Person{}
	for _, it := range asSlice(meta["author"]) {
		p := asMap(it)
		authors = append(authors, Person{Name: str(p, "name"), Slug: str(p, "slug")})
	}
	artists := []Person{}
	for _, it := range asSlice(meta["artist"]) {
		p := asMap(it)
		artists = append(artists, Person{Name: str(p, "name"), Slug: str(p, "slug")})
	}
	alts := asSlice(meta["alternateTitles"])
	if alts == nil {
		alts = []any{}
	}
	updatedAt := str(m, "updatedAt")
	if updatedAt == "" {
		updatedAt = str(m, "lastUpdated")
	}
	count := m["chaptersCount"]
	if count == nil {
		count = len(chList)
	}
	resSlug := str(m, "slug")
	return &Detail{
		ID:              m["id"],
		Slug:            resSlug,
		Title:           str(m, "title"),
		URL:             BaseURL + "/manga/" + resSlug,
		Synopsis:        cleanHTML(str(m, "description")),
		Cover:           str(m, "featuredImage"),
		Background:      str(m, "backgroundImage"),
		Type:            str(m, "type"),
		Status:          str(m, "status"),
		IsProject:       m["isProject"],
		IsAdult:         m["isAdult"],
		AlternateTitles: alts,
		Genres:          parseGenres(meta["genre"]),
		Authors:         authors,
		Artists:         artists,
		Score:           meta["score"],
		Views:           meta["views"],
		Rank:            meta["rank"],
		ChaptersCount:   count,
		FirstChapter:    parseChapterRef(m["firstChapter"]),
		LatestChapter:   parseChapterRef(m["latestChapter"]),
		Chapters:        chList,
		CreatedAt:       str(m, "createdAt"),
		UpdatedAt:       updatedAt,
	}, nil
}

func Chapters(input string) (*ChaptersResult, error) {
	slug, err := slugOf(input)
	if err != nil {
		return nil, err
	}
	d, err := api("/api/public/manga/"+url.PathEscape(slug)+"/chapter", map[string]string{"all": "true"})
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	items := []ChapterRef{}
	for _, it := range asSlice(m["chapters"]) {
		if ref := parseChapterRef(it); ref != nil {
			items = append(items, *ref)
		}
	}
	return &ChaptersResult{Slug: slug, Total: len(items), Items: items}, nil
}

func GetChapter(input, number string) (*Chapter, error) {
	slug, err := slugOf(input)
	if err != nil {
		return nil, err
	}
	num := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(number)), "chapter-")
	if num == "" {
		return nil, &APIError{"INVALID_INPUT", "Chapter number is required"}
	}
	d, err := api("/api/public/chapter/"+url.PathEscape(num), map[string]string{"mangaSlug": slug})
	if err != nil {
		return nil, err
	}
	m := asMap(d)
	type rawMedia struct {
		page float64
		ref  PageImage
	}
	var rms []rawMedia
	for _, it := range asSlice(m["medias"]) {
		mm := asMap(it)
		pn, _ := mm["pageNumber"].(float64)
		rms = append(rms, rawMedia{
			page: pn,
			ref:  PageImage{Page: mm["pageNumber"], Image: str(mm, "filePath")},
		})
	}
	sort.Slice(rms, func(i, j int) bool { return rms[i].page < rms[j].page })
	pages := make([]PageImage, len(rms))
	for i, rm := range rms {
		pages[i] = rm.ref
	}
	var cm *ChapterManga
	if mm, ok := m["manga"].(map[string]any); ok && mm != nil {
		cm = &ChapterManga{
			ID:      mm["id"],
			Slug:    str(mm, "slug"),
			Title:   str(mm, "title"),
			Cover:   str(mm, "featuredImage"),
			IsAdult: mm["isAdult"],
		}
	}
	chNum := fmt.Sprint(m["number"])
	return &Chapter{
		ID:          m["id"],
		Slug:        str(m, "slug"),
		Title:       str(m, "title"),
		Number:      m["number"],
		URL:         BaseURL + "/manga/" + slug + "/chapter-" + chNum,
		Manga:       cm,
		IsAdult:     m["isAdult"],
		TotalPages:  len(pages),
		Pages:       pages,
		PrevChapter: parseChapterRef(m["prevChapter"]),
		NextChapter: parseChapterRef(m["nextChapter"]),
		CreatedAt:   str(m, "createdAt"),
		UpdatedAt:   str(m, "updatedAt"),
	}, nil
}
