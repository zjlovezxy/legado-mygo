package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"legado-mygo/internal/model"
)

// ErrNotFound is returned when a requested entity does not exist in SQLite.
var ErrNotFound = errors.New("store: not found")

// Store wraps MyGo's zero-cgo SQLite plugin database with typed CRUD operations.
type Store struct {
	db *sqlite.DB
}

// Open opens (or creates) the SQLite database at dbPath (or ":memory:") and
// runs schema migrations.
func Open(ctx context.Context, dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("创建数据目录失败: %w", err)
		}
	}
	db, err := sqlite.Open(ctx, dbPath, sqlite.OpenOptions{})
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	stmts := []sqlite.Statement{
		{SQL: `CREATE TABLE IF NOT EXISTS books (
			book_url TEXT PRIMARY KEY,
			toc_url TEXT NOT NULL DEFAULT '',
			origin TEXT NOT NULL DEFAULT '',
			origin_name TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			author TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			intro TEXT NOT NULL DEFAULT '',
			charset TEXT NOT NULL DEFAULT '',
			book_type INTEGER NOT NULL DEFAULT 0,
			book_group INTEGER NOT NULL DEFAULT 0,
			latest_chapter_title TEXT NOT NULL DEFAULT '',
			latest_chapter_time INTEGER NOT NULL DEFAULT 0,
			total_chapter_num INTEGER NOT NULL DEFAULT 0,
			dur_chapter_title TEXT NOT NULL DEFAULT '',
			dur_chapter_index INTEGER NOT NULL DEFAULT 0,
			dur_chapter_pos INTEGER NOT NULL DEFAULT 0,
			dur_chapter_time INTEGER NOT NULL DEFAULT 0,
			word_count TEXT NOT NULL DEFAULT '',
			sort_order INTEGER NOT NULL DEFAULT 0,
			is_local INTEGER NOT NULL DEFAULT 0,
			local_format TEXT NOT NULL DEFAULT '',
			variable TEXT NOT NULL DEFAULT ''
		)`},
		{SQL: `CREATE TABLE IF NOT EXISTS chapters (
			book_url TEXT NOT NULL,
			chapter_index INTEGER NOT NULL,
			url TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			is_volume INTEGER NOT NULL DEFAULT 0,
			base_url TEXT NOT NULL DEFAULT '',
			is_vip INTEGER NOT NULL DEFAULT 0,
			is_pay INTEGER NOT NULL DEFAULT 0,
			tag TEXT NOT NULL DEFAULT '',
			word_count TEXT NOT NULL DEFAULT '',
			start_pos INTEGER NOT NULL DEFAULT 0,
			end_pos INTEGER NOT NULL DEFAULT 0,
			start_fragment_id TEXT NOT NULL DEFAULT '',
			end_fragment_id TEXT NOT NULL DEFAULT '',
			variable TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (book_url, chapter_index),
			FOREIGN KEY (book_url) REFERENCES books(book_url) ON DELETE CASCADE
		)`},
		{SQL: `CREATE TABLE IF NOT EXISTS chapter_cache (
			book_url TEXT NOT NULL,
			chapter_index INTEGER NOT NULL,
			content TEXT NOT NULL,
			updated_at INTEGER NOT NULL,
			PRIMARY KEY (book_url, chapter_index),
			FOREIGN KEY (book_url) REFERENCES books(book_url) ON DELETE CASCADE
		)`},
		{SQL: `CREATE TABLE IF NOT EXISTS book_sources (
			book_source_url TEXT PRIMARY KEY,
			book_source_name TEXT NOT NULL DEFAULT '',
			book_source_group TEXT NOT NULL DEFAULT '',
			book_source_type INTEGER NOT NULL DEFAULT 0,
			custom_order INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 1,
			enabled_explore INTEGER NOT NULL DEFAULT 1,
			raw_json TEXT NOT NULL,
			last_update_time INTEGER NOT NULL DEFAULT 0
		)`},
		{SQL: `CREATE TABLE IF NOT EXISTS replace_rules (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			rule_group TEXT NOT NULL DEFAULT '',
			pattern TEXT NOT NULL,
			replacement TEXT NOT NULL DEFAULT '',
			scope TEXT NOT NULL DEFAULT '',
			scope_title INTEGER NOT NULL DEFAULT 0,
			scope_content INTEGER NOT NULL DEFAULT 1,
			exclude_scope TEXT NOT NULL DEFAULT '',
			is_enabled INTEGER NOT NULL DEFAULT 1,
			is_regex INTEGER NOT NULL DEFAULT 1,
			timeout_ms INTEGER NOT NULL DEFAULT 3000,
			sort_order INTEGER NOT NULL DEFAULT 0
		)`},
		{SQL: `CREATE TABLE IF NOT EXISTS bookmarks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time INTEGER NOT NULL,
			book_url TEXT NOT NULL,
			book_name TEXT NOT NULL DEFAULT '',
			book_author TEXT NOT NULL DEFAULT '',
			chapter_index INTEGER NOT NULL,
			chapter_pos INTEGER NOT NULL DEFAULT 0,
			chapter_name TEXT NOT NULL DEFAULT '',
			book_text TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			FOREIGN KEY (book_url) REFERENCES books(book_url) ON DELETE CASCADE
		)`},
		{SQL: `CREATE TABLE IF NOT EXISTS kv_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`},
	}
	_, err := s.db.Transaction(ctx, stmts)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}
	return nil
}

// --- Books ---

func (s *Store) SaveBook(ctx context.Context, b model.Book) error {
	_, err := s.db.Execute(ctx, `INSERT INTO books (
		book_url, toc_url, origin, origin_name, name, author, kind, cover_url, intro,
		charset, book_type, book_group, latest_chapter_title, latest_chapter_time,
		total_chapter_num, dur_chapter_title, dur_chapter_index, dur_chapter_pos,
		dur_chapter_time, word_count, sort_order, is_local, local_format, variable
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	ON CONFLICT(book_url) DO UPDATE SET
		toc_url=excluded.toc_url,
		origin=excluded.origin,
		origin_name=excluded.origin_name,
		name=excluded.name,
		author=excluded.author,
		kind=excluded.kind,
		cover_url=excluded.cover_url,
		intro=excluded.intro,
		charset=excluded.charset,
		book_type=excluded.book_type,
		book_group=excluded.book_group,
		latest_chapter_title=excluded.latest_chapter_title,
		latest_chapter_time=excluded.latest_chapter_time,
		total_chapter_num=excluded.total_chapter_num,
		dur_chapter_title=excluded.dur_chapter_title,
		dur_chapter_index=excluded.dur_chapter_index,
		dur_chapter_pos=excluded.dur_chapter_pos,
		dur_chapter_time=excluded.dur_chapter_time,
		word_count=excluded.word_count,
		sort_order=excluded.sort_order,
		is_local=excluded.is_local,
		local_format=excluded.local_format,
		variable=excluded.variable`,
		b.BookURL, b.TocURL, b.Origin, b.OriginName, b.Name, b.Author, b.Kind, b.CoverURL, b.Intro,
		b.Charset, b.Type, b.Group, b.LatestChapterTitle, b.LatestChapterTime,
		b.TotalChapterNum, b.DurChapterTitle, b.DurChapterIndex, b.DurChapterPos,
		b.DurChapterTime, b.WordCount, b.Order, boolToInt(b.IsLocal), b.LocalFormat, b.Variable,
	)
	return err
}

func (s *Store) GetBook(ctx context.Context, bookURL string) (model.Book, error) {
	rows, err := s.db.Query(ctx, `SELECT
		book_url, toc_url, origin, origin_name, name, author, kind, cover_url, intro,
		charset, book_type, book_group, latest_chapter_title, latest_chapter_time,
		total_chapter_num, dur_chapter_title, dur_chapter_index, dur_chapter_pos,
		dur_chapter_time, word_count, sort_order, is_local, local_format, variable
	FROM books WHERE book_url = ?`, bookURL)
	if err != nil {
		return model.Book{}, err
	}
	if len(rows.Values) == 0 {
		return model.Book{}, ErrNotFound
	}
	return scanBook(rows.Values[0]), nil
}

func (s *Store) ListBooks(ctx context.Context) ([]model.Book, error) {
	rows, err := s.db.Query(ctx, `SELECT
		book_url, toc_url, origin, origin_name, name, author, kind, cover_url, intro,
		charset, book_type, book_group, latest_chapter_title, latest_chapter_time,
		total_chapter_num, dur_chapter_title, dur_chapter_index, dur_chapter_pos,
		dur_chapter_time, word_count, sort_order, is_local, local_format, variable
	FROM books ORDER BY dur_chapter_time DESC, sort_order ASC, name ASC`)
	if err != nil {
		return nil, err
	}
	out := make([]model.Book, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, scanBook(r))
	}
	return out, nil
}

func (s *Store) DeleteBook(ctx context.Context, bookURL string) error {
	_, err := s.db.Execute(ctx, `DELETE FROM books WHERE book_url = ?`, bookURL)
	return err
}

func (s *Store) UpdateProgress(ctx context.Context, bookURL string, chapterIndex int, chapterTitle string, pos int) error {
	_, err := s.db.Execute(ctx, `UPDATE books SET
		dur_chapter_index = ?,
		dur_chapter_title = ?,
		dur_chapter_pos = ?,
		dur_chapter_time = ?
	WHERE book_url = ?`, chapterIndex, chapterTitle, pos, time.Now().UnixMilli(), bookURL)
	return err
}

func scanBook(r []any) model.Book {
	return model.Book{
		BookURL:            asString(r[0]),
		TocURL:             asString(r[1]),
		Origin:             asString(r[2]),
		OriginName:         asString(r[3]),
		Name:               asString(r[4]),
		Author:             asString(r[5]),
		Kind:               asString(r[6]),
		CoverURL:           asString(r[7]),
		Intro:              asString(r[8]),
		Charset:            asString(r[9]),
		Type:               int(asInt64(r[10])),
		Group:              asInt64(r[11]),
		LatestChapterTitle: asString(r[12]),
		LatestChapterTime:  asInt64(r[13]),
		TotalChapterNum:    int(asInt64(r[14])),
		DurChapterTitle:    asString(r[15]),
		DurChapterIndex:    int(asInt64(r[16])),
		DurChapterPos:      int(asInt64(r[17])),
		DurChapterTime:     asInt64(r[18]),
		WordCount:          asString(r[19]),
		Order:              int(asInt64(r[20])),
		IsLocal:            asInt64(r[21]) != 0,
		LocalFormat:        asString(r[22]),
		Variable:           asString(r[23]),
	}
}

// --- Chapters ---

func (s *Store) SaveChapters(ctx context.Context, bookURL string, chapters []model.BookChapter) error {
	return s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(`DELETE FROM chapters WHERE book_url = ?`, bookURL); err != nil {
			return err
		}
		for i, ch := range chapters {
			idx := ch.Index
			if idx == 0 && i > 0 {
				idx = i
			}
			if _, err := tx.Execute(`INSERT INTO chapters (
				book_url, chapter_index, url, title, is_volume, base_url, is_vip, is_pay,
				tag, word_count, start_pos, end_pos, start_fragment_id, end_fragment_id, variable
			) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				bookURL, idx, ch.URL, ch.Title, boolToInt(ch.IsVolume), ch.BaseURL,
				boolToInt(ch.IsVip), boolToInt(ch.IsPay), ch.Tag, ch.WordCount,
				ch.Start, ch.End, ch.StartFragmentID, ch.EndFragmentID, ch.Variable,
			); err != nil {
				return err
			}
		}
		_, err := tx.Execute(`UPDATE books SET total_chapter_num = ? WHERE book_url = ?`, len(chapters), bookURL)
		return err
	})
}

func (s *Store) ListChapters(ctx context.Context, bookURL string) ([]model.BookChapter, error) {
	rows, err := s.db.Query(ctx, `SELECT
		book_url, chapter_index, url, title, is_volume, base_url, is_vip, is_pay,
		tag, word_count, start_pos, end_pos, start_fragment_id, end_fragment_id, variable
	FROM chapters WHERE book_url = ? ORDER BY chapter_index ASC`, bookURL)
	if err != nil {
		return nil, err
	}
	out := make([]model.BookChapter, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, model.BookChapter{
			BookURL:         asString(r[0]),
			Index:           int(asInt64(r[1])),
			URL:             asString(r[2]),
			Title:           asString(r[3]),
			IsVolume:        asInt64(r[4]) != 0,
			BaseURL:         asString(r[5]),
			IsVip:           asInt64(r[6]) != 0,
			IsPay:           asInt64(r[7]) != 0,
			Tag:             asString(r[8]),
			WordCount:       asString(r[9]),
			Start:           asInt64(r[10]),
			End:             asInt64(r[11]),
			StartFragmentID: asString(r[12]),
			EndFragmentID:   asString(r[13]),
			Variable:        asString(r[14]),
		})
	}
	return out, nil
}

// --- Chapter Cache ---

func (s *Store) SaveChapterContent(ctx context.Context, bookURL string, chapterIndex int, content string) error {
	_, err := s.db.Execute(ctx, `INSERT INTO chapter_cache (book_url, chapter_index, content, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(book_url, chapter_index) DO UPDATE SET content=excluded.content, updated_at=excluded.updated_at`,
		bookURL, chapterIndex, content, time.Now().UnixMilli(),
	)
	return err
}

func (s *Store) GetChapterContent(ctx context.Context, bookURL string, chapterIndex int) (string, bool, error) {
	rows, err := s.db.Query(ctx, `SELECT content FROM chapter_cache WHERE book_url = ? AND chapter_index = ?`, bookURL, chapterIndex)
	if err != nil {
		return "", false, err
	}
	if len(rows.Values) == 0 {
		return "", false, nil
	}
	return asString(rows.Values[0][0]), true, nil
}

func (s *Store) ClearChapterCache(ctx context.Context, bookURL string) error {
	if bookURL == "" {
		_, err := s.db.Execute(ctx, `DELETE FROM chapter_cache`)
		return err
	}
	_, err := s.db.Execute(ctx, `DELETE FROM chapter_cache WHERE book_url = ?`, bookURL)
	return err
}

// --- Book Sources ---

func (s *Store) SaveBookSources(ctx context.Context, sources []model.BookSource) error {
	return s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		now := time.Now().UnixMilli()
		for _, src := range sources {
			raw, err := json.Marshal(src)
			if err != nil {
				return err
			}
			upd := src.LastUpdateTime
			if upd == 0 {
				upd = now
			}
			if _, err := tx.Execute(`INSERT INTO book_sources (
				book_source_url, book_source_name, book_source_group, book_source_type,
				custom_order, enabled, enabled_explore, raw_json, last_update_time
			) VALUES (?,?,?,?,?,?,?,?,?)
			ON CONFLICT(book_source_url) DO UPDATE SET
				book_source_name=excluded.book_source_name,
				book_source_group=excluded.book_source_group,
				book_source_type=excluded.book_source_type,
				custom_order=excluded.custom_order,
				enabled=excluded.enabled,
				enabled_explore=excluded.enabled_explore,
				raw_json=excluded.raw_json,
				last_update_time=excluded.last_update_time`,
				src.BookSourceURL, src.BookSourceName, src.BookSourceGroup, src.BookSourceType,
				src.CustomOrder, boolToInt(src.Enabled), boolToInt(src.EnabledExplore), string(raw), upd,
			); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) GetBookSource(ctx context.Context, sourceURL string) (model.BookSource, error) {
	rows, err := s.db.Query(ctx, `SELECT raw_json, enabled, enabled_explore FROM book_sources WHERE book_source_url = ?`, sourceURL)
	if err != nil {
		return model.BookSource{}, err
	}
	if len(rows.Values) == 0 {
		return model.BookSource{}, ErrNotFound
	}
	return decodeSourceRow(rows.Values[0])
}

func (s *Store) ListBookSources(ctx context.Context) ([]model.BookSource, error) {
	rows, err := s.db.Query(ctx, `SELECT raw_json, enabled, enabled_explore FROM book_sources ORDER BY custom_order ASC, book_source_name ASC`)
	if err != nil {
		return nil, err
	}
	out := make([]model.BookSource, 0, len(rows.Values))
	for _, r := range rows.Values {
		src, err := decodeSourceRow(r)
		if err != nil {
			continue
		}
		out = append(out, src)
	}
	return out, nil
}

func decodeSourceRow(r []any) (model.BookSource, error) {
	var src model.BookSource
	if err := json.Unmarshal([]byte(asString(r[0])), &src); err != nil {
		return model.BookSource{}, err
	}
	src.Enabled = asInt64(r[1]) != 0
	src.EnabledExplore = asInt64(r[2]) != 0
	return src, nil
}

func (s *Store) SetBookSourceEnabled(ctx context.Context, sourceURL string, enabled bool) error {
	_, err := s.db.Execute(ctx, `UPDATE book_sources SET enabled = ? WHERE book_source_url = ?`, boolToInt(enabled), sourceURL)
	return err
}

func (s *Store) DeleteBookSource(ctx context.Context, sourceURL string) error {
	_, err := s.db.Execute(ctx, `DELETE FROM book_sources WHERE book_source_url = ?`, sourceURL)
	return err
}

// --- Replace Rules ---

func (s *Store) SaveReplaceRules(ctx context.Context, rules []model.ReplaceRule) error {
	return s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		baseID := time.Now().UnixMilli()
		for i, r := range rules {
			id := r.ID
			if id == 0 {
				id = baseID + int64(i)
			}
			timeout := r.TimeoutMillisecond
			if timeout <= 0 {
				timeout = 3000
			}
			if _, err := tx.Execute(`INSERT INTO replace_rules (
				id, name, rule_group, pattern, replacement, scope, scope_title, scope_content,
				exclude_scope, is_enabled, is_regex, timeout_ms, sort_order
			) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET
				name=excluded.name,
				rule_group=excluded.rule_group,
				pattern=excluded.pattern,
				replacement=excluded.replacement,
				scope=excluded.scope,
				scope_title=excluded.scope_title,
				scope_content=excluded.scope_content,
				exclude_scope=excluded.exclude_scope,
				is_enabled=excluded.is_enabled,
				is_regex=excluded.is_regex,
				timeout_ms=excluded.timeout_ms,
				sort_order=excluded.sort_order`,
				id, r.Name, r.Group, r.Pattern, r.Replacement, r.Scope,
				boolToInt(r.ScopeTitle), boolToInt(r.ScopeContent), r.ExcludeScope,
				boolToInt(r.IsEnabled), boolToInt(r.IsRegex), timeout, r.Order,
			); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) ListReplaceRules(ctx context.Context) ([]model.ReplaceRule, error) {
	rows, err := s.db.Query(ctx, `SELECT
		id, name, rule_group, pattern, replacement, scope, scope_title, scope_content,
		exclude_scope, is_enabled, is_regex, timeout_ms, sort_order
	FROM replace_rules ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	out := make([]model.ReplaceRule, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, model.ReplaceRule{
			ID:                 asInt64(r[0]),
			Name:               asString(r[1]),
			Group:              asString(r[2]),
			Pattern:            asString(r[3]),
			Replacement:        asString(r[4]),
			Scope:              asString(r[5]),
			ScopeTitle:         asInt64(r[6]) != 0,
			ScopeContent:       asInt64(r[7]) != 0,
			ExcludeScope:       asString(r[8]),
			IsEnabled:          asInt64(r[9]) != 0,
			IsRegex:            asInt64(r[10]) != 0,
			TimeoutMillisecond: asInt64(r[11]),
			Order:              int(asInt64(r[12])),
		})
	}
	return out, nil
}

func (s *Store) SetReplaceRuleEnabled(ctx context.Context, id int64, enabled bool) error {
	_, err := s.db.Execute(ctx, `UPDATE replace_rules SET is_enabled = ? WHERE id = ?`, boolToInt(enabled), id)
	return err
}

func (s *Store) DeleteReplaceRule(ctx context.Context, id int64) error {
	_, err := s.db.Execute(ctx, `DELETE FROM replace_rules WHERE id = ?`, id)
	return err
}

// --- Bookmarks ---

func (s *Store) SaveBookmark(ctx context.Context, bm model.Bookmark) error {
	t := bm.Time
	if t == 0 {
		t = time.Now().UnixMilli()
	}
	_, err := s.db.Execute(ctx, `INSERT INTO bookmarks (
		time, book_url, book_name, book_author, chapter_index, chapter_pos, chapter_name, book_text, content
	) VALUES (?,?,?,?,?,?,?,?,?)`,
		t, bm.BookURL, bm.BookName, bm.BookAuthor, bm.ChapterIndex, bm.ChapterPos, bm.ChapterName, bm.BookText, bm.Content,
	)
	return err
}

func (s *Store) ListBookmarks(ctx context.Context, bookURL string) ([]model.Bookmark, error) {
	rows, err := s.db.Query(ctx, `SELECT
		time, book_url, book_name, book_author, chapter_index, chapter_pos, chapter_name, book_text, content
	FROM bookmarks WHERE book_url = ? ORDER BY time DESC`, bookURL)
	if err != nil {
		return nil, err
	}
	out := make([]model.Bookmark, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, model.Bookmark{
			Time:         asInt64(r[0]),
			BookURL:      asString(r[1]),
			BookName:     asString(r[2]),
			BookAuthor:   asString(r[3]),
			ChapterIndex: int(asInt64(r[4])),
			ChapterPos:   int(asInt64(r[5])),
			ChapterName:  asString(r[6]),
			BookText:     asString(r[7]),
			Content:      asString(r[8]),
		})
	}
	return out, nil
}

func (s *Store) DeleteBookmark(ctx context.Context, bookURL string, timestamp int64) error {
	_, err := s.db.Execute(ctx, `DELETE FROM bookmarks WHERE book_url = ? AND time = ?`, bookURL, timestamp)
	return err
}

// --- Settings ---

const (
	keyReaderConfig = "reader_config"
	keyAppSettings  = "app_settings"
)

func (s *Store) getJSON(ctx context.Context, key string, dst any) (bool, error) {
	rows, err := s.db.Query(ctx, `SELECT value FROM kv_settings WHERE key = ?`, key)
	if err != nil {
		return false, err
	}
	if len(rows.Values) == 0 {
		return false, nil
	}
	if err := json.Unmarshal([]byte(asString(rows.Values[0][0])), dst); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) setJSON(ctx context.Context, key string, val any) error {
	b, err := json.Marshal(val)
	if err != nil {
		return err
	}
	_, err = s.db.Execute(ctx, `INSERT INTO kv_settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, string(b))
	return err
}

func (s *Store) GetReaderConfig(ctx context.Context) (model.ReaderConfig, error) {
	cfg := model.DefaultReaderConfig()
	_, err := s.getJSON(ctx, keyReaderConfig, &cfg)
	return cfg, err
}

func (s *Store) SaveReaderConfig(ctx context.Context, cfg model.ReaderConfig) error {
	return s.setJSON(ctx, keyReaderConfig, cfg)
}

func (s *Store) GetAppSettings(ctx context.Context) (model.AppSettings, error) {
	cfg := model.DefaultAppSettings()
	_, err := s.getJSON(ctx, keyAppSettings, &cfg)
	return cfg, err
}

func (s *Store) SaveAppSettings(ctx context.Context, cfg model.AppSettings) error {
	return s.setJSON(ctx, keyAppSettings, cfg)
}

// --- Helpers ---

func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return ""
	}
}

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case float64:
		return int64(x)
	case int:
		return int64(x)
	default:
		return 0
	}
}
