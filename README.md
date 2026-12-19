# 阅读 MyGo (`legado-mygo`)

基于 [Luoyacheng/legado-E](https://github.com/Luoyacheng/legado-E) 与 [MyGo](https://mygo.run/zh/docs/mobile) 原生移动端 UI（`ui` + `ui/mobile`）重构的跨平台阅读应用（核心阅读闭环 MVP）。

## 核心功能

- **书架**：列表/网格布局切换、阅读进度显示、本地/网络标签、操作菜单与本地书籍导入
- **书源管理与规则引擎**：兼容 Legado `BookSource` JSON（单对象/数组、旧版字符串化规则），支持 CSS/Jsoup 简写、`@css:`、`@XPath:` / `//`、`@json:` / `$.`、`##pattern##rep` 正则、`@js:` / `<js>`（`goja` 含超时保护）、`&&`/`||`/`%%` 组合符、URL 模板与 UTF-8/GBK/GB18030/Big5 解码
- **搜索与发现**：多书源有界并发搜索、发现分类解析与浏览、详情与分页目录/正文加载、SQLite 正文缓存
- **阅读器**：滚动 / 分页（`mobile.PageView`）双模式、4 套阅读主题（日间/羊皮纸/护眼/夜间）、字号与行距调节、目录/书签/设置抽屉、实时替换净化与进度持久化
- **替换净化**：兼容 Legado `ReplaceRule` JSON 导入、正则/文本替换、作用域与排序控制
- **本地电子书**：TXT（自动编码检测 + `TxtTocRule` 智能分章 + 无标题分段回退）与纯 Go EPUB 解析

## 开发与构建

```bash
# 运行全部单元测试（含无头 UI 测试）
go test -v ./...

# 桌面端预览开发
go tool mygo dev

# 构建 Android arm64 APK / AAB（需要 Android SDK + NDK + JDK 17+）
go tool mygo build -platform android/arm64
```

## CI 自动构建与发布

推送 `v*` 标签或在 GitHub Actions 手动触发 **Release Android APK (arm64)** 工作流即可自动构建 `arm64-v8a` APK 并发布到 Releases。
