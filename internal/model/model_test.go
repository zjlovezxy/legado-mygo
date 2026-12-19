package model

import (
	"testing"
)

func TestParseBookSourcesJSON_ArrayAndStringifiedRules(t *testing.T) {
	raw := `[
		{
			"bookSourceUrl": "https://example.com",
			"bookSourceName": "示例书源",
			"bookSourceGroup": "测试",
			"searchUrl": "https://example.com/search?q={{key}}",
			"ruleSearch": "{\"bookList\": \".item\", \"name\": \"a@text\", \"bookUrl\": \"a@href\"}",
			"ruleBookInfo": {"name": "h1@text", "author": ".author@text"},
			"ruleToc": "{\"chapterList\": \"#toc a\", \"chapterName\": \"text\", \"chapterUrl\": \"href\"}",
			"ruleContent": {"content": "#content@html", "replaceRegex": "##广告##"}
		}
	]`
	sources, err := ParseBookSourcesJSON([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sources) != 1 {
		t.Fatalf("got %d sources, want 1", len(sources))
	}
	s := sources[0]
	if !s.Enabled || !s.EnabledExplore {
		t.Errorf("expected default enabled=true and enabledExplore=true")
	}
	if s.RuleSearch == nil || s.RuleSearch.BookList != ".item" {
		t.Errorf("unexpected RuleSearch: %+v", s.RuleSearch)
	}
	if s.RuleToc == nil || s.RuleToc.ChapterList != "#toc a" {
		t.Errorf("unexpected RuleToc: %+v", s.RuleToc)
	}
	if s.RuleContent == nil || s.RuleContent.Content != "#content@html" {
		t.Errorf("unexpected RuleContent: %+v", s.RuleContent)
	}
}

func TestParseBookSourcesJSON_SingleObject(t *testing.T) {
	raw := `{"bookSourceUrl": "https://single.example", "bookSourceName": "单个书源", "enabled": false}`
	sources, err := ParseBookSourcesJSON([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sources) != 1 || sources[0].Enabled {
		t.Fatalf("unexpected sources: %+v", sources)
	}
}

func TestParseExploreKinds(t *testing.T) {
	kinds := ParseExploreKinds("玄幻::/xuanhuan/{{page}}.html\n都市::/dushi/{{page}}.html&&科幻::/kehuan/{{page}}.html")
	if len(kinds) != 3 {
		t.Fatalf("got %d kinds, want 3: %+v", len(kinds), kinds)
	}
	if kinds[0].Title != "玄幻" || kinds[0].URL != "/xuanhuan/{{page}}.html" {
		t.Errorf("unexpected first kind: %+v", kinds[0])
	}
	if kinds[2].Title != "科幻" {
		t.Errorf("unexpected third kind: %+v", kinds[2])
	}

	jsonKinds := ParseExploreKinds(`[{"title":"热门","url":"/hot"},{"title":"完结","url":"/done"}]`)
	if len(jsonKinds) != 2 || jsonKinds[1].Title != "完结" {
		t.Errorf("unexpected json kinds: %+v", jsonKinds)
	}
}

func TestParseReplaceRulesJSON(t *testing.T) {
	raw := `[{"name":"去广告","pattern":"广告.*","replacement":""}]`
	rules, err := ParseReplaceRulesJSON([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("got %d rules, want 1", len(rules))
	}
	if !rules[0].IsEnabled || !rules[0].IsRegex || !rules[0].ScopeContent {
		t.Errorf("unexpected defaults on replace rule: %+v", rules[0])
	}
	if rules[0].ID == 0 {
		t.Errorf("expected generated non-zero ID")
	}
}
