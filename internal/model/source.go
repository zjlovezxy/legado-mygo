package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// BookSource represents a Legado / legado-E compatible book source definition.
type BookSource struct {
	BookSourceURL      string        `json:"bookSourceUrl"`
	BookSourceName     string        `json:"bookSourceName"`
	BookSourceGroup    string        `json:"bookSourceGroup,omitempty"`
	BookSourceType     int           `json:"bookSourceType"`
	BookURLPattern     string        `json:"bookUrlPattern,omitempty"`
	CustomOrder        int           `json:"customOrder"`
	Enabled            bool          `json:"enabled"`
	EnabledExplore     bool          `json:"enabledExplore"`
	JSLib              string        `json:"jsLib,omitempty"`
	EnabledCookieJar   bool          `json:"enabledCookieJar"`
	ConcurrentRate     string        `json:"concurrentRate,omitempty"`
	Header             string        `json:"header,omitempty"`
	LoginURL           string        `json:"loginUrl,omitempty"`
	BookSourceComment  string        `json:"bookSourceComment,omitempty"`
	VariableComment    string        `json:"variableComment,omitempty"`
	LastUpdateTime     int64         `json:"lastUpdateTime"`
	RespondTime        int64         `json:"respondTime"`
	Weight             int           `json:"weight"`
	ExploreURL         string        `json:"exploreUrl,omitempty"`
	ExploreScreen      string        `json:"exploreScreen,omitempty"`
	RuleExplore        *ExploreRule  `json:"ruleExplore,omitempty"`
	SearchURL          string        `json:"searchUrl,omitempty"`
	RuleSearch         *SearchRule   `json:"ruleSearch,omitempty"`
	RuleBookInfo       *BookInfoRule `json:"ruleBookInfo,omitempty"`
	RuleToc            *TocRule      `json:"ruleToc,omitempty"`
	RuleContent        *ContentRule  `json:"ruleContent,omitempty"`
}

// SearchRule defines rules for extracting search results.
type SearchRule struct {
	CheckKeyWord string `json:"checkKeyWord,omitempty"`
	BookList     string `json:"bookList,omitempty"`
	Name         string `json:"name,omitempty"`
	Author       string `json:"author,omitempty"`
	Intro        string `json:"intro,omitempty"`
	Kind         string `json:"kind,omitempty"`
	LastChapter  string `json:"lastChapter,omitempty"`
	UpdateTime   string `json:"updateTime,omitempty"`
	BookURL      string `json:"bookUrl,omitempty"`
	CoverURL     string `json:"coverUrl,omitempty"`
	WordCount    string `json:"wordCount,omitempty"`
}

// ExploreRule defines rules for extracting explore/discovery book lists.
type ExploreRule struct {
	BookList    string `json:"bookList,omitempty"`
	Name        string `json:"name,omitempty"`
	Author      string `json:"author,omitempty"`
	Intro       string `json:"intro,omitempty"`
	Kind        string `json:"kind,omitempty"`
	LastChapter string `json:"lastChapter,omitempty"`
	UpdateTime  string `json:"updateTime,omitempty"`
	BookURL     string `json:"bookUrl,omitempty"`
	CoverURL    string `json:"coverUrl,omitempty"`
	WordCount   string `json:"wordCount,omitempty"`
}

// BookInfoRule defines rules for extracting book details.
type BookInfoRule struct {
	Init         string `json:"init,omitempty"`
	Name         string `json:"name,omitempty"`
	Author       string `json:"author,omitempty"`
	Intro        string `json:"intro,omitempty"`
	Kind         string `json:"kind,omitempty"`
	LastChapter  string `json:"lastChapter,omitempty"`
	UpdateTime   string `json:"updateTime,omitempty"`
	CoverURL     string `json:"coverUrl,omitempty"`
	TocURL       string `json:"tocUrl,omitempty"`
	WordCount    string `json:"wordCount,omitempty"`
	CanReName    string `json:"canReName,omitempty"`
	DownloadURLs string `json:"downloadUrls,omitempty"`
}

// TocRule defines rules for extracting table of contents entries.
type TocRule struct {
	PreUpdateJS string `json:"preUpdateJs,omitempty"`
	ChapterList string `json:"chapterList,omitempty"`
	ChapterName string `json:"chapterName,omitempty"`
	ChapterURL  string `json:"chapterUrl,omitempty"`
	FormatJS    string `json:"formatJs,omitempty"`
	IsVolume    string `json:"isVolume,omitempty"`
	IsVip       string `json:"isVip,omitempty"`
	IsPay       string `json:"isPay,omitempty"`
	UpdateTime  string `json:"updateTime,omitempty"`
	NextTocURL  string `json:"nextTocUrl,omitempty"`
}

// ContentRule defines rules for extracting chapter body content.
type ContentRule struct {
	Content        string `json:"content,omitempty"`
	SubContent     string `json:"subContent,omitempty"`
	Title          string `json:"title,omitempty"`
	NextContentURL string `json:"nextContentUrl,omitempty"`
	WebJS          string `json:"webJs,omitempty"`
	SourceRegex    string `json:"sourceRegex,omitempty"`
	ReplaceRegex   string `json:"replaceRegex,omitempty"`
	ImageStyle     string `json:"imageStyle,omitempty"`
	ImageDecode    string `json:"imageDecode,omitempty"`
	PayAction      string `json:"payAction,omitempty"`
	CallBackJS     string `json:"callBackJs,omitempty"`
}

// ExploreKind represents a single category entry parsed from BookSource.ExploreURL.
type ExploreKind struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// unwrapJSONString unwraps a JSON string containing JSON (used by legacy Legado
// exports where rule fields are stored as escaped JSON strings).
func unwrapJSONString(data []byte) ([]byte, bool) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, false
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return trimmed, true
		}
		s = strings.TrimSpace(s)
		if s == "" || s == "null" {
			return nil, false
		}
		return []byte(s), true
	}
	return trimmed, true
}

func (r *SearchRule) UnmarshalJSON(data []byte) error {
	raw, ok := unwrapJSONString(data)
	if !ok {
		return nil
	}
	type alias SearchRule
	var v alias
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = SearchRule(v)
	return nil
}

func (r *ExploreRule) UnmarshalJSON(data []byte) error {
	raw, ok := unwrapJSONString(data)
	if !ok {
		return nil
	}
	type alias ExploreRule
	var v alias
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = ExploreRule(v)
	return nil
}

func (r *BookInfoRule) UnmarshalJSON(data []byte) error {
	raw, ok := unwrapJSONString(data)
	if !ok {
		return nil
	}
	type alias BookInfoRule
	var v alias
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = BookInfoRule(v)
	return nil
}

func (r *TocRule) UnmarshalJSON(data []byte) error {
	raw, ok := unwrapJSONString(data)
	if !ok {
		return nil
	}
	type alias TocRule
	var v alias
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = TocRule(v)
	return nil
}

func (r *ContentRule) UnmarshalJSON(data []byte) error {
	raw, ok := unwrapJSONString(data)
	if !ok {
		return nil
	}
	type alias ContentRule
	var v alias
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = ContentRule(v)
	return nil
}

// UnmarshalJSON applies Legado defaults when optional booleans/fields are omitted.
func (s *BookSource) UnmarshalJSON(data []byte) error {
	type alias BookSource
	aux := alias{
		Enabled:          true,
		EnabledExplore:   true,
		EnabledCookieJar: true,
		RespondTime:      180000,
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*s = BookSource(aux)
	return nil
}

// ParseBookSourcesJSON parses either a JSON array of BookSources or a single
// BookSource object. Invalid entries without a bookSourceUrl are rejected.
func ParseBookSourcesJSON(data []byte) ([]BookSource, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, errors.New("空的书源 JSON")
	}
	var list []BookSource
	switch trimmed[0] {
	case '[':
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("解析书源数组失败: %w", err)
		}
	case '{':
		var single BookSource
		if err := json.Unmarshal(trimmed, &single); err != nil {
			return nil, fmt.Errorf("解析书源对象失败: %w", err)
		}
		list = []BookSource{single}
	default:
		return nil, errors.New("书源 JSON 必须为对象或数组")
	}

	out := make([]BookSource, 0, len(list))
	for _, src := range list {
		src.BookSourceURL = strings.TrimSpace(src.BookSourceURL)
		src.BookSourceName = strings.TrimSpace(src.BookSourceName)
		if src.BookSourceURL == "" {
			continue
		}
		if src.BookSourceName == "" {
			src.BookSourceName = src.BookSourceURL
		}
		out = append(out, src)
	}
	if len(out) == 0 {
		return nil, errors.New("未找到包含有效 bookSourceUrl 的书源")
	}
	return out, nil
}

// ParseExploreKinds parses Legado's exploreUrl field supporting both JSON array
// format ([{"title":"...","url":"..."}]) and legacy line/separator format
// ("玄幻::/xuanhuan/{{page}}.html\n都市::/dushi/{{page}}.html" or "&&" delimited).
func ParseExploreKinds(exploreURL string) []ExploreKind {
	raw := strings.TrimSpace(exploreURL)
	if raw == "" {
		return nil
	}
	if strings.HasPrefix(raw, "[") {
		var kinds []ExploreKind
		if err := json.Unmarshal([]byte(raw), &kinds); err == nil {
			out := make([]ExploreKind, 0, len(kinds))
			for _, k := range kinds {
				k.Title = strings.TrimSpace(k.Title)
				k.URL = strings.TrimSpace(k.URL)
				if k.Title == "" && k.URL == "" {
					continue
				}
				if k.Title == "" {
					k.Title = k.URL
				}
				out = append(out, k)
			}
			return out
		}
	}

	// Normalize separators: Legado allows newline or "&&" between entries.
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "&&", "\n")
	lines := strings.Split(normalized, "\n")
	out := make([]ExploreKind, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "::", 2)
		if len(parts) == 2 {
			title := strings.TrimSpace(parts[0])
			url := strings.TrimSpace(parts[1])
			if title != "" {
				out = append(out, ExploreKind{Title: title, URL: url})
			}
		} else {
			out = append(out, ExploreKind{Title: line, URL: ""})
		}
	}
	return out
}

// ExploreRuleOrSearch returns ExploreRule when it has a bookList, otherwise
// falls back to SearchRule converted as an ExploreRule (matches Legado behavior).
func (s BookSource) ExploreRuleOrSearch() *ExploreRule {
	if s.RuleExplore != nil && strings.TrimSpace(s.RuleExplore.BookList) != "" {
		return s.RuleExplore
	}
	if s.RuleSearch != nil && strings.TrimSpace(s.RuleSearch.BookList) != "" {
		return &ExploreRule{
			BookList:    s.RuleSearch.BookList,
			Name:        s.RuleSearch.Name,
			Author:      s.RuleSearch.Author,
			Intro:       s.RuleSearch.Intro,
			Kind:        s.RuleSearch.Kind,
			LastChapter: s.RuleSearch.LastChapter,
			UpdateTime:  s.RuleSearch.UpdateTime,
			BookURL:     s.RuleSearch.BookURL,
			CoverURL:    s.RuleSearch.CoverURL,
			WordCount:   s.RuleSearch.WordCount,
		}
	}
	return s.RuleExplore
}
