package uiapp

import (
	"context"
	"fmt"
	"io"
	"os"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/model"
)

func readLocalFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func readAllLimit(r io.Reader, limit int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, limit))
}

func (a *App) shelfView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: "书架",
			Trailing: func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center), s.PaddingRight(8)).Children(func() {
					ui.Button("搜索").OnClick(func() {
						a.screen.Set(screenSearch)
					})
					ui.Button(func() string {
						if a.appSettings.Get().ShelfLayout == model.ShelfLayoutGrid {
							return "列表"
						}
						return "网格"
					}).OnClick(func() {
						cfg := a.appSettings.Peek()
						if cfg.ShelfLayout == model.ShelfLayoutGrid {
							cfg.ShelfLayout = model.ShelfLayoutList
						} else {
							cfg.ShelfLayout = model.ShelfLayoutGrid
						}
						a.appSettings.Set(cfg)
						if a.store != nil {
							_ = a.store.SaveAppSettings(context.Background(), cfg)
						}
					})
					ui.Button("导入").OnClick(func() {
						a.PickAndImportLocalFile()
					})
				})
			},
		})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				books := a.books.Get()
				layout := a.appSettings.Get().ShelfLayout
				if len(books) == 0 {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(64, 24),
						s.Align(s.Center),
						s.Gap(12),
					).Children(func() {
						ui.Text("书架空空如也").Style(s.FontSize(18), s.FontWeight(s.Semibold))
						ui.Text("点击右上角“搜索”查找网络小说，或“导入”本地 TXT / EPUB 电子书。").Style(mutedStyle, s.TextAlign(s.Center))
						ui.Row().Style(s.Gap(10), s.PaddingTop(8)).Children(func() {
							ui.PrimaryButton("搜索找书").OnClick(func() { a.screen.Set(screenSearch) })
							ui.Button("导入本地书").OnClick(func() { a.PickAndImportLocalFile() })
						})
					})
					return
				}

				if layout == model.ShelfLayoutGrid {
					ui.Row().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12), s.Wrap(true)).Children(func() {
						for _, b := range books {
							book := b
							a.shelfGridCard(book)
						}
					})
					return
				}

				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(8)).Children(func() {
					for _, b := range books {
						book := b
						a.shelfListRow(book)
					}
				})
			})
		})
	})

	mobile.ActionSheet(a.shelfActionOpen, mobile.ActionSheetOptions{
		Title:  "书籍操作",
		Cancel: "取消",
	},
		mobile.Action{
			Label: "继续阅读",
			OnTap: func() { a.openReader(a.shelfActionBook.Peek()) },
		},
		mobile.Action{
			Label: "书籍详情",
			OnTap: func() { a.openBookDetail(a.shelfActionBook.Peek()) },
		},
		mobile.Action{
			Label:       "移出书架",
			Destructive: true,
			OnTap: func() {
				b := a.shelfActionBook.Peek()
				if a.store != nil {
					_ = a.store.DeleteBook(context.Background(), b.BookURL)
				}
				a.ReloadAll()
				a.showToast(fmt.Sprintf("已移除《%s》", b.Name))
			},
		},
	)
}

func (a *App) shelfListRow(book model.Book) {
	badge := book.OriginName
	if badge == "" {
		if book.IsLocal {
			badge = "本地"
		} else {
			badge = "网文"
		}
	}
	coverColor := bookCoverColor(book.Name)
	ui.Row().Style(cardStyle, s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).OnClick(func() {
		a.openReader(book)
	}).Children(func() {
		ui.Box().Style(
			s.Width(48), s.Height(64), s.Radius(8), s.NoShrink(true),
			s.Background(coverColor), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			initial := firstRune(book.Name)
			ui.Text(initial).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(s.RGB(255, 255, 255)))
		})

		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(book.Name).Style(titleStyle, s.MaxLines(1), s.Grow(1))
				ui.Text(badge).Style(badgeStyle, s.NoShrink(true))
			})
			ui.Text(book.DisplayAuthor()).Style(mutedStyle, s.MaxLines(1))
			progress := book.DisplayProgress()
			if book.TotalChapterNum > 0 {
				progress = fmt.Sprintf("%d/%d · %s", min(book.DurChapterIndex+1, book.TotalChapterNum), book.TotalChapterNum, progress)
			}
			ui.Text(progress).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		})

		ui.Button("⋯").OnClick(func() {
			a.shelfActionBook.Set(book)
			a.shelfActionOpen.Set(true)
		})
	})
}

func (a *App) shelfGridCard(book model.Book) {
	coverColor := bookCoverColor(book.Name)
	ui.Column().Style(cardStyle, s.Width(116), s.Gap(6), s.Align(s.Center)).OnClick(func() {
		a.openReader(book)
	}).Children(func() {
		ui.Box().Style(
			s.Width(86), s.Height(112), s.Radius(8),
			s.Background(coverColor), s.Align(s.Center), s.Justify(s.Center), s.Padding(8),
		).Children(func() {
			ui.Text(book.Name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.RGB(255, 255, 255)), s.TextAlign(s.Center), s.MaxLines(3))
		})
		ui.Text(book.Name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.MaxLines(1))
		ui.Text(book.DisplayAuthor()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
	})
}

func bookCoverColor(name string) s.Color {
	palette := []s.Color{
		s.RGB(63, 99, 173),
		s.RGB(44, 128, 117),
		s.RGB(142, 82, 108),
		s.RGB(168, 102, 54),
		s.RGB(84, 92, 148),
		s.RGB(66, 118, 148),
	}
	var sum int
	for _, r := range name {
		sum += int(r)
	}
	return palette[sum%len(palette)]
}

func firstRune(str string) string {
	for _, r := range str {
		return string(r)
	}
	return "书"
}
