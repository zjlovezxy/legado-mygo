package engine

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/antchfx/htmlquery"
	"github.com/tidwall/gjson"
	"golang.org/x/net/html"

	"legado-mygo/internal/localbook"
)

// AnalyzeRule evaluates Legado-compatible rules against HTML or JSON content.
// Supports CSS/Jsoup shorthand, @css:, @XPath: / //, @json: / $., @js: / <js>...</js>,
// regex suffixes (##pattern##replacement[###]), and combinators (&&, ||, %%).
type AnalyzeRule struct {
	content any    // string, *goquery.Selection, *html.Node, or gjson.Result
	baseURL string
	vars    map[string]any
}

// NewAnalyzeRule creates an AnalyzeRule bound to raw content (HTML or JSON) and baseURL.
func NewAnalyzeRule(content any, baseURL string) *AnalyzeRule {
	return &AnalyzeRule{
		content: content,
		baseURL: baseURL,
		vars:    map[string]any{"baseUrl": baseURL},
	}
}

// SetVar attaches a variable visible to embedded JS rules (e.g., key, page, result).
func (r *AnalyzeRule) SetVar(k string, v any) *AnalyzeRule {
	r.vars[k] = v
	return r
}

// Clone creates a new rule evaluator targeting a child element while preserving baseURL and vars.
func (r *AnalyzeRule) Clone(content any) *AnalyzeRule {
	v := make(map[string]any, len(r.vars))
	for k, val := range r.vars {
		v[k] = val
	}
	return &AnalyzeRule{
		content: content,
		baseURL: r.baseURL,
		vars:    v,
	}
}

// GetElements extracts a list of sub-elements (as *goquery.Selection, *html.Node, or gjson.Result).
func (r *AnalyzeRule) GetElements(rule string) []any {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return nil
	}

	// Split trailing JS blocks if present.
	core, jsSteps := splitRuleJS(rule)

	// Handle fallback combinator ||
	if strings.Contains(core, "||") {
		for _, part := range splitTopLevel(core, "||") {
			if elems := r.getElementsSingle(strings.TrimSpace(part)); len(elems) > 0 {
				return r.applyJSToElements(elems, jsSteps)
			}
		}
		return nil
	}
	// Handle merge combinator &&
	if strings.Contains(core, "&&") {
		var out []any
		for _, part := range splitTopLevel(core, "&&") {
			out = append(out, r.getElementsSingle(strings.TrimSpace(part))...)
		}
		return r.applyJSToElements(out, jsSteps)
	}
	return r.applyJSToElements(r.getElementsSingle(core), jsSteps)
}

func (r *AnalyzeRule) applyJSToElements(elems []any, jsSteps []string) []any {
	if len(jsSteps) == 0 {
		return elems
	}
	// Execute JS with result as slice of strings if needed.
	res := any(elems)
	for _, script := range jsSteps {
		vars := r.copyVars(res)
		out, err := evalJS(script, vars)
		if err != nil {
			continue
		}
		res = out
	}
	if s, ok := res.(string); ok {
		return []any{s}
	}
	return elems
}

func trimPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return s, false
}

func (r *AnalyzeRule) getElementsSingle(rule string) []any {
	if rule == "" {
		return nil
	}

	// JSONPath
	if rest, ok := trimPrefixFold(rule, "@json:"); ok || strings.HasPrefix(rule, "$.") || strings.HasPrefix(rule, "$[") {
		expr := rule
		if ok {
			expr = rest
		}
		expr = strings.TrimPrefix(expr, "$.")
		if strings.HasPrefix(rule, "$[") {
			expr = strings.TrimPrefix(rule, "$")
		}
		var raw string
		switch v := r.content.(type) {
		case gjson.Result:
			res := v.Get(expr)
			return gjsonToAnySlice(res)
		case string:
			raw = v
		default:
			raw = r.contentAsString()
		}
		res := gjson.Get(raw, expr)
		return gjsonToAnySlice(res)
	}

	// XPath
	if rest, ok := trimPrefixFold(rule, "@xpath:"); ok || strings.HasPrefix(rule, "//") {
		expr := rule
		if ok {
			expr = rest
		}
		node := r.asHTMLNode()
		if node == nil {
			return nil
		}
		nodes, err := htmlquery.QueryAll(node, expr)
		if err != nil {
			return nil
		}
		out := make([]any, len(nodes))
		for i, n := range nodes {
			out[i] = n
		}
		return out
	}

	// CSS / Jsoup shorthand
	expr, _ := trimPrefixFold(rule, "@css:")
	sel := r.asSelection()
	if sel == nil {
		return nil
	}
	matched := evalJsoupSteps(sel, expr, false)
	out := make([]any, 0, matched.Length())
	matched.Each(func(_ int, s *goquery.Selection) {
		out = append(out, s)
	})
	return out
}

// GetStringList extracts a list of strings using the rule.
func (r *AnalyzeRule) GetStringList(rule string) []string {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return nil
	}
	core, jsSteps := splitRuleJS(rule)
	core, regexPat, regexRep, replaceFirst := splitRegexSuffix(core)

	var list []string
	switch {
	case strings.Contains(core, "||"):
		for _, part := range splitTopLevel(core, "||") {
			if vals := r.getStringListSingle(strings.TrimSpace(part)); len(vals) > 0 {
				list = vals
				break
			}
		}
	case strings.Contains(core, "&&"):
		for _, part := range splitTopLevel(core, "&&") {
			list = append(list, r.getStringListSingle(strings.TrimSpace(part))...)
		}
	case strings.Contains(core, "%%"):
		parts := splitTopLevel(core, "%%")
		cols := make([][]string, len(parts))
		maxLen := 0
		for i, p := range parts {
			cols[i] = r.getStringListSingle(strings.TrimSpace(p))
			if len(cols[i]) > maxLen {
				maxLen = len(cols[i])
			}
		}
		for idx := range maxLen {
			for _, col := range cols {
				if idx < len(col) {
					list = append(list, col[idx])
				}
			}
		}
	default:
		list = r.getStringListSingle(core)
	}

	if regexPat != "" {
		for i, item := range list {
			list[i] = applyInlineRegex(item, regexPat, regexRep, replaceFirst)
		}
	}
	if len(jsSteps) > 0 {
		joined := strings.Join(list, "\n")
		for _, script := range jsSteps {
			out, err := evalJS(script, r.copyVars(joined))
			if err == nil {
				joined = out
			}
		}
		if joined == "" {
			return nil
		}
		return strings.Split(joined, "\n")
	}
	return list
}

// GetString evaluates the rule and returns a single string result.
func (r *AnalyzeRule) GetString(rule string) string {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return ""
	}
	// Pure JS rule
	if _, ok := trimPrefixFold(rule, "@js:"); ok || (strings.HasPrefix(rule, "<js>") && strings.HasSuffix(rule, "</js>")) {
		_, jsSteps := splitRuleJS(rule)
		cur := r.contentAsString()
		for _, script := range jsSteps {
			if out, err := evalJS(script, r.copyVars(cur)); err == nil {
				cur = out
			}
		}
		return strings.TrimSpace(cur)
	}
	vals := r.GetStringList(rule)
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(strings.Join(vals, "\n"))
}

// GetStringURL evaluates a rule and resolves the resulting URL against baseURL.
func (r *AnalyzeRule) GetStringURL(rule string) string {
	u := strings.TrimSpace(r.GetString(rule))
	if u == "" {
		return ""
	}
	return ResolveURL(r.baseURL, u)
}

func (r *AnalyzeRule) getStringListSingle(rule string) []string {
	if rule == "" {
		return nil
	}

	// JSONPath
	if rest, ok := trimPrefixFold(rule, "@json:"); ok || strings.HasPrefix(rule, "$.") || strings.HasPrefix(rule, "$[") {
		expr := rule
		if ok {
			expr = rest
		}
		expr = strings.TrimPrefix(expr, "$.")
		if strings.HasPrefix(rule, "$[") {
			expr = strings.TrimPrefix(rule, "$")
		}
		var res gjson.Result
		switch v := r.content.(type) {
		case gjson.Result:
			res = v.Get(expr)
		case string:
			res = gjson.Get(v, expr)
		default:
			res = gjson.Get(r.contentAsString(), expr)
		}
		if !res.Exists() {
			return nil
		}
		if res.IsArray() {
			var out []string
			res.ForEach(func(_, val gjson.Result) bool {
				if s := strings.TrimSpace(val.String()); s != "" {
					out = append(out, s)
				}
				return true
			})
			return out
		}
		if s := strings.TrimSpace(res.String()); s != "" {
			return []string{s}
		}
		return nil
	}

	// XPath
	if rest, ok := trimPrefixFold(rule, "@xpath:"); ok || strings.HasPrefix(rule, "//") {
		expr := rule
		if ok {
			expr = rest
		}
		node := r.asHTMLNode()
		if node == nil {
			return nil
		}
		// Check if XPath selects text/attr directly (e.g. //a/text() or //a/@href).
		nodes, err := htmlquery.QueryAll(node, expr)
		if err != nil {
			return nil
		}
		var out []string
		for _, n := range nodes {
			if t := strings.TrimSpace(htmlquery.InnerText(n)); t != "" {
				out = append(out, t)
			}
		}
		return out
	}

	// CSS / Jsoup shorthand with optional trailing extractor (@text, @href, @html, etc.)
	expr, _ := trimPrefixFold(rule, "@css:")
	sel := r.asSelection()
	if sel == nil {
		if s, ok := r.content.(string); ok {
			return []string{strings.TrimSpace(s)}
		}
		return nil
	}
	return evalJsoupExtract(sel, expr)
}

func (r *AnalyzeRule) asSelection() *goquery.Selection {
	switch v := r.content.(type) {
	case *goquery.Selection:
		return v
	case *html.Node:
		doc := goquery.NewDocumentFromNode(v)
		return doc.Selection
	case string:
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(v))
		if err != nil {
			return nil
		}
		return doc.Selection
	default:
		return nil
	}
}

func (r *AnalyzeRule) asHTMLNode() *html.Node {
	switch v := r.content.(type) {
	case *html.Node:
		return v
	case *goquery.Selection:
		if v.Length() > 0 {
			return v.Get(0)
		}
		return nil
	case string:
		node, err := htmlquery.Parse(strings.NewReader(v))
		if err != nil {
			return nil
		}
		return node
	default:
		return nil
	}
}

func (r *AnalyzeRule) contentAsString() string {
	switch v := r.content.(type) {
	case string:
		return v
	case gjson.Result:
		return v.Raw
	case *goquery.Selection:
		h, _ := v.Html()
		return h
	case *html.Node:
		return htmlquery.OutputHTML(v, true)
	default:
		return fmt.Sprint(v)
	}
}

func (r *AnalyzeRule) copyVars(result any) map[string]any {
	out := make(map[string]any, len(r.vars)+1)
	for k, v := range r.vars {
		out[k] = v
	}
	out["result"] = result
	return out
}

func gjsonToAnySlice(res gjson.Result) []any {
	if !res.Exists() {
		return nil
	}
	if res.IsArray() {
		arr := res.Array()
		out := make([]any, len(arr))
		for i, v := range arr {
			out[i] = v
		}
		return out
	}
	return []any{res}
}

// evalJsoupExtract splits the final "@" attribute/text extractor from a Legado
// Jsoup/CSS rule and returns extracted strings.
func evalJsoupExtract(root *goquery.Selection, expr string) []string {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil
	}
	steps := strings.Split(expr, "@")
	last := strings.TrimSpace(steps[len(steps)-1])
	isExtractor := isLegadoExtractor(last)

	sel := root
	limit := len(steps)
	if isExtractor {
		limit = len(steps) - 1
	}
	for i := range limit {
		step := strings.TrimSpace(steps[i])
		if step == "" {
			continue
		}
		sel = applyJsoupStep(sel, step)
	}
	if sel == nil || sel.Length() == 0 {
		return nil
	}
	if !isExtractor {
		// Default to text if no extractor specified.
		last = "text"
	}

	var out []string
	sel.Each(func(_ int, s *goquery.Selection) {
		switch last {
		case "text":
			if t := strings.TrimSpace(s.Text()); t != "" {
				out = append(out, t)
			}
		case "textNodes":
			var parts []string
			s.Contents().Each(func(_ int, n *goquery.Selection) {
				if goquery.NodeName(n) == "#text" {
					if t := strings.TrimSpace(n.Text()); t != "" {
						parts = append(parts, t)
					}
				}
			})
			if len(parts) > 0 {
				out = append(out, strings.Join(parts, "\n"))
			}
		case "ownText":
			var parts []string
			s.Contents().Each(func(_ int, n *goquery.Selection) {
				if goquery.NodeName(n) == "#text" {
					if t := strings.TrimSpace(n.Text()); t != "" {
						parts = append(parts, t)
					}
				}
			})
			if len(parts) > 0 {
				out = append(out, strings.Join(parts, " "))
			}
		case "html":
			if h, err := s.Html(); err == nil && strings.TrimSpace(h) != "" {
				out = append(out, h)
			}
		case "all":
			if h, err := goquery.OuterHtml(s); err == nil && strings.TrimSpace(h) != "" {
				out = append(out, h)
			}
		default:
			if v, ok := s.Attr(last); ok && strings.TrimSpace(v) != "" {
				out = append(out, strings.TrimSpace(v))
			}
		}
	})
	return out
}

func evalJsoupSteps(root *goquery.Selection, expr string, _ bool) *goquery.Selection {
	sel := root
	for _, step := range strings.Split(expr, "@") {
		step = strings.TrimSpace(step)
		if step == "" || isLegadoExtractor(step) {
			continue
		}
		sel = applyJsoupStep(sel, step)
	}
	return sel
}

func isLegadoExtractor(tok string) bool {
	switch tok {
	case "text", "textNodes", "ownText", "html", "all",
		"href", "src", "content", "title", "alt", "data-src", "data-original", "value":
		return true
	}
	return false
}

// applyJsoupStep handles Legado Jsoup shorthand tokens like:
//   - class.item.0
//   - id.main
//   - tag.li!0 (exclude index 0)
//   - tag.a.1 (select index 1)
//   - standard CSS selector like "div.list > a"
func applyJsoupStep(sel *goquery.Selection, step string) *goquery.Selection {
	if sel == nil || sel.Length() == 0 {
		return sel
	}
	// Exclusion syntax: "tag.li!0:1"
	excludes := map[int]bool{}
	if excIdx := strings.IndexByte(step, '!'); excIdx >= 0 {
		excPart := step[excIdx+1:]
		step = step[:excIdx]
		for _, tok := range strings.Split(excPart, ":") {
			if n, err := strconv.Atoi(strings.TrimSpace(tok)); err == nil {
				excludes[n] = true
			}
		}
	}

	var next *goquery.Selection
	index := -1
	hasIndex := false

	switch {
	case strings.HasPrefix(step, "class."):
		parts := strings.Split(step[6:], ".")
		next = sel.Find("." + strings.ReplaceAll(parts[0], " ", "."))
		if len(parts) > 1 {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				index, hasIndex = n, true
			}
		}
	case strings.HasPrefix(step, "id."):
		parts := strings.Split(step[3:], ".")
		next = sel.Find("#" + parts[0])
		if len(parts) > 1 {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				index, hasIndex = n, true
			}
		}
	case strings.HasPrefix(step, "tag."):
		parts := strings.Split(step[4:], ".")
		next = sel.Find(parts[0])
		if len(parts) > 1 {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				index, hasIndex = n, true
			}
		}
	case step == "children":
		next = sel.Children()
	default:
		// Check trailing ".N" index on bare tag/class selector only when not a CSS class dot.
		next = sel.Find(step)
		if next.Length() == 0 && sel.Is(step) {
			next = sel
		}
	}

	if len(excludes) > 0 && next != nil {
		length := next.Length()
		var kept []*html.Node
		next.Each(func(i int, s *goquery.Selection) {
			if excludes[i] || excludes[i-length] {
				return
			}
			kept = append(kept, s.Get(0))
		})
		if len(kept) == 0 {
			return next.FilterFunction(func(_ int, _ *goquery.Selection) bool { return false })
		}
		doc := &goquery.Document{Selection: next}
		_ = doc
		next = next.FilterFunction(func(i int, _ *goquery.Selection) bool {
			return !excludes[i] && !excludes[i-length]
		})
	}

	if hasIndex && next != nil {
		length := next.Length()
		if index < 0 {
			index = length + index
		}
		if index < 0 || index >= length {
			return next.FilterFunction(func(_ int, _ *goquery.Selection) bool { return false })
		}
		return next.Eq(index)
	}
	return next
}

var jsTagRe = regexp.MustCompile(`(?s)<js>(.*?)</js>`)

func splitRuleJS(rule string) (string, []string) {
	var scripts []string
	core := jsTagRe.ReplaceAllStringFunc(rule, func(m string) string {
		sub := jsTagRe.FindStringSubmatch(m)
		if len(sub) == 2 {
			scripts = append(scripts, sub[1])
		}
		return ""
	})
	if idx := strings.Index(strings.ToLower(core), "@js:"); idx >= 0 {
		scripts = append(scripts, strings.TrimSpace(core[idx+4:]))
		core = core[:idx]
	}
	return strings.TrimSpace(core), scripts
}

func splitRegexSuffix(rule string) (core, pattern, replacement string, replaceFirst bool) {
	idx := strings.Index(rule, "##")
	if idx < 0 {
		return rule, "", "", false
	}
	core = strings.TrimSpace(rule[:idx])
	rest := rule[idx+2:]
	if strings.HasSuffix(rest, "###") {
		replaceFirst = true
		rest = rest[:len(rest)-3]
	}
	parts := strings.SplitN(rest, "##", 2)
	pattern = parts[0]
	if len(parts) == 2 {
		replacement = parts[1]
	}
	return core, pattern, replacement, replaceFirst
}

func applyInlineRegex(s, pattern, replacement string, replaceFirst bool) string {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return s
	}
	if replaceFirst {
		found := false
		return re.ReplaceAllStringFunc(s, func(match string) string {
			if found {
				return match
			}
			found = true
			return re.ReplaceAllString(match, replacement)
		})
	}
	return re.ReplaceAllString(s, replacement)
}

func splitTopLevel(s, sep string) []string {
	return strings.Split(s, sep)
}

// FormatContentHTML converts chapter HTML into clean readable plain-text paragraphs.
func FormatContentHTML(raw string) string {
	raw = strings.ReplaceAll(raw, "<br/>", "\n")
	raw = strings.ReplaceAll(raw, "<br />", "\n")
	raw = strings.ReplaceAll(raw, "<br>", "\n")
	if strings.Contains(raw, "<") && strings.Contains(raw, ">") {
		raw = localbook.ExtractHTMLText(raw)
	}
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var out []string
	for _, line := range lines {
		line = strings.ReplaceAll(line, "\u00a0", " ")
		line = strings.ReplaceAll(line, "\u3000", " ")
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
