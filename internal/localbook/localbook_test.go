package localbook

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestImportTXT_UTF8(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "测试小说.txt")
	content := "这是开头的楔子内容。\n\n第一章 初入江湖\n少年背着长剑走出山村。\n第二章 风雨欲来\n客栈里人声鼎沸。\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	book, chapters, err := ImportTXT(path, nil)
	if err != nil {
		t.Fatalf("ImportTXT failed: %v", err)
	}
	if book.Name != "测试小说" || !book.IsLocal || book.LocalFormat != "txt" {
		t.Errorf("unexpected book: %+v", book)
	}
	if len(chapters) != 3 {
		t.Fatalf("got %d chapters, want 3: %+v", len(chapters), chapters)
	}
	if chapters[0].Title != "序言" || chapters[1].Title != "第一章 初入江湖" {
		t.Errorf("unexpected chapter titles: %q, %q", chapters[0].Title, chapters[1].Title)
	}
	body, err := ReadTXTChapter(path, book.Charset, chapters[1])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "少年背着长剑走出山村") {
		t.Errorf("unexpected chapter body: %q", body)
	}
}

func TestImportTXT_GBK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gbk_book.txt")
	utf8Text := "第一章 开始\n你好，世界！\n第二章 结束\n再见，江湖！\n"
	gbkBytes, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(utf8Text))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, gbkBytes, 0644); err != nil {
		t.Fatal(err)
	}
	book, chapters, err := ImportTXT(path, nil)
	if err != nil {
		t.Fatalf("ImportTXT GBK failed: %v", err)
	}
	if book.Charset != "gb18030" {
		t.Errorf("got charset %q, want gb18030", book.Charset)
	}
	if len(chapters) != 2 {
		t.Fatalf("got %d chapters, want 2", len(chapters))
	}
	body, err := ReadTXTChapter(path, book.Charset, chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "你好，世界") {
		t.Errorf("unexpected GBK decoded body: %q", body)
	}
}

func TestImportTXT_FallbackChunking(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plain.txt")
	content := strings.Repeat("这是一段没有章节标题的正文内容。\n", 300)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	_, chapters, err := ImportTXT(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) < 2 {
		t.Fatalf("expected fallback chunking into >=2 chapters, got %d", len(chapters))
	}
}

func TestImportEPUB(t *testing.T) {
	dir := t.TempDir()
	epubPath := filepath.Join(dir, "sample.epub")

	f, err := os.Create(epubPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	addFile := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	addFile("META-INF/container.xml", `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`)
	addFile("OEBPS/content.opf", `<?xml version="1.0" encoding="utf-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="2.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>星海漫游</dc:title>
    <dc:creator>林远</dc:creator>
    <dc:description>一部关于星辰的短篇集</dc:description>
  </metadata>
  <manifest>
    <item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
    <item id="ch1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
    <item id="ch2" href="ch2.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine toc="ncx">
    <itemref idref="ch1"/>
    <itemref idref="ch2"/>
  </spine>
</package>`)
	addFile("OEBPS/toc.ncx", `<?xml version="1.0" encoding="utf-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1">
  <navMap>
    <navPoint id="n1"><navLabel><text>启航</text></navLabel><content src="ch1.xhtml"/></navPoint>
    <navPoint id="n2"><navLabel><text>抵达</text></navLabel><content src="ch2.xhtml"/></navPoint>
  </navMap>
</ncx>`)
	addFile("OEBPS/ch1.xhtml", `<html><body><h1>启航</h1><p>飞船离开近地轨道。</p><p>引擎发出低沉嗡鸣。</p></body></html>`)
	addFile("OEBPS/ch2.xhtml", `<html><body><h1>抵达</h1><p>远方的蓝色行星映入眼帘。</p></body></html>`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	book, chapters, err := ImportEPUB(epubPath)
	if err != nil {
		t.Fatalf("ImportEPUB failed: %v", err)
	}
	if book.Name != "星海漫游" || book.Author != "林远" || book.LocalFormat != "epub" {
		t.Errorf("unexpected book: %+v", book)
	}
	if len(chapters) != 2 || chapters[0].Title != "启航" || chapters[1].Title != "抵达" {
		t.Fatalf("unexpected chapters: %+v", chapters)
	}
	body, err := ReadEPUBChapter(epubPath, chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "飞船离开近地轨道") || !strings.Contains(body, "引擎发出低沉嗡鸣") {
		t.Errorf("unexpected chapter body: %q", body)
	}
}
