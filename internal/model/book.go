package model

// BookType matches Legado book type flags.
const (
	BookTypeText  = 0
	BookTypeAudio = 1
	BookTypeImage = 2
	BookTypeFile  = 3
	BookTypeVideo = 4
)

// Book represents a book entry on the bookshelf or from search/explore results.
// JSON tags are kept compatible with Legado / legado-E.
type Book struct {
	BookURL            string `json:"bookUrl"`
	TocURL             string `json:"tocUrl"`
	Origin             string `json:"origin"`
	OriginName         string `json:"originName"`
	Name               string `json:"name"`
	Author             string `json:"author"`
	Kind               string `json:"kind,omitempty"`
	CoverURL           string `json:"coverUrl,omitempty"`
	Intro              string `json:"intro,omitempty"`
	Charset            string `json:"charset,omitempty"`
	Type               int    `json:"type"`
	Group              int64  `json:"group,omitempty"`
	LatestChapterTitle string `json:"latestChapterTitle,omitempty"`
	LatestChapterTime  int64  `json:"latestChapterTime,omitempty"`
	TotalChapterNum    int    `json:"totalChapterNum"`
	DurChapterTitle    string `json:"durChapterTitle,omitempty"`
	DurChapterIndex    int    `json:"durChapterIndex"`
	DurChapterPos      int    `json:"durChapterPos"`
	DurChapterTime     int64  `json:"durChapterTime,omitempty"`
	WordCount          string `json:"wordCount,omitempty"`
	Order              int    `json:"order"`
	IsLocal            bool   `json:"isLocal"`
	LocalFormat        string `json:"localFormat,omitempty"` // "txt" or "epub"
	Variable           string `json:"variable,omitempty"`
}

// BookChapter represents a single chapter in a book's table of contents.
type BookChapter struct {
	URL             string `json:"url"`
	Title           string `json:"title"`
	IsVolume        bool   `json:"isVolume,omitempty"`
	BaseURL         string `json:"baseUrl,omitempty"`
	BookURL         string `json:"bookUrl"`
	Index           int    `json:"index"`
	IsVip           bool   `json:"isVip,omitempty"`
	IsPay           bool   `json:"isPay,omitempty"`
	Tag             string `json:"tag,omitempty"`
	WordCount       string `json:"wordCount,omitempty"`
	Start           int64  `json:"start,omitempty"`
	End             int64  `json:"end,omitempty"`
	StartFragmentID string `json:"startFragmentId,omitempty"`
	EndFragmentID   string `json:"endFragmentId,omitempty"`
	Variable        string `json:"variable,omitempty"`
}

// Bookmark represents a saved reading position inside a book.
type Bookmark struct {
	Time         int64  `json:"time"`
	BookName     string `json:"bookName"`
	BookAuthor   string `json:"bookAuthor"`
	BookURL      string `json:"bookUrl"`
	ChapterIndex int    `json:"chapterIndex"`
	ChapterPos   int    `json:"chapterPos"`
	ChapterName  string `json:"chapterName"`
	BookText     string `json:"bookText"`
	Content      string `json:"content,omitempty"`
}

// DisplayAuthor returns a trimmed author string or a fallback label.
func (b Book) DisplayAuthor() string {
	if b.Author == "" {
		return "未知作者"
	}
	return b.Author
}

// DisplayProgress returns a human-readable progress string.
func (b Book) DisplayProgress() string {
	if b.TotalChapterNum <= 0 {
		if b.DurChapterTitle != "" {
			return b.DurChapterTitle
		}
		return "未开始阅读"
	}
	cur := b.DurChapterIndex + 1
	if cur > b.TotalChapterNum {
		cur = b.TotalChapterNum
	}
	if b.DurChapterTitle != "" {
		return b.DurChapterTitle
	}
	return "未开始阅读"
}
