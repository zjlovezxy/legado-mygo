package uiapp

import (
	"context"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/model"
)

func (a *App) openBookDetail(book model.Book) {
	a.detailBook.Set(book)
	a.detailChapters.Set(nil)
	a.detailInShelf.Set(a.isInShelf(book.BookURL))
	a.detailStatus.Set("正在获取书籍信息与目录...")
	a.detailLoading.Set(true)
	a.screen.Set(screenBookDetail)

	go func() {
		ctx := context.Background()
		if book.IsLocal {
			var chs []model.BookChapter
			if a.store != nil {
				chs, _ = a.store.ListChapters(ctx, book.BookURL)
			}
			a.post(func() {
				a.detailLoading.Set(false)
				a.detailChapters.Set(chs)
				a.detailStatus.Set(fmt.Sprintf("本地书籍 · 共 %d 章", len(chs)))
			})
			return
		}

		src, ok := a.findSource(book.Origin)
		if !ok {
			a.post(func() {
				a.detailLoading.Set(false)
				a.detailStatus.Set("未找到对应书源")
			})
			return
		}
		updated, _ := a.svc.LoadBookInfo(ctx, src, book)
		chs, err := a.svc.LoadTOC(ctx, src, updated)
		if len(chs) > 0 {
			updated.TotalChapterNum = len(chs)
			updated.LatestChapterTitle = chs[len(chs)-1].Title
			if a.store != nil && a.isInShelf(updated.BookURL) {
				_ = a.store.SaveBook(ctx, updated)
				_ = a.store.SaveChapters(ctx, updated.BookURL, chs)
			}
		}
		a.post(func() {
			a.detailLoading.Set(false)
			a.detailBook.Set(updated)
			a.detailChapters.Set(chs)
			if err != nil {
				a.detailStatus.Set("目录加载失败: " + err.Error())
			} else {
				a.detailStatus.Set(fmt.Sprintf("共 %d 章", len(chs)))
			}
		})
	}()
}

func (a *App) bookDetailView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: "书籍详情",
			Leading: func() {
				ui.Button("返回").OnClick(func() { a.screen.Set(screenTabs) })
			},
		})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				book := a.detailBook.Get()
				chs := a.detailChapters.Get()
				ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
					// Header card
					ui.Row().Style(cardStyle, s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
						ui.Box().Style(
							s.Width(72), s.Height(98), s.Radius(10), s.NoShrink(true),
							s.Background(bookCoverColor(book.Name)), s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Text(firstRune(book.Name)).Style(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(s.RGB(255, 255, 255)))
						})
						ui.Column().Style(s.Grow(1), s.Gap(6)).Children(func() {
							ui.Text(book.Name).Style(s.FontSize(20), s.FontWeight(s.Bold))
							ui.Text(book.DisplayAuthor()).Style(mutedStyle)
							ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
								if book.OriginName != "" {
									ui.Text(book.OriginName).Style(badgeStyle)
								}
								if book.Kind != "" {
									ui.Text(book.Kind).Style(badgeStyle)
								}
								if book.WordCount != "" {
									ui.Text(book.WordCount).Style(badgeStyle)
								}
							})
						})
					})

					// Actions
					ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						inShelf := a.detailInShelf.Get()
						label := "加入书架"
						if inShelf {
							label = "移出书架"
						}
						ui.Button(label).Style(s.Grow(1)).OnClick(func() {
							ctx := context.Background()
							if a.detailInShelf.Peek() {
								if a.store != nil {
									_ = a.store.DeleteBook(ctx, book.BookURL)
								}
								a.detailInShelf.Set(false)
								a.ReloadAll()
								a.showToast("已移出书架")
							} else {
								if a.store != nil {
									_ = a.store.SaveBook(ctx, book)
									if len(chs) > 0 {
										_ = a.store.SaveChapters(ctx, book.BookURL, chs)
									}
								}
								a.detailInShelf.Set(true)
								a.ReloadAll()
								a.showToast("已加入书架")
							}
						})
						ui.PrimaryButton("开始阅读").Style(s.Grow(1)).OnClick(func() {
							a.openReaderWithChapters(book, chs)
						})
					})

					// Intro
					if book.Intro != "" {
						ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(6)).Children(func() {
							ui.Text("简介").Style(titleStyle)
							ui.Text(book.Intro).Style(s.FontSize(14), s.LineHeight(1.6))
						})
					}

					// TOC Preview
					ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
							ui.Text("目录").Style(titleStyle)
							ui.Text(a.detailStatus).Style(mutedStyle)
						})
						limit := min(len(chs), 40)
						for i := range limit {
							ch := chs[i]
							idx := i
							ui.Row().Style(s.Width(s.Fill), s.Padding(8, 2), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).OnClick(func() {
								b := book
								b.DurChapterIndex = idx
								b.DurChapterTitle = ch.Title
								a.openReaderWithChapters(b, chs)
							}).Children(func() {
								ui.Text(ch.Title).Style(s.FontSize(14), s.MaxLines(1))
							})
						}
						if len(chs) > limit {
							ui.Textf("还有 %d 章，进入阅读器可查看完整目录", len(chs)-limit).Style(mutedStyle)
						}
					})
				})
			})
		})
	})
}
