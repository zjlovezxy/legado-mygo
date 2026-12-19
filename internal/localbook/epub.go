package localbook

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"legado-mygo/internal/model"
)

type epubContainer struct {
	Rootfiles []struct {
		FullPath string `xml:"full-path,attr"`
	} `xml:"rootfiles>rootfile"`
}

type epubPackage struct {
	Metadata struct {
		Title       string `xml:"title"`
		Creator     string `xml:"creator"`
		Description string `xml:"description"`
	} `xml:"metadata"`
	Manifest []struct {
		ID         string `xml:"id,attr"`
		Href       string `xml:"href,attr"`
		MediaType  string `xml:"media-type,attr"`
		Properties string `xml:"properties,attr"`
	} `xml:"manifest>item"`
	Spine struct {
		TOC  string `xml:"toc,attr"`
		Refs []struct {
			IDRef string `xml:"idref,attr"`
		} `xml:"itemref"`
	} `xml:"spine"`
}

type epubNCX struct {
	NavPoints []epubNavPoint `xml:"navMap>navPoint"`
}

type epubNavPoint struct {
	Label   string         `xml:"navLabel>text"`
	Content struct{ Src string `xml:"src,attr"` } `xml:"content"`
	Child   []epubNavPoint `xml:"navPoint"`
}

func readZipFile(zr *zip.ReadCloser, name string) ([]byte, error) {
	cleaned := strings.TrimPrefix(path.Clean(name), "/")
	for _, f := range zr.File {
		if strings.TrimPrefix(path.Clean(f.Name), "/") == cleaned {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(rc)
		}
	}
	return nil, fmt.Errorf("EPUB 内未找到文件: %s", name)
}

func collectNCXTitles(points []epubNavPoint, opfDir, ncxDir string, titles map[string]string) {
	for _, np := range points {
		src := np.Content.Src
		if hashIdx := strings.IndexByte(src, '#'); hashIdx >= 0 {
			src = src[:hashIdx]
		}
		full := path.Clean(path.Join(ncxDir, src))
		rel := strings.TrimPrefix(full, "/")
		if label := strings.TrimSpace(np.Label); label != "" && titles[rel] == "" {
			titles[rel] = label
		}
		if len(np.Child) > 0 {
			collectNCXTitles(np.Child, opfDir, ncxDir, titles)
		}
	}
}

func parseNAVTitles(data []byte, navDir string, titles map[string]string) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(data)))
	if err != nil {
		return
	}
	doc.Find("nav a[href]").Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}
		if hashIdx := strings.IndexByte(href, '#'); hashIdx >= 0 {
			href = href[:hashIdx]
		}
		full := strings.TrimPrefix(path.Clean(path.Join(navDir, href)), "/")
		if label := strings.TrimSpace(s.Text()); label != "" && titles[full] == "" {
			titles[full] = label
		}
	})
}

// ImportEPUB parses a local EPUB archive into a Book and its BookChapter list
// using only the Go standard library (archive/zip, encoding/xml) plus goquery.
func ImportEPUB(filePath string) (model.Book, []model.BookChapter, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return model.Book{}, nil, err
	}
	zr, err := zip.OpenReader(absPath)
	if err != nil {
		return model.Book{}, nil, fmt.Errorf("打开 EPUB 失败: %w", err)
	}
	defer zr.Close()

	containerBytes, err := readZipFile(zr, "META-INF/container.xml")
	if err != nil {
		return model.Book{}, nil, err
	}
	var container epubContainer
	if err := xml.Unmarshal(containerBytes, &container); err != nil {
		return model.Book{}, nil, fmt.Errorf("解析 container.xml 失败: %w", err)
	}
	if len(container.Rootfiles) == 0 || container.Rootfiles[0].FullPath == "" {
		return model.Book{}, nil, fmt.Errorf("EPUB container.xml 缺少 rootfile")
	}

	opfPath := container.Rootfiles[0].FullPath
	opfDir := path.Dir(opfPath)
	if opfDir == "." {
		opfDir = ""
	}
	opfBytes, err := readZipFile(zr, opfPath)
	if err != nil {
		return model.Book{}, nil, err
	}
	var pkg epubPackage
	if err := xml.Unmarshal(opfBytes, &pkg); err != nil {
		return model.Book{}, nil, fmt.Errorf("解析 OPF 失败: %w", err)
	}

	manifest := make(map[string]string, len(pkg.Manifest))
	titles := make(map[string]string)
	var ncxPath, navPath string
	for _, item := range pkg.Manifest {
		full := strings.TrimPrefix(path.Clean(path.Join(opfDir, item.Href)), "/")
		manifest[item.ID] = full
		if item.ID == pkg.Spine.TOC || item.MediaType == "application/x-dtbncx+xml" {
			ncxPath = full
		}
		if strings.Contains(item.Properties, "nav") {
			navPath = full
		}
	}

	if ncxPath != "" {
		if ncxBytes, err := readZipFile(zr, ncxPath); err == nil {
			var ncx epubNCX
			if xml.Unmarshal(ncxBytes, &ncx) == nil {
				ncxDir := path.Dir(ncxPath)
				if ncxDir == "." {
					ncxDir = ""
				}
				collectNCXTitles(ncx.NavPoints, opfDir, ncxDir, titles)
			}
		}
	}
	if navPath != "" {
		if navBytes, err := readZipFile(zr, navPath); err == nil {
			navDir := path.Dir(navPath)
			if navDir == "." {
				navDir = ""
			}
			parseNAVTitles(navBytes, navDir, titles)
		}
	}

	chapters := make([]model.BookChapter, 0, len(pkg.Spine.Refs))
	for i, ref := range pkg.Spine.Refs {
		itemPath, ok := manifest[ref.IDRef]
		if !ok {
			continue
		}
		title := titles[itemPath]
		if title == "" {
			// Try extracting the first heading inside the XHTML file.
			if raw, err := readZipFile(zr, itemPath); err == nil {
				if doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(raw))); err == nil {
					if h := strings.TrimSpace(doc.Find("h1, h2, h3, title").First().Text()); h != "" {
						title = h
					}
				}
			}
		}
		if title == "" {
			title = fmt.Sprintf("第 %d 章", i+1)
		}
		chapters = append(chapters, model.BookChapter{
			URL:     itemPath,
			Title:   title,
			BookURL: absPath,
			Index:   len(chapters),
		})
	}

	bookName := strings.TrimSpace(pkg.Metadata.Title)
	if bookName == "" {
		bookName = strings.TrimSuffix(filepath.Base(absPath), filepath.Ext(absPath))
	}
	author := strings.TrimSpace(pkg.Metadata.Creator)
	if author == "" {
		author = "未知作者"
	}

	book := model.Book{
		BookURL:         absPath,
		TocURL:          opfPath,
		Origin:          "local_epub",
		OriginName:      "本地 EPUB",
		Name:            bookName,
		Author:          author,
		Intro:           strings.TrimSpace(pkg.Metadata.Description),
		Charset:         "utf-8",
		Type:            model.BookTypeText,
		TotalChapterNum: len(chapters),
		IsLocal:         true,
		LocalFormat:     "epub",
	}
	if len(chapters) > 0 {
		book.LatestChapterTitle = chapters[len(chapters)-1].Title
		book.DurChapterTitle = chapters[0].Title
	}
	return book, chapters, nil
}

// ReadEPUBChapter extracts clean readable paragraphs from an EPUB spine item.
func ReadEPUBChapter(filePath string, ch model.BookChapter) (string, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return "", fmt.Errorf("打开 EPUB 失败: %w", err)
	}
	defer zr.Close()

	raw, err := readZipFile(zr, ch.URL)
	if err != nil {
		return "", err
	}
	return ExtractHTMLText(string(raw)), nil
}

// ExtractHTMLText converts XHTML/HTML chapter content into clean paragraph lines.
func ExtractHTMLText(htmlContent string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return strings.TrimSpace(htmlContent)
	}
	doc.Find("script, style, head").Remove()
	var paragraphs []string
	body := doc.Find("body")
	if body.Length() == 0 {
		body = doc.Selection
	}
	body.Find("p, div, h1, h2, h3, h4, li, blockquote").Each(func(_ int, s *goquery.Selection) {
		if s.Find("p, div, h1, h2, h3, h4, li, blockquote").Length() > 0 {
			return
		}
		text := cleanWhitespace(s.Text())
		if text != "" {
			paragraphs = append(paragraphs, text)
		}
	})
	if len(paragraphs) == 0 {
		for _, line := range strings.Split(normalizeNewlines(body.Text()), "\n") {
			if t := cleanWhitespace(line); t != "" {
				paragraphs = append(paragraphs, t)
			}
		}
	}
	return strings.Join(paragraphs, "\n")
}

func cleanWhitespace(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\u3000", " ")
	return strings.TrimSpace(s)
}
