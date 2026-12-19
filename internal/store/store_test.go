package store

import (
	"context"
	"errors"
	"testing"

	"legado-mygo/internal/model"
)

func TestStoreCRUDAndCascade(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer st.Close()

	// Book & Chapters
	book := model.Book{
		BookURL:    "https://example.com/book/1",
		TocURL:     "https://example.com/book/1/toc",
		Origin:     "https://example.com",
		OriginName: "测试站",
		Name:       "凡人修仙录",
		Author:     "忘语",
	}
	if err := st.SaveBook(ctx, book); err != nil {
		t.Fatal(err)
	}
	chapters := []model.BookChapter{
		{BookURL: book.BookURL, Index: 0, URL: "/c1", Title: "第一章"},
		{BookURL: book.BookURL, Index: 1, URL: "/c2", Title: "第二章"},
	}
	if err := st.SaveChapters(ctx, book.BookURL, chapters); err != nil {
		t.Fatal(err)
	}
	gotChapters, err := st.ListChapters(ctx, book.BookURL)
	if err != nil || len(gotChapters) != 2 {
		t.Fatalf("ListChapters got %d, err=%v", len(gotChapters), err)
	}

	// Cache & Progress
	if err := st.SaveChapterContent(ctx, book.BookURL, 0, "正文内容"); err != nil {
		t.Fatal(err)
	}
	cached, ok, err := st.GetChapterContent(ctx, book.BookURL, 0)
	if err != nil || !ok || cached != "正文内容" {
		t.Fatalf("GetChapterContent got (%q, %v, %v)", cached, ok, err)
	}
	if err := st.UpdateProgress(ctx, book.BookURL, 1, "第二章", 12); err != nil {
		t.Fatal(err)
	}
	gotBook, err := st.GetBook(ctx, book.BookURL)
	if err != nil {
		t.Fatal(err)
	}
	if gotBook.DurChapterIndex != 1 || gotBook.DurChapterTitle != "第二章" || gotBook.TotalChapterNum != 2 {
		t.Errorf("unexpected updated book: %+v", gotBook)
	}

	// Bookmark
	bm := model.Bookmark{
		Time:         123456,
		BookURL:      book.BookURL,
		BookName:     book.Name,
		BookAuthor:   book.Author,
		ChapterIndex: 1,
		ChapterName:  "第二章",
		BookText:     "精彩段落",
	}
	if err := st.SaveBookmark(ctx, bm); err != nil {
		t.Fatal(err)
	}
	bms, err := st.ListBookmarks(ctx, book.BookURL)
	if err != nil || len(bms) != 1 {
		t.Fatalf("ListBookmarks got %d, err=%v", len(bms), err)
	}

	// Cascade delete
	if err := st.DeleteBook(ctx, book.BookURL); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetBook(ctx, book.BookURL); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
	gotChapters, _ = st.ListChapters(ctx, book.BookURL)
	if len(gotChapters) != 0 {
		t.Errorf("expected cascaded chapter delete, got %d", len(gotChapters))
	}
	_, ok, _ = st.GetChapterContent(ctx, book.BookURL, 0)
	if ok {
		t.Errorf("expected cascaded cache delete")
	}

	// Book Sources
	src := model.BookSource{
		BookSourceURL:  "https://example.com",
		BookSourceName: "示例书源",
		Enabled:        true,
		EnabledExplore: true,
		RuleSearch:     &model.SearchRule{BookList: ".item"},
	}
	if err := st.SaveBookSources(ctx, []model.BookSource{src}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetBookSourceEnabled(ctx, src.BookSourceURL, false); err != nil {
		t.Fatal(err)
	}
	gotSrc, err := st.GetBookSource(ctx, src.BookSourceURL)
	if err != nil || gotSrc.Enabled {
		t.Fatalf("unexpected source after toggle: %+v, err=%v", gotSrc, err)
	}
	if err := st.DeleteBookSource(ctx, src.BookSourceURL); err != nil {
		t.Fatal(err)
	}

	// Replace Rules
	rr := model.ReplaceRule{ID: 101, Name: "去水印", Pattern: "水印", Replacement: "", IsEnabled: true, ScopeContent: true}
	if err := st.SaveReplaceRules(ctx, []model.ReplaceRule{rr}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetReplaceRuleEnabled(ctx, 101, false); err != nil {
		t.Fatal(err)
	}
	rules, err := st.ListReplaceRules(ctx)
	if err != nil || len(rules) != 1 || rules[0].IsEnabled {
		t.Fatalf("unexpected replace rules: %+v, err=%v", rules, err)
	}
	if err := st.DeleteReplaceRule(ctx, 101); err != nil {
		t.Fatal(err)
	}

	// Settings
	rc := model.DefaultReaderConfig()
	rc.FontSize = 22
	rc.Theme = model.ThemeDark
	if err := st.SaveReaderConfig(ctx, rc); err != nil {
		t.Fatal(err)
	}
	gotRC, err := st.GetReaderConfig(ctx)
	if err != nil || gotRC.FontSize != 22 || gotRC.Theme != model.ThemeDark {
		t.Fatalf("unexpected reader config: %+v, err=%v", gotRC, err)
	}
	as := model.AppSettings{DarkMode: true, ShelfLayout: model.ShelfLayoutGrid}
	if err := st.SaveAppSettings(ctx, as); err != nil {
		t.Fatal(err)
	}
	gotAS, err := st.GetAppSettings(ctx)
	if err != nil || !gotAS.DarkMode || gotAS.ShelfLayout != model.ShelfLayoutGrid {
		t.Fatalf("unexpected app settings: %+v, err=%v", gotAS, err)
	}
}
