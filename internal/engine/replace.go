package engine

import (
	"regexp"
	"sort"
	"strings"

	"legado-mygo/internal/model"
)

// ApplyReplaceRules applies enabled ReplaceRules matching the given scope to text.
func ApplyReplaceRules(text, bookName, sourceURL string, isTitle bool, rules []model.ReplaceRule) string {
	if text == "" || len(rules) == 0 {
		return text
	}
	sorted := make([]model.ReplaceRule, len(rules))
	copy(sorted, rules)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Order != sorted[j].Order {
			return sorted[i].Order < sorted[j].Order
		}
		return sorted[i].ID < sorted[j].ID
	})

	out := text
	for _, r := range sorted {
		if !r.IsEnabled || r.Pattern == "" {
			continue
		}
		if isTitle && !r.ScopeTitle {
			continue
		}
		if !isTitle && !r.ScopeContent {
			continue
		}
		if !scopeMatches(r.Scope, bookName, sourceURL) {
			continue
		}
		if r.ExcludeScope != "" && scopeMatches(r.ExcludeScope, bookName, sourceURL) {
			continue
		}
		if r.IsRegex {
			re, err := regexp.Compile(r.Pattern)
			if err != nil {
				continue
			}
			out = re.ReplaceAllString(out, r.Replacement)
		} else {
			out = strings.ReplaceAll(out, r.Pattern, r.Replacement)
		}
	}
	return out
}

// scopeMatches checks a comma/semicolon separated Legado scope string against
// the book name or source URL. An empty scope matches everything.
func scopeMatches(scope, bookName, sourceURL string) bool {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return true
	}
	tokens := strings.FieldsFunc(scope, func(r rune) bool {
		return r == ',' || r == ';' || r == '，' || r == '；'
	})
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if tok == bookName || tok == sourceURL {
			return true
		}
		if bookName != "" && strings.Contains(bookName, tok) {
			return true
		}
		if sourceURL != "" && strings.Contains(sourceURL, tok) {
			return true
		}
	}
	return false
}
