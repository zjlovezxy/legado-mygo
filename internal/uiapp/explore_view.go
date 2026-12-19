package uiapp

import (
	"context"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/model"
)

func (a *App) exploreView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: "发现",
			Trailing: func() {
				ui.Row().Style(s.PaddingRight(8)).Children(func() {
					ui.Button("搜索").OnClick(func() { a.screen.Set(screenSearch) })
				})
			},
		})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				var exploreSources []model.BookSource
				for _, src := range a.sources.Get() {
					if src.Enabled && src.EnabledExplore && strings.TrimSpace(src.ExploreURL) != "" {
						exploreSources = append(exploreSources, src)
					}
				}
				if len(exploreSources) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(64, 24), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text("暂无可用发现源").Style(s.FontSize(17), s.FontWeight(s.Semibold))
						ui.Text("请先在“书源”页导入包含 exploreUrl 规则的 Legado 书源。").Style(mutedStyle, s.TextAlign(s.Center))
						ui.PrimaryButton("去书源页").OnClick(func() { a.tab.Set(2) })
					})
					return
				}

				ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(14)).Children(func() {
					for _, src := range exploreSources {
						source := src
						kinds := model.ParseExploreKinds(source.ExploreURL)
						ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(10)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text(source.BookSourceName).Style(titleStyle)
								if source.BookSourceGroup != "" {
									ui.Text(source.BookSourceGroup).Style(badgeStyle)
								}
							})
							ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
								for _, k := range kinds {
									kind := k
									ui.Text(kind.Title).Style(chipStyle, s.FontSize(13)).OnClick(func() {
										a.openExploreCategory(source, kind)
									})
								}
							})
						})
					}
				})
			})
		})
	})
}

func (a *App) openExploreCategory(source model.BookSource, kind model.ExploreKind) {
	a.exploreTitle.Set(source.BookSourceName + " · " + kind.Title)
	a.exploreResults.Set(nil)
	a.exploreStatus.Set("加载中...")
	a.exploreLoading.Set(true)
	a.screen.Set(screenExploreBooks)

	go func() {
		books, err := a.svc.Explore(context.Background(), source, kind.URL, 1)
		a.post(func() {
			a.exploreLoading.Set(false)
			if err != nil {
				a.exploreStatus.Set("加载失败: " + err.Error())
				return
			}
			a.exploreResults.Set(books)
			if len(books) == 0 {
				a.exploreStatus.Set("未解析到书籍")
			} else {
				a.exploreStatus.Set(fmt.Sprintf("共 %d 本", len(books)))
			}
		})
	}()
}

func (a *App) exploreBooksView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: a.exploreTitle.Peek(),
			Leading: func() {
				ui.Button("返回").OnClick(func() { a.screen.Set(screenTabs) })
			},
		})
		ui.Text(a.exploreStatus).Style(mutedStyle, s.Padding(6, 16))
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				books := a.exploreResults.Get()
				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8)).Children(func() {
					for _, b := range books {
						book := b
						a.remoteBookRow(book)
					}
				})
			})
		})
	})
}

func (a *App) searchView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: "搜索",
			Leading: func() {
				ui.Button("返回").OnClick(func() { a.screen.Set(screenTabs) })
			},
		})

		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.searchQuery).Placeholder("输入书名或作者").OnSubmit(func() {
				a.runSearch()
			}).Style(s.Grow(1))
			ui.PrimaryButton("搜索").OnClick(func() {
				a.runSearch()
			})
		})

		ui.Text(a.searchStatus).Style(mutedStyle, s.Padding(2, 16))

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				results := a.searchResults.Get()
				if len(results) == 0 && !a.searchLoading.Get() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(48, 24), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text("输入关键字并发搜索所有已启用书源").Style(mutedStyle, s.TextAlign(s.Center))
					})
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8)).Children(func() {
					for _, b := range results {
						book := b
						a.remoteBookRow(book)
					}
				})
			})
		})
	})
}

func (a *App) runSearch() {
	kw := strings.TrimSpace(a.searchQuery.Peek())
	if kw == "" {
		a.searchStatus.Set("请输入搜索关键字")
		return
	}
	sources := a.sources.Peek()
	if len(sources) == 0 {
		a.searchStatus.Set("请先在“书源”页导入书源")
		return
	}
	a.searchLoading.Set(true)
	a.searchResults.Set(nil)
	a.searchStatus.Set(fmt.Sprintf("正在搜索 “%s” ...", kw))

	go func() {
		books, errs := a.svc.Search(context.Background(), sources, kw, 1)
		a.post(func() {
			a.searchLoading.Set(false)
			a.searchResults.Set(books)
			if len(errs) > 0 && len(books) == 0 {
				a.searchStatus.Set(fmt.Sprintf("未找到结果（%d 个书源出错）", len(errs)))
				return
			}
			status := fmt.Sprintf("找到 %d 本", len(books))
			if len(errs) > 0 {
				status += fmt.Sprintf("（%d 个书源失败）", len(errs))
			}
			a.searchStatus.Set(status)
		})
	}()
}

func (a *App) remoteBookRow(book model.Book) {
	ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(4)).OnClick(func() {
		a.openBookDetail(book)
	}).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(book.Name).Style(titleStyle, s.Grow(1), s.MaxLines(1))
			ui.Text(book.OriginName).Style(badgeStyle, s.NoShrink(true))
		})
		meta := book.DisplayAuthor()
		if book.Kind != "" {
			meta += " · " + book.Kind
		}
		if book.LatestChapterTitle != "" {
			meta += " · " + book.LatestChapterTitle
		}
		ui.Text(meta).Style(mutedStyle, s.MaxLines(1))
		if book.Intro != "" {
			ui.Text(book.Intro).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		}
	})
}
