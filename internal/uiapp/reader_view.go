package uiapp

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/engine"
	"legado-mygo/internal/model"
)

func readerThemeColors(theme model.ReaderTheme) (bg, fg, barBg, muted s.Color) {
	switch theme {
	case model.ThemeSepia:
		return s.RGB(244, 236, 216), s.RGB(58, 46, 32), s.RGB(234, 224, 200), s.RGB(122, 104, 82)
	case model.ThemeEyeCare:
		return s.RGB(204, 228, 202), s.RGB(36, 52, 38), s.RGB(190, 216, 188), s.RGB(84, 106, 86)
	case model.ThemeDark:
		return s.RGB(24, 26, 30), s.RGB(198, 202, 210), s.RGB(34, 37, 44), s.RGB(128, 134, 148)
	default:
		return s.RGB(252, 252, 250), s.RGB(34, 36, 40), s.RGB(242, 244, 248), s.RGB(115, 120, 130)
	}
}

func (a *App) openReader(book model.Book) {
	var chs []model.BookChapter
	if a.store != nil {
		chs, _ = a.store.ListChapters(context.Background(), book.BookURL)
	}
	a.openReaderWithChapters(book, chs)
}

func (a *App) openReaderWithChapters(book model.Book, chs []model.BookChapter) {
	a.readerBook.Set(book)
	a.readerChapters.Set(chs)
	a.readerOverlay.Set(false)
	a.readerTOCOpen.Set(false)
	a.readerCfgOpen.Set(false)
	a.readerBMOpen.Set(false)
	a.readerPage.Set(0)
	a.readerError.Set("")
	a.screen.Set(screenReader)

	if a.store != nil {
		if bms, err := a.store.ListBookmarks(context.Background(), book.BookURL); err == nil {
			a.readerBookmarks.Set(bms)
		}
	}

	if len(chs) == 0 && !book.IsLocal {
		a.readerLoading.Set(true)
		a.readerTitle.Set(book.Name)
		a.readerBody.Set("")
		go func() {
			src, ok := a.findSource(book.Origin)
			if !ok {
				a.post(func() {
					a.readerLoading.Set(false)
					a.readerError.Set("未找到对应书源")
				})
				return
			}
			loaded, err := a.svc.LoadTOC(context.Background(), src, book)
			a.post(func() {
				if err != nil || len(loaded) == 0 {
					a.readerLoading.Set(false)
					if err != nil {
						a.readerError.Set("目录加载失败: " + err.Error())
					} else {
						a.readerError.Set("目录为空")
					}
					return
				}
				a.readerChapters.Set(loaded)
				if a.store != nil && a.isInShelf(book.BookURL) {
					_ = a.store.SaveChapters(context.Background(), book.BookURL, loaded)
				}
				idx := max(0, min(book.DurChapterIndex, len(loaded)-1))
				a.loadReaderChapter(idx)
			})
		}()
		return
	}

	if len(chs) == 0 {
		a.readerTitle.Set(book.Name)
		a.readerBody.Set("本书暂无章节内容。")
		a.readerLoading.Set(false)
		return
	}

	idx := max(0, min(book.DurChapterIndex, len(chs)-1))
	a.loadReaderChapter(idx)
}

func (a *App) loadReaderChapter(idx int) {
	chs := a.readerChapters.Peek()
	if idx < 0 || idx >= len(chs) {
		return
	}
	book := a.readerBook.Peek()
	ch := chs[idx]

	a.readerChapterIdx.Set(idx)
	a.readerPage.Set(0)
	a.readerLoading.Set(true)
	a.readerError.Set("")
	a.readerTitle.Set(ch.Title)
	a.readerBody.Set("")

	// Persist reading progress.
	book.DurChapterIndex = idx
	book.DurChapterTitle = ch.Title
	a.readerBook.Set(book)
	if a.store != nil && a.isInShelf(book.BookURL) {
		_ = a.store.UpdateProgress(context.Background(), book.BookURL, idx, ch.Title, 0)
		a.ReloadAll()
	}

	go func() {
		src, _ := a.findSource(book.Origin)
		raw, err := a.svc.LoadContent(context.Background(), src, book, ch)
		a.post(func() {
			a.readerLoading.Set(false)
			if err != nil {
				a.readerError.Set("正文加载失败: " + err.Error())
				return
			}
			a.readerBody.Set(raw)
		})
	}()
}

func (a *App) readerDisplayText() (title string, paragraphs []string) {
	cfg := a.readerCfg.Get()
	book := a.readerBook.Get()
	rawTitle := a.readerTitle.Get()
	rawBody := a.readerBody.Get()
	rules := a.replaceRules.Get()

	title = rawTitle
	body := rawBody
	if cfg.ReplaceEnabled && len(rules) > 0 {
		title = engine.ApplyReplaceRules(title, book.Name, book.Origin, true, rules)
		body = engine.ApplyReplaceRules(body, book.Name, book.Origin, false, rules)
	}
	for _, line := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			paragraphs = append(paragraphs, t)
		}
	}
	return title, paragraphs
}

// paginateParagraphs groups paragraphs into pages sized approximately for a mobile viewport.
func paginateParagraphs(paragraphs []string, fontSize float32) [][]string {
	if len(paragraphs) == 0 {
		return [][]string{{"（本章暂无内容）"}}
	}
	charsPerPage := int(380 * (18.0 / max(12.0, fontSize)))
	if charsPerPage < 120 {
		charsPerPage = 120
	}
	var pages [][]string
	var cur []string
	count := 0
	for _, p := range paragraphs {
		plen := utf8.RuneCountInString(p) + 20
		if len(cur) > 0 && count+plen > charsPerPage {
			pages = append(pages, cur)
			cur = nil
			count = 0
		}
		cur = append(cur, p)
		count += plen
	}
	if len(cur) > 0 {
		pages = append(pages, cur)
	}
	return pages
}

func (a *App) saveReaderCfg(cfg model.ReaderConfig) {
	a.readerCfg.Set(cfg)
	if a.store != nil {
		_ = a.store.SaveReaderConfig(context.Background(), cfg)
	}
}

func (a *App) addBookmark() {
	book := a.readerBook.Peek()
	idx := a.readerChapterIdx.Peek()
	title := a.readerTitle.Peek()
	body := a.readerBody.Peek()
	snippet := title
	for _, line := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			r := []rune(t)
			if len(r) > 40 {
				t = string(r[:40]) + "…"
			}
			snippet = t
			break
		}
	}
	bm := model.Bookmark{
		Time:         time.Now().UnixMilli(),
		BookURL:      book.BookURL,
		BookName:     book.Name,
		BookAuthor:   book.Author,
		ChapterIndex: idx,
		ChapterName:  title,
		BookText:     snippet,
	}
	if a.store != nil && a.isInShelf(book.BookURL) {
		_ = a.store.SaveBookmark(context.Background(), bm)
		if bms, err := a.store.ListBookmarks(context.Background(), book.BookURL); err == nil {
			a.readerBookmarks.Set(bms)
		}
	} else {
		list := append([]model.Bookmark{bm}, a.readerBookmarks.Peek()...)
		a.readerBookmarks.Set(list)
	}
	a.showToast("已添加书签")
}

func (a *App) readerView() {
	ui.Box().Style(fillStyle).Children(func() {
		// Theme background fills entire screen
		ui.Box().Style(s.Dynamic(func() s.Attr {
			bg, _, _, _ := readerThemeColors(a.readerCfg.Get().Theme)
			return s.Of(fillStyle, s.Background(bg))
		})).OnClick(func() {
			a.readerOverlay.Set(!a.readerOverlay.Peek())
		}).Children(func() {
			ui.Column().Style(fillStyle).Children(func() {
				// Subtle top status line
				ui.Row().Style(s.Dynamic(func() s.Attr {
					cfg := a.readerCfg.Get()
					_, _, _, muted := readerThemeColors(cfg.Theme)
					return s.Of(s.Width(s.Fill), s.Padding(10, cfg.MarginH, 4, cfg.MarginH), s.Justify(s.SpaceBetween), s.TextColor(muted), s.FontSize(12))
				})).Children(func() {
					ui.Text(a.readerTitle).Style(s.MaxLines(1), s.Grow(1))
					ui.Text(func() string {
						chs := a.readerChapters.Get()
						if len(chs) == 0 {
							return ""
						}
						return fmt.Sprintf("%d/%d", a.readerChapterIdx.Get()+1, len(chs))
					})
				})

				// Main reading area
				ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Dynamic(func() {
						cfg := a.readerCfg.Get()
						_, fg, _, muted := readerThemeColors(cfg.Theme)
						if a.readerLoading.Get() {
							ui.Column().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								ui.Text("加载章节中...").Style(s.FontSize(15), s.TextColor(muted))
							})
							return
						}
						if errMsg := a.readerError.Get(); errMsg != "" {
							ui.Column().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center), s.Padding(24), s.Gap(12)).Children(func() {
								ui.Text(errMsg).Style(s.FontSize(14), s.TextColor(muted), s.TextAlign(s.Center))
								ui.PrimaryButton("重试").OnClick(func() {
									a.loadReaderChapter(a.readerChapterIdx.Peek())
								})
							})
							return
						}

						title, paragraphs := a.readerDisplayText()

						if cfg.PageMode == model.PageModePaged {
							pages := paginateParagraphs(paragraphs, cfg.FontSize)
							ui.Column().Style(fillStyle).Children(func() {
								mobile.PageView(a.readerPage, len(pages), func(i int) {
									ui.Column().Style(s.Of(
										fillStyle,
										s.Padding(cfg.MarginV, cfg.MarginH),
										s.Gap(cfg.ParagraphGap),
									)).Children(func() {
										if i == 0 {
											ui.Text(title).Style(s.FontSize(cfg.FontSize+4), s.FontWeight(s.Bold), s.TextColor(fg), s.PaddingBottom(6))
										}
										for _, p := range pages[i] {
											ui.Text(p).Style(s.FontSize(cfg.FontSize), s.LineHeight(cfg.LineHeight), s.TextColor(fg))
										}
									})
								})
								ui.Row().Style(s.Width(s.Fill), s.Padding(6, cfg.MarginH, 10, cfg.MarginH), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
									ui.Text(func() string {
										return fmt.Sprintf("第 %d / %d 页", min(a.readerPage.Get()+1, len(pages)), len(pages))
									}).Style(s.FontSize(12), s.TextColor(muted))
									ui.Row().Style(s.Gap(8)).Children(func() {
										ui.Button("上一章").OnClick(func() { a.loadReaderChapter(a.readerChapterIdx.Peek() - 1) })
										ui.Button("下一章").OnClick(func() { a.loadReaderChapter(a.readerChapterIdx.Peek() + 1) })
									})
								})
							})
							return
						}

						// Scroll reading mode
						ui.ScrollView().Style(fillStyle).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Padding(cfg.MarginV, cfg.MarginH, 60, cfg.MarginH), s.Gap(cfg.ParagraphGap)).Children(func() {
								ui.Text(title).Style(s.FontSize(cfg.FontSize+5), s.FontWeight(s.Bold), s.TextColor(fg), s.PaddingBottom(8))
								for _, p := range paragraphs {
									ui.Text(p).Style(s.FontSize(cfg.FontSize), s.LineHeight(cfg.LineHeight), s.TextColor(fg))
								}
								ui.Row().Style(s.Width(s.Fill), s.PaddingTop(24), s.Gap(12), s.Justify(s.Center)).Children(func() {
									ui.Button("上一章").OnClick(func() { a.loadReaderChapter(a.readerChapterIdx.Peek() - 1) })
									ui.PrimaryButton("下一章").OnClick(func() { a.loadReaderChapter(a.readerChapterIdx.Peek() + 1) })
								})
							})
						})
					})
				})
			})
		})

		// Top overlay bar
		ui.Show(a.readerOverlay, func() {
			ui.Row().Style(s.Dynamic(func() s.Attr {
				_, fg, barBg, _ := readerThemeColors(a.readerCfg.Get().Theme)
				return s.Of(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
					s.Padding(10, 12), s.Background(barBg), s.TextColor(fg),
					s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8),
				)
			})).Children(func() {
				ui.Button("返回").OnClick(func() { a.screen.Set(screenTabs) })
				ui.Text(func() string { return a.readerBook.Get().Name }).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.MaxLines(1), s.Grow(1), s.TextAlign(s.Center))
				ui.Button("书签").OnClick(func() { a.addBookmark() })
			})

			// Bottom overlay bar
			ui.Column().Style(s.Dynamic(func() s.Attr {
				_, fg, barBg, _ := readerThemeColors(a.readerCfg.Get().Theme)
				return s.Of(
					s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0),
					s.Padding(10, 14, 18, 14), s.Background(barBg), s.TextColor(fg), s.Gap(10),
				)
			})).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Button("上一章").OnClick(func() { a.loadReaderChapter(a.readerChapterIdx.Peek() - 1) })
					ui.Button("目录").OnClick(func() { a.readerTOCOpen.Set(true) })
					ui.Button("设置").OnClick(func() { a.readerCfgOpen.Set(true) })
					ui.Button("书签列表").OnClick(func() { a.readerBMOpen.Set(true) })
					ui.Button("下一章").OnClick(func() { a.loadReaderChapter(a.readerChapterIdx.Peek() + 1) })
				})
			})
		})
	})

	// TOC Sheet
	mobile.Sheet(a.readerTOCOpen, mobile.SheetOptions{Detents: []float32{0.6, 0.9}, Label: "目录"}, func() {
		ui.Column().Style(fillStyle).Children(func() {
			ui.Row().Style(s.Padding(12, 16), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("目录").Style(s.FontSize(18), s.FontWeight(s.Bold))
				ui.Text(func() string { return fmt.Sprintf("共 %d 章", len(a.readerChapters.Get())) }).Style(mutedStyle)
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					chs := a.readerChapters.Get()
					cur := a.readerChapterIdx.Get()
					ui.Column().Style(s.Width(s.Fill), s.Padding(0, 16, 24, 16)).Children(func() {
						for i, ch := range chs {
							idx := i
							title := ch.Title
							color := s.Palette.Text
							weight := s.Regular
							if idx == cur {
								color = s.Palette.Accent
								weight = s.Semibold
							}
							ui.Row().Style(s.Width(s.Fill), s.Padding(11, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).OnClick(func() {
								a.readerTOCOpen.Set(false)
								a.readerOverlay.Set(false)
								a.loadReaderChapter(idx)
							}).Children(func() {
								ui.Text(title).Style(s.FontSize(14), s.TextColor(color), s.FontWeight(weight), s.MaxLines(1))
							})
						}
					})
				})
			})
		})
	})

	// Bookmarks Sheet
	mobile.Sheet(a.readerBMOpen, mobile.SheetOptions{Detents: []float32{0.5}, Label: "书签"}, func() {
		ui.Column().Style(fillStyle, s.Padding(12, 16), s.Gap(10)).Children(func() {
			ui.Text("书签列表").Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					bms := a.readerBookmarks.Get()
					if len(bms) == 0 {
						ui.Text("暂无书签，点击阅读器右上角“书签”即可添加。").Style(mutedStyle, s.Padding(24, 0))
						return
					}
					ui.Column().Style(s.Gap(8)).Children(func() {
						for _, bm := range bms {
							item := bm
							ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(4)).OnClick(func() {
								a.readerBMOpen.Set(false)
								a.loadReaderChapter(item.ChapterIndex)
							}).Children(func() {
								ui.Text(item.ChapterName).Style(titleStyle, s.MaxLines(1))
								ui.Text(item.BookText).Style(mutedStyle, s.MaxLines(2))
							})
						}
					})
				})
			})
		})
	})

	// Reader Settings Sheet
	mobile.Sheet(a.readerCfgOpen, mobile.SheetOptions{Detents: []float32{0.55}, Label: "阅读设置"}, func() {
		ui.ScrollView().Style(fillStyle).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 16, 28, 16), s.Gap(16)).Children(func() {
				ui.Text("阅读设置").Style(s.FontSize(18), s.FontWeight(s.Bold))

				// Font size
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("字号").Style(titleStyle)
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.Button("A-").OnClick(func() {
							cfg := a.readerCfg.Peek()
							cfg.FontSize = max(12, cfg.FontSize-1)
							a.saveReaderCfg(cfg)
						})
						ui.Text(func() string { return fmt.Sprintf("%.0f", a.readerCfg.Get().FontSize) }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
						ui.Button("A+").OnClick(func() {
							cfg := a.readerCfg.Peek()
							cfg.FontSize = min(32, cfg.FontSize+1)
							a.saveReaderCfg(cfg)
						})
					})
				})

				// Line height
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("行距").Style(titleStyle)
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.Button("-").OnClick(func() {
							cfg := a.readerCfg.Peek()
							cfg.LineHeight = max(1.2, cfg.LineHeight-0.15)
							a.saveReaderCfg(cfg)
						})
						ui.Text(func() string { return fmt.Sprintf("%.2f", a.readerCfg.Get().LineHeight) }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
						ui.Button("+").OnClick(func() {
							cfg := a.readerCfg.Peek()
							cfg.LineHeight = min(2.6, cfg.LineHeight+0.15)
							a.saveReaderCfg(cfg)
						})
					})
				})

				// Page mode
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("翻页模式").Style(titleStyle)
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Button("滚动").OnClick(func() {
							cfg := a.readerCfg.Peek()
							cfg.PageMode = model.PageModeScroll
							a.saveReaderCfg(cfg)
						})
						ui.Button("分页").OnClick(func() {
							cfg := a.readerCfg.Peek()
							cfg.PageMode = model.PageModePaged
							a.saveReaderCfg(cfg)
						})
					})
				})

				// Theme selector
				ui.Column().Style(s.Gap(8)).Children(func() {
					ui.Text("阅读主题").Style(titleStyle)
					ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
						for _, th := range model.AllReaderThemes() {
							theme := th
							ui.Button(theme.Label()).OnClick(func() {
								cfg := a.readerCfg.Peek()
								cfg.Theme = theme
								a.saveReaderCfg(cfg)
							})
						}
					})
				})

				// Replace rules toggle
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("启用替换净化").Style(titleStyle)
					ui.Button(func() string {
						if a.readerCfg.Get().ReplaceEnabled {
							return "已开启"
						}
						return "已关闭"
					}).OnClick(func() {
						cfg := a.readerCfg.Peek()
						cfg.ReplaceEnabled = !cfg.ReplaceEnabled
						a.saveReaderCfg(cfg)
					})
				})
			})
		})
	})
}
