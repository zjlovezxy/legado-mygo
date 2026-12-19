package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"legado-mygo/internal/model"
)

func TestAnalyzeRule_CSSAndJsoupShorthand(t *testing.T) {
	html := `<html><body>
		<div class="list">
			<div class="item"><a href="/b/1">剑来</a><span class="author">烽火</span></div>
			<div class="item"><a href="/b/2">雪中</a><span class="author">戏诸侯</span></div>
		</div>
	</body></html>`
	ar := NewAnalyzeRule(html, "https://novel.test")
	elems := ar.GetElements("class.item")
	if len(elems) != 2 {
		t.Fatalf("got %d elems, want 2", len(elems))
	}
	first := ar.Clone(elems[0])
	if got := first.GetString("tag.a@text"); got != "剑来" {
		t.Errorf("got title %q, want 剑来", got)
	}
	if got := first.GetStringURL("tag.a@href"); got != "https://novel.test/b/1" {
		t.Errorf("got url %q", got)
	}
	if got := ar.GetString("class.item.1@class.author@text"); got != "戏诸侯" {
		t.Errorf("got indexed author %q, want 戏诸侯", got)
	}

	metaHTML := `<html><head><meta property="og:novel:book_name" content="斗破苍穹"/></head><body><div class="lastupdate"><ul><li><span class="name"><a href="/b/9">斗破苍穹</a></span></li></ul></div></body></html>`
	mr := NewAnalyzeRule(metaHTML, "https://www.dingdian888.com")
	if got := mr.GetString("@CSS:meta[property='og:novel:book_name']@content"); got != "斗破苍穹" {
		t.Errorf("got @CSS meta %q, want 斗破苍穹", got)
	}
	if elems := mr.GetElements("@CSS:.lastupdate ul li"); len(elems) != 1 {
		t.Fatalf("got %d @CSS elements, want 1", len(elems))
	} else if got := mr.Clone(elems[0]).GetString("@CSS:.name a@text"); got != "斗破苍穹" {
		t.Errorf("got @CSS nested name %q, want 斗破苍穹", got)
	}
}

func TestAnalyzeRule_XPathAndJSONPathAndRegexAndJS(t *testing.T) {
	html := `<div><h1 id="t">第一章 启程 【最新】</h1><p class="c">正文内容</p></div>`
	ar := NewAnalyzeRule(html, "https://example.com")
	if got := ar.GetString("@XPath://h1/text()"); got != "第一章 启程 【最新】" {
		t.Errorf("XPath got %q", got)
	}
	if got := ar.GetString("#t@text##\\s*【.*?】##"); got != "第一章 启程" {
		t.Errorf("regex suffix got %q", got)
	}
	if got := ar.GetString("#t@text@js:result.slice(0,3)"); got != "第一章" {
		t.Errorf("JS rule got %q", got)
	}

	jsonDoc := `{"data":{"items":[{"name":"三体","url":"/book/3"}]}}`
	jr := NewAnalyzeRule(jsonDoc, "https://api.example.com")
	elems := jr.GetElements("$.data.items")
	if len(elems) != 1 {
		t.Fatalf("JSONPath elems got %d, want 1", len(elems))
	}
	if got := jr.Clone(elems[0]).GetString("$.name"); got != "三体" {
		t.Errorf("JSONPath name got %q, want 三体", got)
	}
}

func TestAnalyzeRule_Combinators(t *testing.T) {
	html := `<div><span class="b">备选标题</span></div>`
	ar := NewAnalyzeRule(html, "https://example.com")
	if got := ar.GetString(".missing@text||.b@text"); got != "备选标题" {
		t.Errorf("|| fallback got %q", got)
	}
}

func TestApplyReplaceRules(t *testing.T) {
	rules := []model.ReplaceRule{
		{ID: 1, Name: "去广告", Pattern: `广告：[^\n]+`, Replacement: "", IsEnabled: true, IsRegex: true, ScopeContent: true, Order: 1},
		{ID: 2, Name: "特定书名", Pattern: "坏词", Replacement: "好词", Scope: "测试书", IsEnabled: true, IsRegex: false, ScopeContent: true, Order: 2},
		{ID: 3, Name: "禁用规则", Pattern: "保留", Replacement: "删掉", IsEnabled: false, IsRegex: false, ScopeContent: true, Order: 3},
	}
	in := "正文开始。\n广告：快来看小说\n坏词和保留"
	got := ApplyReplaceRules(in, "测试书", "https://example.com", false, rules)
	if strings.Contains(got, "广告：") || strings.Contains(got, "坏词") || !strings.Contains(got, "好词") || !strings.Contains(got, "保留") {
		t.Errorf("unexpected replace output: %q", got)
	}
	other := ApplyReplaceRules("坏词", "另一本书", "https://other.com", false, rules)
	if other != "坏词" {
		t.Errorf("scope leak: got %q", other)
	}
}

func TestBookService_EndToEndMockSite(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<ul class="results">
			<li><a href="/book/100">深空彼岸</a><span class="auth">辰东</span></li>
		</ul>`))
	})
	mux.HandleFunc("/book/100", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body>
			<h1>深空彼岸</h1>
			<div class="intro">浩瀚的宇宙中，一片星系的生灭。</div>
			<a class="toc-link" href="/book/100/toc">查看目录</a>
		</body></html>`))
	})
	mux.HandleFunc("/book/100/toc", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<div id="chapters">
			<a href="/ch/1">第一章 雾气</a>
		</div><a class="next" href="/book/100/toc2">下一页</a>`))
	})
	mux.HandleFunc("/book/100/toc2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<div id="chapters">
			<a href="/ch/2">第二章 星海</a>
		</div>`))
	})
	mux.HandleFunc("/ch/1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<div id="content"><p>第一段内容。</p><p>第二段内容。</p></div><a class="next" href="/ch/1-2">下一页</a>`))
	})
	mux.HandleFunc("/ch/1-2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<div id="content"><p>分页续写内容。</p></div>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	src := model.BookSource{
		BookSourceURL:  srv.URL,
		BookSourceName: "模拟书站",
		Enabled:        true,
		SearchURL:      srv.URL + "/search?q={{key}}",
		RuleSearch: &model.SearchRule{
			BookList: ".results li",
			Name:     "a@text",
			Author:   ".auth@text",
			BookURL:  "a@href",
		},
		RuleBookInfo: &model.BookInfoRule{
			Name:   "h1@text",
			Intro:  ".intro@text",
			TocURL: ".toc-link@href",
		},
		RuleToc: &model.TocRule{
			ChapterList: "#chapters a",
			ChapterName: "text",
			ChapterURL:  "href",
			NextTocURL:  "a.next@href",
		},
		RuleContent: &model.ContentRule{
			Content:        "#content@html",
			NextContentURL: "a.next@href",
		},
	}

	svc := NewBookService(nil)
	ctx := context.Background()

	books, errs := svc.Search(ctx, []model.BookSource{src}, "深空", 1)
	if len(errs) != 0 || len(books) != 1 {
		t.Fatalf("Search got books=%d errs=%v", len(books), errs)
	}
	book, err := svc.LoadBookInfo(ctx, src, books[0])
	if err != nil {
		t.Fatalf("LoadBookInfo failed: %v", err)
	}
	if !strings.Contains(book.Intro, "浩瀚的宇宙中") {
		t.Errorf("unexpected intro: %q", book.Intro)
	}
	chapters, err := svc.LoadTOC(ctx, src, book)
	if err != nil {
		t.Fatalf("LoadTOC failed: %v", err)
	}
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters (expected pagination), want 2: %+v", len(chapters), chapters)
	}
	content, err := svc.LoadContent(ctx, src, book, chapters[0])
	if err != nil {
		t.Fatalf("LoadContent failed: %v", err)
	}
	if !strings.Contains(content, "第一段内容") || !strings.Contains(content, "分页续写内容") {
		t.Errorf("unexpected content: %q", content)
	}
}
