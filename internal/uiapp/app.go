package uiapp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/engine"
	"legado-mygo/internal/localbook"
	"legado-mygo/internal/model"
	"legado-mygo/internal/store"
)

// Screen identifiers for pushed full-screen mobile views.
const (
	screenTabs         = "tabs"
	screenSearch       = "search"
	screenExploreBooks = "explore_books"
	screenBookDetail   = "book_detail"
	screenReader       = "reader"
	screenReplaceRules = "replace_rules"
)

// App holds the reactive UI state and coordinates storage and the book engine.
type App struct {
	store *store.Store
	svc   *engine.BookService
	ctxUI *ui.Context

	// Navigation
	tab    *ui.Signal[int]
	screen *ui.Signal[string]
	toast  *ui.Signal[string]

	// Core persisted data
	books        *ui.Signal[[]model.Book]
	sources      *ui.Signal[[]model.BookSource]
	replaceRules *ui.Signal[[]model.ReplaceRule]
	readerCfg    *ui.Signal[model.ReaderConfig]
	appSettings  *ui.Signal[model.AppSettings]

	// Bookshelf state
	shelfActionBook *ui.Signal[model.Book]
	shelfActionOpen *ui.Signal[bool]

	// Search & Explore state
	searchQuery   *ui.Signal[string]
	searchResults *ui.Signal[[]model.Book]
	searchLoading *ui.Signal[bool]
	searchStatus  *ui.Signal[string]

	selectedSourceIdx *ui.Signal[int]
	exploreTitle      *ui.Signal[string]
	exploreResults    *ui.Signal[[]model.Book]
	exploreLoading    *ui.Signal[bool]
	exploreStatus     *ui.Signal[string]

	// Book detail state
	detailBook     *ui.Signal[model.Book]
	detailChapters *ui.Signal[[]model.BookChapter]
	detailLoading  *ui.Signal[bool]
	detailStatus   *ui.Signal[string]
	detailInShelf  *ui.Signal[bool]

	// Reader state
	readerBook       *ui.Signal[model.Book]
	readerChapters   *ui.Signal[[]model.BookChapter]
	readerChapterIdx *ui.Signal[int]
	readerTitle      *ui.Signal[string]
	readerBody       *ui.Signal[string]
	readerLoading    *ui.Signal[bool]
	readerError      *ui.Signal[string]
	readerPage       *ui.Signal[int]
	readerOverlay    *ui.Signal[bool]
	readerTOCOpen    *ui.Signal[bool]
	readerCfgOpen    *ui.Signal[bool]
	readerBookmarks  *ui.Signal[[]model.Bookmark]
	readerBMOpen     *ui.Signal[bool]

	// BookSource management state
	sourceFilter        *ui.Signal[string]
	sourceImportOpen    *ui.Signal[bool]
	sourceImportURL     *ui.Signal[string]
	sourceImportText    *ui.Signal[string]
	sourceImportLoading *ui.Signal[bool]
	sourceImportMsg     *ui.Signal[string]

	// ReplaceRule management state
	replaceImportOpen *ui.Signal[bool]
	replaceImportText *ui.Signal[string]
	replaceAddName    *ui.Signal[string]
	replaceAddPat     *ui.Signal[string]
	replaceAddRep     *ui.Signal[string]
	replaceMsg        *ui.Signal[string]
}

// NewApp constructs an App backed by st and svc, loading initial persisted state.
func NewApp(st *store.Store, svc *engine.BookService) *App {
	a := &App{
		store: st,
		svc:   svc,

		tab:    ui.NewSignal(0),
		screen: ui.NewSignal(screenTabs),
		toast:  ui.NewSignal(""),

		books:        ui.NewSignalFunc([]model.Book{}, func(_, _ []model.Book) bool { return false }),
		sources:      ui.NewSignalFunc([]model.BookSource{}, func(_, _ []model.BookSource) bool { return false }),
		replaceRules: ui.NewSignalFunc([]model.ReplaceRule{}, func(_, _ []model.ReplaceRule) bool { return false }),
		readerCfg:    ui.NewSignal(model.DefaultReaderConfig()),
		appSettings:  ui.NewSignal(model.DefaultAppSettings()),

		shelfActionBook: ui.NewSignal(model.Book{}),
		shelfActionOpen: ui.NewSignal(false),

		searchQuery:   ui.NewSignal(""),
		searchResults: ui.NewSignalFunc([]model.Book{}, func(_, _ []model.Book) bool { return false }),
		searchLoading: ui.NewSignal(false),
		searchStatus:  ui.NewSignal(""),

		selectedSourceIdx: ui.NewSignal(0),
		exploreTitle:      ui.NewSignal(""),
		exploreResults:    ui.NewSignalFunc([]model.Book{}, func(_, _ []model.Book) bool { return false }),
		exploreLoading:    ui.NewSignal(false),
		exploreStatus:     ui.NewSignal(""),

		detailBook:     ui.NewSignal(model.Book{}),
		detailChapters: ui.NewSignalFunc([]model.BookChapter{}, func(_, _ []model.BookChapter) bool { return false }),
		detailLoading:  ui.NewSignal(false),
		detailStatus:   ui.NewSignal(""),
		detailInShelf:  ui.NewSignal(false),

		readerBook:       ui.NewSignal(model.Book{}),
		readerChapters:   ui.NewSignalFunc([]model.BookChapter{}, func(_, _ []model.BookChapter) bool { return false }),
		readerChapterIdx: ui.NewSignal(0),
		readerTitle:      ui.NewSignal(""),
		readerBody:       ui.NewSignal(""),
		readerLoading:    ui.NewSignal(false),
		readerError:      ui.NewSignal(""),
		readerPage:       ui.NewSignal(0),
		readerOverlay:    ui.NewSignal(true),
		readerTOCOpen:    ui.NewSignal(false),
		readerCfgOpen:    ui.NewSignal(false),
		readerBookmarks:  ui.NewSignalFunc([]model.Bookmark{}, func(_, _ []model.Bookmark) bool { return false }),
		readerBMOpen:     ui.NewSignal(false),

		sourceFilter:        ui.NewSignal(""),
		sourceImportOpen:    ui.NewSignal(false),
		sourceImportURL:     ui.NewSignal(""),
		sourceImportText:    ui.NewSignal(""),
		sourceImportLoading: ui.NewSignal(false),
		sourceImportMsg:     ui.NewSignal(""),

		replaceImportOpen: ui.NewSignal(false),
		replaceImportText: ui.NewSignal(""),
		replaceAddName:    ui.NewSignal(""),
		replaceAddPat:     ui.NewSignal(""),
		replaceAddRep:     ui.NewSignal(""),
		replaceMsg:        ui.NewSignal(""),
	}
	a.ReloadAll()
	return a
}

// ReloadAll refreshes books, sources, replace rules, and settings from SQLite.
func (a *App) ReloadAll() {
	if a.store == nil {
		return
	}
	ctx := context.Background()
	if books, err := a.store.ListBooks(ctx); err == nil {
		a.books.Set(books)
	}
	if srcs, err := a.store.ListBookSources(ctx); err == nil {
		a.sources.Set(srcs)
	}
	if rules, err := a.store.ListReplaceRules(ctx); err == nil {
		a.replaceRules.Set(rules)
	}
	if rc, err := a.store.GetReaderConfig(ctx); err == nil {
		a.readerCfg.Set(rc)
	}
	if as, err := a.store.GetAppSettings(ctx); err == nil {
		a.appSettings.Set(as)
	}
}

func (a *App) post(fn func()) {
	if a.ctxUI != nil {
		a.ctxUI.Post(fn)
		return
	}
	fn()
}

func (a *App) showToast(msg string) {
	a.toast.Set(msg)
}

func (a *App) findSource(sourceURL string) (model.BookSource, bool) {
	for _, src := range a.sources.Peek() {
		if src.BookSourceURL == sourceURL {
			return src, true
		}
	}
	return model.BookSource{}, false
}

func (a *App) isInShelf(bookURL string) bool {
	for _, b := range a.books.Peek() {
		if b.BookURL == bookURL {
			return true
		}
	}
	return false
}

// ImportLocalFile imports a .txt, .epub, or .json file into the app.
func (a *App) ImportLocalFile(path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	ctx := context.Background()
	switch ext {
	case ".txt":
		book, chapters, err := localbook.ImportTXT(path, model.DefaultTxtTocRules())
		if err != nil {
			a.showToast(err.Error())
			return err
		}
		if a.store != nil {
			if err := a.store.SaveBook(ctx, book); err != nil {
				return err
			}
			if err := a.store.SaveChapters(ctx, book.BookURL, chapters); err != nil {
				return err
			}
		}
		a.ReloadAll()
		a.showToast(fmt.Sprintf("已导入《%s》（%d 章）", book.Name, len(chapters)))
		return nil
	case ".epub":
		book, chapters, err := localbook.ImportEPUB(path)
		if err != nil {
			a.showToast(err.Error())
			return err
		}
		if a.store != nil {
			if err := a.store.SaveBook(ctx, book); err != nil {
				return err
			}
			if err := a.store.SaveChapters(ctx, book.BookURL, chapters); err != nil {
				return err
			}
		}
		a.ReloadAll()
		a.showToast(fmt.Sprintf("已导入《%s》（%d 章）", book.Name, len(chapters)))
		return nil
	case ".json":
		return a.importJSONFile(path)
	default:
		err := fmt.Errorf("暂不支持的文件格式: %s", ext)
		a.showToast(err.Error())
		return err
	}
}

func (a *App) importJSONFile(path string) error {
	raw, err := readLocalFile(path)
	if err != nil {
		return err
	}
	if srcs, err := model.ParseBookSourcesJSON(raw); err == nil {
		if a.store != nil {
			_ = a.store.SaveBookSources(context.Background(), srcs)
		}
		a.ReloadAll()
		a.showToast(fmt.Sprintf("已导入 %d 个书源", len(srcs)))
		return nil
	}
	if rules, err := model.ParseReplaceRulesJSON(raw); err == nil {
		if a.store != nil {
			_ = a.store.SaveReplaceRules(context.Background(), rules)
		}
		a.ReloadAll()
		a.showToast(fmt.Sprintf("已导入 %d 条替换规则", len(rules)))
		return nil
	}
	err = fmt.Errorf("无法识别的 Legado JSON 文件")
	a.showToast(err.Error())
	return err
}

// HandleOpenURL handles legado://import/{type}?src={url} deep links.
func (a *App) HandleOpenURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "legado" || u.Host != "import" {
		return
	}
	srcURL := u.Query().Get("src")
	if srcURL == "" {
		return
	}
	kind := strings.TrimPrefix(u.Path, "/")
	go func() {
		req, err := http.NewRequest(http.MethodGet, srcURL, nil)
		if err != nil {
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			a.post(func() { a.showToast("导入链接下载失败: " + err.Error()) })
			return
		}
		defer resp.Body.Close()
		data, err := readAllLimit(resp.Body, 5<<20)
		if err != nil {
			return
		}
		switch kind {
		case "bookSource":
			if srcs, err := model.ParseBookSourcesJSON(data); err == nil {
				if a.store != nil {
					_ = a.store.SaveBookSources(context.Background(), srcs)
				}
				a.post(func() {
					a.ReloadAll()
					a.tab.Set(2)
					a.showToast(fmt.Sprintf("已导入 %d 个书源", len(srcs)))
				})
			}
		case "replaceRule":
			if rules, err := model.ParseReplaceRulesJSON(data); err == nil {
				if a.store != nil {
					_ = a.store.SaveReplaceRules(context.Background(), rules)
				}
				a.post(func() {
					a.ReloadAll()
					a.showToast(fmt.Sprintf("已导入 %d 条替换规则", len(rules)))
				})
			}
		}
	}()
}

// PickAndImportLocalFile opens the native file picker and imports selected books/rules.
func (a *App) PickAndImportLocalFile() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: "选择 TXT / EPUB / 书源 JSON",
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() {
			for _, p := range paths {
				_ = a.ImportLocalFile(p)
			}
		})
	}()
}

// Shared styles
var (
	fillStyle   = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	mutedStyle  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	titleStyle  = s.Of(s.FontSize(16), s.FontWeight(s.Semibold))
	badgeStyle  = s.Of(s.FontSize(11), s.Padding(2, 6), s.Radius(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	cardStyle   = s.Of(s.Padding(12, 14), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	chipStyle   = s.Of(s.Padding(6, 12), s.Radius(16), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	activeChip  = s.Of(s.Padding(6, 12), s.Radius(16), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	accentColor = s.RGB(52, 96, 205)
)

func iconFn(draw func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect, color s.Color) {
	return func(p *ui.Painter, r ui.Rect, color s.Color) {
		var l ui.Path
		_ = l
		draw(p, r)
	}
}

func makeTabIcons() []mobile.BarButton {
	return []mobile.BarButton{
		{
			Label: "书架",
			Icon: func(p *ui.Painter, r ui.Rect, c s.Color) {
				var l ui.Path
				l.MoveTo(r.X+4, r.Y+4).LineTo(r.X+11, r.Y+4).LineTo(r.X+11, r.Y+20).LineTo(r.X+4, r.Y+20).Close()
				l.MoveTo(r.X+13, r.Y+6).LineTo(r.X+20, r.Y+6).LineTo(r.X+20, r.Y+20).LineTo(r.X+13, r.Y+20).Close()
				p.StrokePath(&l, 1.8, c)
			},
		},
		{
			Label: "发现",
			Icon: func(p *ui.Painter, r ui.Rect, c s.Color) {
				var l ui.Path
				l.Circle(r.X+12, r.Y+12, 8.5)
				l.MoveTo(r.X+15.5, r.Y+8.5).LineTo(r.X+10.5, r.Y+10.5).LineTo(r.X+8.5, r.Y+15.5).LineTo(r.X+13.5, r.Y+13.5).Close()
				p.StrokePath(&l, 1.8, c)
			},
		},
		{
			Label: "书源",
			Icon: func(p *ui.Painter, r ui.Rect, c s.Color) {
				var l ui.Path
				l.MoveTo(r.X+4, r.Y+7).LineTo(r.X+20, r.Y+7)
				l.MoveTo(r.X+4, r.Y+12).LineTo(r.X+20, r.Y+12)
				l.MoveTo(r.X+4, r.Y+17).LineTo(r.X+15, r.Y+17)
				p.StrokePath(&l, 1.8, c)
			},
		},
		{
			Label: "我的",
			Icon: func(p *ui.Painter, r ui.Rect, c s.Color) {
				var l ui.Path
				l.Circle(r.X+12, r.Y+8.5, 4)
				l.MoveTo(r.X+5, r.Y+20).LineTo(r.X+7, r.Y+16).LineTo(r.X+17, r.Y+16).LineTo(r.X+19, r.Y+20)
				p.StrokePath(&l, 1.8, c)
			},
		},
	}
}

// View renders the root mobile UI.
func (a *App) View() {
	c := ui.Current()
	a.ctxUI = c

	ui.Effect(func() {
		if a.appSettings.Get().DarkMode {
			c.SetTheme(ui.DarkTheme())
		} else {
			c.SetTheme(nil)
		}
	})

	tabs := makeTabIcons()
	ui.Box().Style(fillStyle, s.Background(s.Palette.Background)).Children(func() {
		ui.Dynamic(func() {
			switch a.screen.Get() {
			case screenSearch:
				a.searchView()
			case screenExploreBooks:
				a.exploreBooksView()
			case screenBookDetail:
				a.bookDetailView()
			case screenReader:
				a.readerView()
			case screenReplaceRules:
				a.replaceRulesView()
			default:
				ui.Column().Style(fillStyle).Children(func() {
					ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						ui.Dynamic(func() {
							switch a.tab.Get() {
							case 0:
								a.shelfView()
							case 1:
								a.exploreView()
							case 2:
								a.sourceView()
							default:
								a.mineView()
							}
						})
					})
					mobile.BottomBar(a.tab, tabs...)
				})
			}
		})

		// Lightweight toast banner
		ui.Show(func() bool { return a.toast.Get() != "" }, func() {
			ui.Row().Style(
				s.Position(s.Absolute),
				s.Bottom(92),
				s.Left(20),
				s.Right(20),
				s.Padding(10, 14),
				s.Radius(12),
				s.Background(s.RGBA(25, 28, 36, 0.92)),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(8),
			).Children(func() {
				ui.Text(a.toast).Style(s.FontSize(13), s.TextColor(s.RGB(255, 255, 255)), s.Grow(1))
				ui.Text("关闭").Style(s.FontSize(12), s.TextColor(s.RGB(160, 195, 255))).OnClick(func() {
					a.toast.Set("")
				})
			})
		})
	})
}
