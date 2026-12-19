package engine

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"legado-mygo/internal/localbook"
	"legado-mygo/internal/model"
	"legado-mygo/internal/store"
)

const (
	maxSearchWorkers = 6
	maxPagination    = 20
)

// SearchResult wraps a book returned by Search together with its source metadata.
type SearchResult struct {
	Book model.Book
}

// BookService orchestrates multi-source search, explore, book info, TOC, and
// chapter content loading with SQLite caching and local book support.
type BookService struct {
	http  *HTTPClient
	store *store.Store
}

// NewBookService creates a BookService using the provided Store (may be nil for stateless tests).
func NewBookService(st *store.Store) *BookService {
	return &BookService{
		http:  NewHTTPClient(0),
		store: st,
	}
}

// Search queries all enabled sources concurrently with a bounded worker pool.
// Errors from individual sources are isolated so healthy sources still return results.
func (svc *BookService) Search(ctx context.Context, sources []model.BookSource, keyword string, page int) ([]model.Book, []error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || len(sources) == 0 {
		return nil, nil
	}
	var active []model.BookSource
	for _, s := range sources {
		if s.Enabled && strings.TrimSpace(s.SearchURL) != "" && s.RuleSearch != nil {
			active = append(active, s)
		}
	}
	if len(active) == 0 {
		return nil, nil
	}

	var (
		mu      sync.Mutex
		results []model.Book
		errs    []error
		wg      sync.WaitGroup
		sem     = make(chan struct{}, maxSearchWorkers)
	)
	for _, src := range active {
		wg.Add(1)
		go func(source model.BookSource) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			books, err := svc.searchOne(ctx, source, keyword, page)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("[%s] %w", source.BookSourceName, err))
				return
			}
			results = append(results, books...)
		}(src)
	}
	wg.Wait()
	return results, errs
}

func (svc *BookService) searchOne(ctx context.Context, source model.BookSource, keyword string, page int) ([]model.Book, error) {
	reqDef := AnalyzeURL(source.SearchURL, source.BookSourceURL, keyword, page, source.Header)
	body, finalURL, err := svc.http.Fetch(ctx, reqDef)
	if err != nil {
		return nil, err
	}
	return parseBookList(body, finalURL, source, source.RuleSearch.BookList,
		source.RuleSearch.Name, source.RuleSearch.Author, source.RuleSearch.Intro,
		source.RuleSearch.Kind, source.RuleSearch.LastChapter, source.RuleSearch.BookURL,
		source.RuleSearch.CoverURL, source.RuleSearch.WordCount)
}

// Explore fetches a category list page for a single BookSource.
func (svc *BookService) Explore(ctx context.Context, source model.BookSource, exploreURL string, page int) ([]model.Book, error) {
	rule := source.ExploreRuleOrSearch()
	if rule == nil || strings.TrimSpace(rule.BookList) == "" {
		return nil, fmt.Errorf("书源未配置发现规则")
	}
	reqDef := AnalyzeURL(exploreURL, source.BookSourceURL, "", page, source.Header)
	body, finalURL, err := svc.http.Fetch(ctx, reqDef)
	if err != nil {
		return nil, err
	}
	return parseBookList(body, finalURL, source, rule.BookList,
		rule.Name, rule.Author, rule.Intro, rule.Kind, rule.LastChapter,
		rule.BookURL, rule.CoverURL, rule.WordCount)
}

func parseBookList(
	body, baseURL string,
	source model.BookSource,
	listRule, nameRule, authorRule, introRule, kindRule, lastRule, urlRule, coverRule, wordRule string,
) ([]model.Book, error) {
	ar := NewAnalyzeRule(body, baseURL)
	elems := ar.GetElements(listRule)
	books := make([]model.Book, 0, len(elems))
	for _, el := range elems {
		er := ar.Clone(el)
		name := er.GetString(nameRule)
		bookURL := er.GetStringURL(urlRule)
		if name == "" || bookURL == "" {
			continue
		}
		books = append(books, model.Book{
			BookURL:            bookURL,
			TocURL:             bookURL,
			Origin:             source.BookSourceURL,
			OriginName:         source.BookSourceName,
			Name:               name,
			Author:             er.GetString(authorRule),
			Intro:              er.GetString(introRule),
			Kind:               er.GetString(kindRule),
			LatestChapterTitle: er.GetString(lastRule),
			CoverURL:           er.GetStringURL(coverRule),
			WordCount:          er.GetString(wordRule),
			Type:               source.BookSourceType,
		})
	}
	return books, nil
}

// LoadBookInfo enriches book metadata from the book's detail page.
func (svc *BookService) LoadBookInfo(ctx context.Context, source model.BookSource, book model.Book) (model.Book, error) {
	if book.IsLocal || source.RuleBookInfo == nil {
		return book, nil
	}
	reqDef := AnalyzeURL(book.BookURL, source.BookSourceURL, "", 1, source.Header)
	body, finalURL, err := svc.http.Fetch(ctx, reqDef)
	if err != nil {
		return book, err
	}
	ar := NewAnalyzeRule(body, finalURL)
	if initRule := strings.TrimSpace(source.RuleBookInfo.Init); initRule != "" {
		if elems := ar.GetElements(initRule); len(elems) > 0 {
			ar = ar.Clone(elems[0])
		}
	}
	r := source.RuleBookInfo
	if v := ar.GetString(r.Name); v != "" {
		book.Name = v
	}
	if v := ar.GetString(r.Author); v != "" {
		book.Author = v
	}
	if v := ar.GetString(r.Intro); v != "" {
		book.Intro = v
	}
	if v := ar.GetString(r.Kind); v != "" {
		book.Kind = v
	}
	if v := ar.GetString(r.LastChapter); v != "" {
		book.LatestChapterTitle = v
	}
	if v := ar.GetStringURL(r.CoverURL); v != "" {
		book.CoverURL = v
	}
	if v := ar.GetStringURL(r.TocURL); v != "" {
		book.TocURL = v
	} else if book.TocURL == "" {
		book.TocURL = finalURL
	}
	if v := ar.GetString(r.WordCount); v != "" {
		book.WordCount = v
	}
	return book, nil
}

// LoadTOC fetches the full table of contents, following nextTocUrl pagination up to maxPagination pages.
func (svc *BookService) LoadTOC(ctx context.Context, source model.BookSource, book model.Book) ([]model.BookChapter, error) {
	if book.IsLocal {
		if svc.store != nil {
			return svc.store.ListChapters(ctx, book.BookURL)
		}
		return nil, nil
	}
	if source.RuleToc == nil || strings.TrimSpace(source.RuleToc.ChapterList) == "" {
		return nil, fmt.Errorf("书源未配置目录规则")
	}

	tocURL := book.TocURL
	if tocURL == "" {
		tocURL = book.BookURL
	}
	seen := map[string]bool{}
	var chapters []model.BookChapter
	for range maxPagination {
		if tocURL == "" || seen[tocURL] {
			break
		}
		seen[tocURL] = true

		reqDef := AnalyzeURL(tocURL, source.BookSourceURL, "", 1, source.Header)
		body, finalURL, err := svc.http.Fetch(ctx, reqDef)
		if err != nil {
			if len(chapters) > 0 {
				break
			}
			return nil, err
		}
		ar := NewAnalyzeRule(body, finalURL)
		elems := ar.GetElements(source.RuleToc.ChapterList)
		for _, el := range elems {
			er := ar.Clone(el)
			title := er.GetString(source.RuleToc.ChapterName)
			chURL := er.GetStringURL(source.RuleToc.ChapterURL)
			if chURL == "" {
				chURL = finalURL
			}
			if title == "" {
				continue
			}
			chapters = append(chapters, model.BookChapter{
				URL:     chURL,
				Title:   title,
				BaseURL: finalURL,
				BookURL: book.BookURL,
				Index:   len(chapters),
			})
		}
		if source.RuleToc.NextTocURL == "" {
			break
		}
		next := ar.GetStringURL(source.RuleToc.NextTocURL)
		if next == "" || next == finalURL || seen[next] {
			break
		}
		tocURL = next
	}
	return chapters, nil
}

// LoadContent retrieves chapter body text from local storage, SQLite cache, or
// the remote book source (following nextContentUrl pagination).
func (svc *BookService) LoadContent(ctx context.Context, source model.BookSource, book model.Book, chapter model.BookChapter) (string, error) {
	if book.IsLocal {
		if book.LocalFormat == "epub" {
			return localbook.ReadEPUBChapter(book.BookURL, chapter)
		}
		return localbook.ReadTXTChapter(book.BookURL, book.Charset, chapter)
	}
	if svc.store != nil {
		if cached, ok, err := svc.store.GetChapterContent(ctx, book.BookURL, chapter.Index); err == nil && ok {
			return cached, nil
		}
	}
	if source.RuleContent == nil || strings.TrimSpace(source.RuleContent.Content) == "" {
		return "", fmt.Errorf("书源未配置正文规则")
	}

	pageURL := chapter.URL
	seen := map[string]bool{}
	var parts []string
	for range maxPagination {
		if pageURL == "" || seen[pageURL] {
			break
		}
		seen[pageURL] = true

		reqDef := AnalyzeURL(pageURL, source.BookSourceURL, "", 1, source.Header)
		body, finalURL, err := svc.http.Fetch(ctx, reqDef)
		if err != nil {
			if len(parts) > 0 {
				break
			}
			return "", err
		}
		ar := NewAnalyzeRule(body, finalURL)
		rawContent := ar.GetString(source.RuleContent.Content)
		if source.RuleContent.ReplaceRegex != "" {
			core, pat, rep, first := splitRegexSuffix(source.RuleContent.ReplaceRegex)
			if core == "" && pat != "" {
				rawContent = applyInlineRegex(rawContent, pat, rep, first)
			}
		}
		cleaned := FormatContentHTML(rawContent)
		if cleaned != "" {
			parts = append(parts, cleaned)
		}
		if source.RuleContent.NextContentURL == "" {
			break
		}
		next := ar.GetStringURL(source.RuleContent.NextContentURL)
		if next == "" || next == finalURL || seen[next] {
			break
		}
		pageURL = next
	}

	full := strings.Join(parts, "\n")
	if svc.store != nil && full != "" {
		_ = svc.store.SaveChapterContent(ctx, book.BookURL, chapter.Index, full)
	}
	return full, nil
}
