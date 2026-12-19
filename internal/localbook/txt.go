package localbook

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"legado-mygo/internal/model"
)

const defaultChunkChars = 4000

// DetectAndDecode decodes raw text bytes into UTF-8 and returns the detected charset name.
func DetectAndDecode(data []byte) (string, string) {
	if len(data) == 0 {
		return "", "utf-8"
	}
	// UTF-8 BOM
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		return string(data[3:]), "utf-8"
	}
	// UTF-16LE BOM
	if bytes.HasPrefix(data, []byte{0xFF, 0xFE}) {
		return decodeUTF16(data[2:], true), "utf-16le"
	}
	// UTF-16BE BOM
	if bytes.HasPrefix(data, []byte{0xFE, 0xFF}) {
		return decodeUTF16(data[2:], false), "utf-16be"
	}
	if utf8.Valid(data) {
		return string(data), "utf-8"
	}
	// Fallback to GB18030 (superset of GBK/GB2312).
	decoded, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), data)
	if err == nil {
		return string(decoded), "gb18030"
	}
	return string(bytes.ToValidUTF8(data, []byte(""))), "utf-8"
}

func decodeUTF16(b []byte, littleEndian bool) string {
	n := len(b) / 2
	u16 := make([]uint16, n)
	for i := range n {
		if littleEndian {
			u16[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		} else {
			u16[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		}
	}
	return string(utf16.Decode(u16))
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}

func localBookID(prefix, absPath string) string {
	sum := sha1.Sum([]byte(absPath))
	return prefix + "://" + hex.EncodeToString(sum[:8]) + "/" + filepath.Base(absPath)
}

// ImportTXT parses a local TXT file into a Book and its BookChapter list using
// the provided TxtTocRules. If no rule matches headings cleanly, it falls back
// to fixed-size chunking.
func ImportTXT(filePath string, rules []model.TxtTocRule) (model.Book, []model.BookChapter, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return model.Book{}, nil, err
	}
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return model.Book{}, nil, fmt.Errorf("读取 TXT 文件失败: %w", err)
	}
	text, charset := DetectAndDecode(raw)
	text = normalizeNewlines(text)

	if len(rules) == 0 {
		rules = model.DefaultTxtTocRules()
	}

	bookName := strings.TrimSuffix(filepath.Base(absPath), filepath.Ext(absPath))
	bookURL := absPath

	chapters := splitTXTChapters(bookURL, text, rules)
	book := model.Book{
		BookURL:         bookURL,
		TocURL:          bookURL,
		Origin:          "local_txt",
		OriginName:      "本地 TXT",
		Name:            bookName,
		Author:          "本地导入",
		Charset:         charset,
		Type:            model.BookTypeText,
		TotalChapterNum: len(chapters),
		WordCount:       fmt.Sprintf("%d字", utf8.RuneCountInString(text)),
		IsLocal:         true,
		LocalFormat:     "txt",
	}
	if len(chapters) > 0 {
		book.LatestChapterTitle = chapters[len(chapters)-1].Title
		book.DurChapterTitle = chapters[0].Title
	}
	return book, chapters, nil
}

// ReadTXTChapter reads and decodes the slice of text belonging to chapter ch.
func ReadTXTChapter(filePath, charset string, ch model.BookChapter) (string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("读取 TXT 章节失败: %w", err)
	}
	text, _ := DetectAndDecode(raw)
	text = normalizeNewlines(text)

	total := int64(len(text))
	start := ch.Start
	end := ch.End
	if start < 0 {
		start = 0
	}
	if start > total {
		start = total
	}
	if end <= 0 || end > total {
		end = total
	}
	if end < start {
		end = start
	}
	return strings.TrimSpace(text[start:end]), nil
}

type headingMatch struct {
	start int
	end   int
	title string
}

func splitTXTChapters(bookURL, text string, rules []model.TxtTocRule) []model.BookChapter {
	var best []headingMatch
	for _, r := range rules {
		if !r.Enable || strings.TrimSpace(r.Rule) == "" {
			continue
		}
		pattern := r.Rule
		if !strings.HasPrefix(pattern, "(?m)") {
			pattern = "(?m)" + pattern
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		locs := re.FindAllStringIndex(text, -1)
		if len(locs) < 2 {
			continue
		}
		var repRe *regexp.Regexp
		if r.Replacement != "" {
			repRe = re
		}
		matches := make([]headingMatch, 0, len(locs))
		for _, loc := range locs {
			title := strings.TrimSpace(text[loc[0]:loc[1]])
			if title == "" {
				continue
			}
			if repRe != nil {
				title = strings.TrimSpace(repRe.ReplaceAllString(title, r.Replacement))
			}
			matches = append(matches, headingMatch{start: loc[0], end: loc[1], title: title})
		}
		if len(matches) > len(best) {
			best = matches
		}
	}

	if len(best) >= 2 {
		chapters := make([]model.BookChapter, 0, len(best)+1)
		idx := 0
		if best[0].start > 0 && strings.TrimSpace(text[:best[0].start]) != "" {
			chapters = append(chapters, model.BookChapter{
				URL:     fmt.Sprintf("%s#%d", bookURL, idx),
				Title:   "序言",
				BookURL: bookURL,
				Index:   idx,
				Start:   0,
				End:     int64(best[0].start),
			})
			idx++
		}
		for i, m := range best {
			bodyEnd := int64(len(text))
			if i+1 < len(best) {
				bodyEnd = int64(best[i+1].start)
			}
			// Skip the heading line itself inside the body if followed by text.
			bodyStart := int64(m.end)
			if bodyStart > bodyEnd {
				bodyStart = int64(m.start)
			}
			chapters = append(chapters, model.BookChapter{
				URL:     fmt.Sprintf("%s#%d", bookURL, idx),
				Title:   m.title,
				BookURL: bookURL,
				Index:   idx,
				Start:   bodyStart,
				End:     bodyEnd,
			})
			idx++
		}
		return chapters
	}

	// Fallback: split by approximate rune chunks at newline boundaries.
	return splitTXTByChunks(bookURL, text, defaultChunkChars)
}

func splitTXTByChunks(bookURL, text string, chunkRunes int) []model.BookChapter {
	if len(text) == 0 {
		return nil
	}
	var chapters []model.BookChapter
	total := len(text)
	pos := 0
	idx := 0
	for pos < total {
		runes := 0
		end := pos
		for end < total && runes < chunkRunes {
			_, size := utf8.DecodeRuneInString(text[end:])
			end += size
			runes++
		}
		if end < total {
			if nl := strings.IndexByte(text[end:], '\n'); nl >= 0 && nl < 400 {
				end += nl + 1
			}
		}
		chapters = append(chapters, model.BookChapter{
			URL:     fmt.Sprintf("%s#%d", bookURL, idx),
			Title:   fmt.Sprintf("第 %d 节", idx+1),
			BookURL: bookURL,
			Index:   idx,
			Start:   int64(pos),
			End:     int64(end),
		})
		pos = end
		idx++
	}
	return chapters
}
