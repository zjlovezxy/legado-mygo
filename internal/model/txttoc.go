package model

// TxtTocRule defines a regex pattern for splitting local TXT books into chapters.
type TxtTocRule struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Rule         string `json:"rule"`
	Replacement  string `json:"replacement,omitempty"`
	Example      string `json:"example,omitempty"`
	SerialNumber int    `json:"serialNumber"`
	Enable       bool   `json:"enable"`
}

// DefaultTxtTocRules returns commonly used Chinese and English TXT chapter heading rules.
func DefaultTxtTocRules() []TxtTocRule {
	return []TxtTocRule{
		{
			ID:           1,
			Name:         "目录(第X章/回/节/卷)",
			Rule:         `^[ \t　]*第[0-9一二三四五六七八九十百千万零〇两]+[章节回卷集部篇][^\r\n]{0,40}$`,
			Example:      "第一章 开始",
			SerialNumber: 1,
			Enable:       true,
		},
		{
			ID:           2,
			Name:         "Chapter N",
			Rule:         `^[ \t　]*(?i)chapter[ \t]+[0-9ivxlcdm]+[^\r\n]{0,40}$`,
			Example:      "Chapter 1 Beginning",
			SerialNumber: 2,
			Enable:       true,
		},
		{
			ID:           3,
			Name:         "数字序号标题",
			Rule:         `^[ \t　]*[0-9]{1,5}[\.、．:：][ \t]*[^\r\n]{1,35}$`,
			Example:      "1. 序幕",
			SerialNumber: 3,
			Enable:       true,
		},
		{
			ID:           4,
			Name:         "卷/正文/番外/序章",
			Rule:         `^[ \t　]*(?:序章|序言|楔子|引子|正文|终章|尾声|后记|番外)[^\r\n]{0,30}$`,
			Example:      "楔子 风起",
			SerialNumber: 4,
			Enable:       true,
		},
	}
}
