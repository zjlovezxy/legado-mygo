package uiapp

import (
	"context"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"legado-mygo/internal/model"
)

func (a *App) mineView() {
	dark := ui.NewSignal(a.appSettings.Peek().DarkMode)
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{Title: "我的"})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8, 0, 28, 0), s.Gap(16)).Children(func() {
				mobile.Section("内容与净化", func() {
					mobile.ListRow(mobile.RowOptions{
						Title:      "网络导入书源",
						Subtitle:   "输入书源订阅链接或 legado:// 导入链接",
						Disclosure: true,
					}).OnClick(func() {
						a.sourceImportMsg.Set("")
						a.tab.Set(2)
						a.sourceImportOpen.Set(true)
					})

					mobile.ListRow(mobile.RowOptions{
						Title:      "导入本地书籍",
						Subtitle:   "支持 TXT（自动识别编码/分章）与 EPUB",
						Disclosure: true,
					}).OnClick(func() { a.PickAndImportLocalFile() })

					mobile.ListRow(mobile.RowOptions{
						Title:      "替换净化规则",
						Subtitle:   "管理正文与标题的正则/文本替换规则",
						Disclosure: true,
						Trailing: func() {
							ui.Text(func() string {
								return fmt.Sprintf("%d 条", len(a.replaceRules.Get()))
							}).Style(mutedStyle)
						},
					}).OnClick(func() { a.screen.Set(screenReplaceRules) })

					mobile.ListRow(mobile.RowOptions{
						Title:    "清理章节缓存",
						Subtitle: "释放已缓存的网络小说正文",
					}).OnClick(func() {
						if a.store != nil {
							_ = a.store.ClearChapterCache(context.Background(), "")
						}
						a.showToast("已清理章节缓存")
					})
				})

				mobile.Section("外观与阅读", func() {
					mobile.ListRow(mobile.RowOptions{
						Title: "深色模式",
						Trailing: func() {
							mobile.Switch(dark, "深色模式").OnClick(func() {
								cfg := a.appSettings.Peek()
								cfg.DarkMode = dark.Peek()
								a.appSettings.Set(cfg)
								if a.store != nil {
									_ = a.store.SaveAppSettings(context.Background(), cfg)
								}
							})
						},
					})
				})

				mobile.Section("关于", func() {
					mobile.ListRow(mobile.RowOptions{
						Title:    "阅读 MyGo",
						Subtitle: "基于 legado-E 与 MyGo Native UI 重构 · v0.1.0",
					})
					mobile.ListRow(mobile.RowOptions{
						Title:    "深度链接协议",
						Subtitle: "legado://import/bookSource?src=...",
					})
				})
			})
		})
	})
}

func (a *App) replaceRulesView() {
	ui.Column().Style(fillStyle).Children(func() {
		mobile.TopBar(mobile.TopBarOptions{
			Title: "替换净化",
			Leading: func() {
				ui.Button("返回").OnClick(func() { a.screen.Set(screenTabs) })
			},
			Trailing: func() {
				ui.Row().Style(s.PaddingRight(8)).Children(func() {
					ui.Button("导入").OnClick(func() {
						a.replaceMsg.Set("")
						a.replaceImportOpen.Set(true)
					})
				})
			},
		})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14, 28, 14), s.Gap(12)).Children(func() {
				// Quick add card
				ui.Column().Style(cardStyle, s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Text("新增替换规则").Style(titleStyle)
					ui.TextInput(a.replaceAddName).Placeholder("规则名称（可选）").Style(s.Width(s.Fill))
					ui.TextInput(a.replaceAddPat).Placeholder("匹配内容 / 正则表达式").Style(s.Width(s.Fill))
					ui.TextInput(a.replaceAddRep).Placeholder("替换为（留空表示删除）").Style(s.Width(s.Fill))
					ui.PrimaryButton("添加规则").Style(s.Width(s.Fill)).OnClick(func() {
						pat := strings.TrimSpace(a.replaceAddPat.Peek())
						if pat == "" {
							a.replaceMsg.Set("请输入匹配内容")
							return
						}
						name := strings.TrimSpace(a.replaceAddName.Peek())
						if name == "" {
							name = pat
						}
						rule := model.ReplaceRule{
							ID:                 time.Now().UnixMilli(),
							Name:               name,
							Pattern:            pat,
							Replacement:        a.replaceAddRep.Peek(),
							ScopeContent:       true,
							IsEnabled:          true,
							IsRegex:            true,
							TimeoutMillisecond: 3000,
						}
						if a.store != nil {
							_ = a.store.SaveReplaceRules(context.Background(), []model.ReplaceRule{rule})
						}
						a.replaceAddName.Set("")
						a.replaceAddPat.Set("")
						a.replaceAddRep.Set("")
						a.ReloadAll()
						a.showToast("已添加规则: " + name)
					})
				})

				ui.Text(a.replaceMsg).Style(mutedStyle)

				ui.Dynamic(func() {
					rules := a.replaceRules.Get()
					if len(rules) == 0 {
						ui.Text("暂无替换规则，可在上方新增或点击右上角批量导入 JSON。").Style(mutedStyle, s.Padding(20, 4))
						return
					}
					ui.Column().Style(s.Gap(8)).Children(func() {
						for _, rr := range rules {
							rule := rr
							on := ui.NewSignal(rule.IsEnabled)
							ui.Row().Style(cardStyle, s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
								ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
									ui.Text(rule.DisplayNameGroup()).Style(titleStyle, s.MaxLines(1))
									ui.Text(fmt.Sprintf("%s  →  %q", rule.Pattern, rule.Replacement)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
								})
								mobile.Switch(on, rule.Name).OnClick(func() {
									next := !rule.IsEnabled
									on.Set(next)
									if a.store != nil {
										_ = a.store.SetReplaceRuleEnabled(context.Background(), rule.ID, next)
									}
									a.ReloadAll()
								})
								ui.Button("删").OnClick(func() {
									if a.store != nil {
										_ = a.store.DeleteReplaceRule(context.Background(), rule.ID)
									}
									a.ReloadAll()
									a.showToast("已删除规则: " + rule.Name)
								})
							})
						}
					})
				})
			})
		})
	})

	mobile.Sheet(a.replaceImportOpen, mobile.SheetOptions{Detents: []float32{0.65}, Label: "导入替换规则"}, func() {
		ui.Column().Style(fillStyle, s.Padding(12, 16, 24, 16), s.Gap(10)).Children(func() {
			ui.Text("导入替换规则 JSON").Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.TextArea(a.replaceImportText).Placeholder("在此粘贴 Legado 替换规则 JSON...").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(160))
			ui.Text(a.replaceMsg).Style(mutedStyle)
			ui.PrimaryButton("确认导入").Style(s.Width(s.Fill)).OnClick(func() {
				rules, err := model.ParseReplaceRulesJSON([]byte(a.replaceImportText.Peek()))
				if err != nil {
					a.replaceMsg.Set(err.Error())
					return
				}
				if a.store != nil {
					_ = a.store.SaveReplaceRules(context.Background(), rules)
				}
				a.ReloadAll()
				a.replaceImportText.Set("")
				a.replaceImportOpen.Set(false)
				a.showToast(fmt.Sprintf("已导入 %d 条替换规则", len(rules)))
			})
		})
	})
}
