package model

// ReaderTheme defines built-in reading color themes.
type ReaderTheme string

const (
	ThemeDay     ReaderTheme = "day"
	ThemeSepia   ReaderTheme = "sepia"
	ThemeEyeCare ReaderTheme = "eyecare"
	ThemeDark    ReaderTheme = "dark"
)

// AllReaderThemes returns themes in display order.
func AllReaderThemes() []ReaderTheme {
	return []ReaderTheme{ThemeDay, ThemeSepia, ThemeEyeCare, ThemeDark}
}

// Label returns the Chinese display label for a reader theme.
func (t ReaderTheme) Label() string {
	switch t {
	case ThemeSepia:
		return "羊皮纸"
	case ThemeEyeCare:
		return "护眼"
	case ThemeDark:
		return "夜间"
	default:
		return "日间"
	}
}

// PageMode defines scrolling vs paged reading mode.
type PageMode string

const (
	PageModeScroll PageMode = "scroll"
	PageModePaged  PageMode = "paged"
)

// ReaderConfig stores user-customizable reader typography and theme preferences.
type ReaderConfig struct {
	Theme          ReaderTheme `json:"theme"`
	PageMode       PageMode    `json:"pageMode"`
	FontSize       float32     `json:"fontSize"`
	LineHeight     float32     `json:"lineHeight"` // multiplier, e.g. 1.7
	MarginH        float32     `json:"marginH"`
	MarginV        float32     `json:"marginV"`
	ParagraphGap   float32     `json:"paragraphGap"`
	ReplaceEnabled bool        `json:"replaceEnabled"`
}

// DefaultReaderConfig returns balanced mobile reading defaults.
func DefaultReaderConfig() ReaderConfig {
	return ReaderConfig{
		Theme:          ThemeSepia,
		PageMode:       PageModeScroll,
		FontSize:       18,
		LineHeight:     1.75,
		MarginH:        20,
		MarginV:        18,
		ParagraphGap:   14,
		ReplaceEnabled: true,
	}
}

// ShelfLayout defines bookshelf display mode.
type ShelfLayout string

const (
	ShelfLayoutList ShelfLayout = "list"
	ShelfLayoutGrid ShelfLayout = "grid"
)

// AppSettings stores global app UI preferences.
type AppSettings struct {
	DarkMode    bool        `json:"darkMode"`
	ShelfLayout ShelfLayout `json:"shelfLayout"`
}

// DefaultAppSettings returns initial application preferences.
func DefaultAppSettings() AppSettings {
	return AppSettings{
		DarkMode:    false,
		ShelfLayout: ShelfLayoutList,
	}
}
