package uiapp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"legado-mygo/internal/engine"
	"legado-mygo/internal/model"
	"legado-mygo/internal/store"
)

func newTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := engine.NewBookService(st)
	return NewApp(st, svc), st
}

func TestApp_TabSwitchingAndSourceImport(t *testing.T) {
	app, _ := newTestApp(t)
	tt := ui.NewTester(app.View, 420, 820)
	defer tt.Close()

	if !tt.HasText("书架空空如也") {
		t.Fatalf("expected empty shelf message, got %q", tt.Texts())
	}

	// Switch to 发现 tab
	if err := tt.Click("发现"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("暂无可用发现源") {
		t.Fatalf("expected empty explore message, got %q", tt.Texts())
	}

	// Switch to 书源 tab and import sample source
	if err := tt.Click("书源"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("导入示例书源"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("示例书源（规则模板）") {
		t.Fatalf("expected imported sample source in list, got %q", tt.Texts())
	}

	// Verify 发现 tab now shows categories from imported source
	if err := tt.Click("发现"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("玄幻") || !tt.HasText("科幻") {
		t.Fatalf("expected explore categories 玄幻/科幻, got %q", tt.Texts())
	}

	// Switch to 我的 tab
	if err := tt.Click("我的"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("替换净化规则") {
		t.Fatalf("expected replace rules row in 我的 tab, got %q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads detected: %v", u)
	}
}

func TestApp_ImportTXT_ReaderAndReplaceRules(t *testing.T) {
	app, st := newTestApp(t)
	// Add a replace rule first
	rule := model.ReplaceRule{
		ID:           1,
		Name:         "去水印",
		Pattern:      "【广告】",
		Replacement:  "",
		ScopeContent: true,
		IsEnabled:    true,
		IsRegex:      false,
	}
	if err := st.SaveReplaceRules(context.Background(), []model.ReplaceRule{rule}); err != nil {
		t.Fatal(err)
	}

	// Write a sample TXT book
	dir := t.TempDir()
	txtPath := filepath.Join(dir, "剑道测试.txt")
	txt := "第一章 初出茅庐\n少年拔剑出鞘。【广告】\n第二章 风云再起\n天地变色，剑意冲霄。\n"
	if err := os.WriteFile(txtPath, []byte(txt), 0644); err != nil {
		t.Fatal(err)
	}
	if err := app.ImportLocalFile(txtPath); err != nil {
		t.Fatalf("ImportLocalFile failed: %v", err)
	}

	tt := ui.NewTester(app.View, 420, 820)
	defer tt.Close()

	if !tt.HasText("剑道测试") {
		t.Fatalf("expected imported book on shelf, got %q", tt.Texts())
	}

	// Open the book in reader
	if err := tt.Click("剑道测试"); err != nil {
		t.Fatal(err)
	}
	// Let the async chapter load goroutine post back
	time.Sleep(50 * time.Millisecond)
	tt.Frame()

	if !tt.HasText("少年拔剑出鞘。") {
		t.Fatalf("expected chapter 1 body, got %q", tt.Texts())
	}
	if tt.HasText("【广告】") {
		t.Fatalf("expected replace rule to strip 【广告】, got %q", tt.Texts())
	}

	// Advance to chapter 2 using next chapter button
	if err := tt.Click("下一章"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	tt.Frame()

	if !tt.HasText("天地变色，剑意冲霄。") {
		t.Fatalf("expected chapter 2 body, got %q", tt.Texts())
	}

	// Toggle reader overlay and open settings sheet
	app.readerOverlay.Set(true)
	tt.Frame()
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("分页"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.readerCfg.Peek().PageMode != model.PageModePaged {
		t.Errorf("expected page mode to switch to paged")
	}
	if err := tt.Click("夜间"); err != nil {
		t.Fatal(err)
	}
	if app.readerCfg.Peek().Theme != model.ThemeDark {
		t.Errorf("expected reader theme to switch to dark")
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads detected: %v", u)
	}
}

func TestApp_ImportBookSourceFromURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`[{
			"bookSourceName": "顶点测试源",
			"bookSourceUrl": "https://www.dingdian-test.example",
			"enabled": true,
			"searchUrl": "https://www.dingdian-test.example/s.php",
			"ruleSearch": {
				"bookList": "@CSS:.lastupdate ul li",
				"name": "@CSS:.name a@text",
				"bookUrl": "@CSS:.name a@href"
			}
		}]`))
	}))
	defer srv.Close()

	app, _ := newTestApp(t)
	tt := ui.NewTester(app.View, 420, 820)
	defer tt.Close()

	if err := tt.Click("书源"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("网络导入"); err != nil {
		t.Fatal(err)
	}
	app.sourceImportURL.Set(srv.URL)
	tt.Frame()

	if err := tt.Click("开始网络导入"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if tt.HasText("顶点测试源") {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !tt.HasText("顶点测试源") {
		t.Fatalf("expected URL-imported source 顶点测试源, got %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads detected: %v", u)
	}
}
