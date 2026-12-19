package uiapp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/model"
)

const sampleBookSourceJSON = `[
  {
    "bookSourceUrl": "https://example-novel.invalid",
    "bookSourceName": "示例书源（规则模板）",
    "bookSourceGroup": "示例",
    "bookSourceType": 0,
    "enabled": true,
    "enabledExplore": true,
    "exploreUrl": "玄幻::/xuanhuan/{{page}}.html\n科幻::/kehuan/{{page}}.html",
    "searchUrl": "https://example-novel.invalid/search?q={{key}}&page={{page}}",
    "ruleSearch": {
      "bookList": ".book-list .item",
      "name": "a.title@text",
      "author": ".author@text",
      "bookUrl": "a.title@href",
      "intro": ".intro@text"
    },
    "ruleBookInfo": {
      "name": "h1@text",
      "author": ".author@text",
      "intro": "#intro@text",
      "tocUrl": "a.toc@href"
    },
    "ruleToc": {
      "chapterList": "#chapters a",
      "chapterName": "text",
      "chapterUrl": "href",
      "nextTocUrl": "a.next@href"
    },
    "ruleContent": {
      "content": "#content@html",
      "nextContentUrl": "a.next@href"
    }
  }
]`

func (a *App) sourceView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: "书源",
			Trailing: func() {
				ui.Row().Style(s.PaddingRight(8), s.Gap(4)).Children(func() {
					ui.Button("导入").OnClick(func() {
						a.sourceImportMsg.Set("")
						a.sourceImportOpen.Set(true)
					})
				})
			},
		})

		ui.Row().Style(s.Width(s.Fill), s.Padding(6, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.sourceFilter).Placeholder("筛选书源名称或分组").Style(s.Grow(1))
			ui.Text(func() string {
				return fmt.Sprintf("共 %d", len(a.sources.Get()))
			}).Style(mutedStyle, s.NoShrink(true))
		})

		ui.Row().Style(s.Width(s.Fill), s.Padding(2, 14, 8, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.PrimaryButton("网络导入").Style(s.Grow(1)).OnClick(func() {
				a.sourceImportMsg.Set("")
				a.sourceImportOpen.Set(true)
			})
			ui.Button("粘贴/文件").Style(s.Grow(1)).OnClick(func() {
				a.sourceImportMsg.Set("")
				a.sourceImportOpen.Set(true)
			})
			ui.Button("导入示例").OnClick(func() {
				a.importBookSourceText(sampleBookSourceJSON)
			})
		})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				filter := strings.ToLower(strings.TrimSpace(a.sourceFilter.Get()))
				all := a.sources.Get()
				var filtered []model.BookSource
				for _, src := range all {
					if filter == "" ||
						strings.Contains(strings.ToLower(src.BookSourceName), filter) ||
						strings.Contains(strings.ToLower(src.BookSourceGroup), filter) ||
						strings.Contains(strings.ToLower(src.BookSourceURL), filter) {
						filtered = append(filtered, src)
					}
				}
				if len(filtered) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(56, 24), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text("暂无书源").Style(s.FontSize(17), s.FontWeight(s.Semibold))
						ui.Text("兼容 Legado / 阅读 Sigma 的 JSON 书源格式，支持链接导入、粘贴导入和本地文件批量导入。").Style(mutedStyle, s.TextAlign(s.Center))
						ui.Row().Style(s.Gap(10)).Children(func() {
							ui.PrimaryButton("粘贴导入 JSON").OnClick(func() { a.sourceImportOpen.Set(true) })
							ui.Button("导入示例书源").OnClick(func() { a.importBookSourceText(sampleBookSourceJSON) })
						})
					})
					return
				}

				ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12, 24, 12), s.Gap(8)).Children(func() {
					for _, src := range filtered {
						source := src
						a.sourceRow(source)
					}
				})
			})
		})
	})

	mobile.Sheet(a.sourceImportOpen, mobile.SheetOptions{Detents: []float32{0.8, 0.94}, Label: "导入书源"}, func() {
		ui.ScrollView().Style(fillStyle).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 16, 28, 16), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("导入书源").Style(s.FontSize(18), s.FontWeight(s.Bold))
					ui.Button("填充示例").OnClick(func() { a.sourceImportText.Set(sampleBookSourceJSON) })
				})

				// Network URL import section
				ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text("网络导入（URL）").Style(titleStyle)
					ui.TextInput(a.sourceImportURL).Placeholder("输入书源链接 https://... 或 legado://...").OnSubmit(func() {
						a.importBookSourceURL(a.sourceImportURL.Peek())
					}).Style(s.Width(s.Fill))
					ui.PrimaryButton(func() string {
						if a.sourceImportLoading.Get() {
							return "导入中..."
						}
						return "开始网络导入"
					}).Style(s.Width(s.Fill)).OnClick(func() {
						if a.sourceImportLoading.Peek() {
							return
						}
						a.importBookSourceURL(a.sourceImportURL.Peek())
					})
				})

				// Paste JSON / local file section
				ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text("粘贴 JSON / 本地文件").Style(titleStyle)
					ui.TextArea(a.sourceImportText).Placeholder("在此粘贴 Legado 书源 JSON（对象/数组）或书源链接...").Style(s.Width(s.Fill), s.MinHeight(160))
					ui.Row().Style(s.Gap(10)).Children(func() {
						ui.Button("选择 JSON 文件").Style(s.Grow(1)).OnClick(func() { a.PickAndImportLocalFile() })
						ui.PrimaryButton("确认导入").Style(s.Grow(1)).OnClick(func() {
							a.importBookSourceText(a.sourceImportText.Peek())
						})
					})
				})

				ui.Text(a.sourceImportMsg).Style(mutedStyle)
			})
		})
	})
}

func (a *App) sourceRow(source model.BookSource) {
	on := ui.NewSignal(source.Enabled)
	ui.Row().Style(cardStyle, s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(source.BookSourceName).Style(titleStyle, s.MaxLines(1), s.Grow(1))
				if source.BookSourceGroup != "" {
					ui.Text(source.BookSourceGroup).Style(badgeStyle, s.NoShrink(true))
				}
			})
			ui.Text(source.BookSourceURL).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		})
		mobile.Switch(on, source.BookSourceName).OnClick(func() {
			next := !source.Enabled
			on.Set(next)
			if a.store != nil {
				_ = a.store.SetBookSourceEnabled(context.Background(), source.BookSourceURL, next)
			}
			a.ReloadAll()
		})
		ui.Button("删").OnClick(func() {
			if a.store != nil {
				_ = a.store.DeleteBookSource(context.Background(), source.BookSourceURL)
			}
			a.ReloadAll()
			a.showToast("已删除书源: " + source.BookSourceName)
		})
	})
}

func isImportURL(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "legado://")
}

func resolveBookSourceImportURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("请输入书源链接")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("链接格式无效: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "legado" {
		src := strings.TrimSpace(u.Query().Get("src"))
		if src == "" {
			return "", fmt.Errorf("legado:// 链接缺少 src 参数")
		}
		return resolveBookSourceImportURL(src)
	}
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("仅支持 http://、https:// 或 legado:// 链接")
	}
	return trimmed, nil
}

func (a *App) importBookSourceURL(rawURL string) {
	targetURL, err := resolveBookSourceImportURL(rawURL)
	if err != nil {
		a.sourceImportMsg.Set(err.Error())
		return
	}
	a.sourceImportLoading.Set(true)
	a.sourceImportMsg.Set("正在下载书源...")

	go func() {
		client := &http.Client{Timeout: 15 * time.Second}
		req, err := http.NewRequest(http.MethodGet, targetURL, nil)
		if err != nil {
			a.post(func() {
				a.sourceImportLoading.Set(false)
				a.sourceImportMsg.Set("创建请求失败: " + err.Error())
			})
			return
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 14; Mobile) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Mobile Safari/537.36")
		resp, err := client.Do(req)
		if err != nil {
			a.post(func() {
				a.sourceImportLoading.Set(false)
				a.sourceImportMsg.Set("下载失败: " + err.Error())
			})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			a.post(func() {
				a.sourceImportLoading.Set(false)
				a.sourceImportMsg.Set(fmt.Sprintf("下载失败: HTTP %d", resp.StatusCode))
			})
			return
		}
		data, err := readAllLimit(resp.Body, 10<<20)
		if err != nil {
			a.post(func() {
				a.sourceImportLoading.Set(false)
				a.sourceImportMsg.Set("读取响应失败: " + err.Error())
			})
			return
		}
		srcs, err := model.ParseBookSourcesJSON(data)
		if err != nil {
			a.post(func() {
				a.sourceImportLoading.Set(false)
				a.sourceImportMsg.Set("解析书源失败: " + err.Error())
			})
			return
		}
		if a.store != nil {
			if err := a.store.SaveBookSources(context.Background(), srcs); err != nil {
				a.post(func() {
					a.sourceImportLoading.Set(false)
					a.sourceImportMsg.Set("保存失败: " + err.Error())
				})
				return
			}
		}
		a.post(func() {
			a.sourceImportLoading.Set(false)
			a.ReloadAll()
			a.sourceImportURL.Set("")
			a.sourceImportText.Set("")
			a.sourceImportMsg.Set("")
			a.sourceImportOpen.Set(false)
			a.showToast(fmt.Sprintf("已导入 %d 个书源", len(srcs)))
		})
	}()
}

func (a *App) importBookSourceText(raw string) {
	if isImportURL(raw) {
		a.importBookSourceURL(raw)
		return
	}
	srcs, err := model.ParseBookSourcesJSON([]byte(raw))
	if err != nil {
		a.sourceImportMsg.Set(err.Error())
		return
	}
	if a.store != nil {
		if err := a.store.SaveBookSources(context.Background(), srcs); err != nil {
			a.sourceImportMsg.Set("保存失败: " + err.Error())
			return
		}
	}
	a.ReloadAll()
	a.sourceImportText.Set("")
	a.sourceImportMsg.Set("")
	a.sourceImportOpen.Set(false)
	a.showToast(fmt.Sprintf("已导入 %d 个书源", len(srcs)))
}
