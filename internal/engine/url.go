package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/dop251/goja"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

const defaultUserAgent = "Mozilla/5.0 (Linux; Android 14; Mobile) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Mobile Safari/537.36"

// HTTPClient executes HTTP requests for book sources with cookie jar and charset decoding.
type HTTPClient struct {
	client *http.Client
}

// NewHTTPClient creates an HTTPClient with sensible mobile timeouts and a cookie jar.
func NewHTTPClient(timeout time.Duration) *HTTPClient {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	jar, _ := cookiejar.New(nil)
	return &HTTPClient{
		client: &http.Client{
			Timeout: timeout,
			Jar:     jar,
		},
	}
}

// URLOptions mirrors Legado's JSON option suffix: url,{method,body,headers,charset}.
type URLOptions struct {
	Method  string            `json:"method"`
	Body    string            `json:"body"`
	Headers map[string]string `json:"headers"`
	Charset string            `json:"charset"`
}

// AnalyzedURL holds a parsed, ready-to-fetch Legado request definition.
type AnalyzedURL struct {
	URL     string
	Method  string
	Body    string
	Headers map[string]string
	Charset string
	BaseURL string
}

var templateExprRe = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// AnalyzeURL parses a Legado URL expression such as:
//
//	/search?q={{key}}&p={{page}}
//	https://example.com/search,{"method":"POST","body":"key={{key}}","charset":"gbk"}
func AnalyzeURL(raw, baseURL, key string, page int, sourceHeader string) AnalyzedURL {
	if page <= 0 {
		page = 1
	}
	res := AnalyzedURL{
		Method:  http.MethodGet,
		Headers: parseHeaderJSON(sourceHeader),
		BaseURL: baseURL,
	}

	s := strings.TrimSpace(raw)
	if s == "" {
		return res
	}

	// Substitute templates before splitting JSON options (while preserving JSON braces).
	s = templateExprRe.ReplaceAllStringFunc(s, func(match string) string {
		expr := strings.TrimSpace(match[2 : len(match)-2])
		switch expr {
		case "key":
			return url.QueryEscape(key)
		case "page":
			return fmt.Sprintf("%d", page)
		case "baseUrl":
			return baseURL
		default:
			if val, err := evalJS(expr, map[string]any{
				"key":     key,
				"page":    page,
				"baseUrl": baseURL,
			}); err == nil && val != "" {
				return val
			}
			return ""
		}
	})

	// Check for Legado ",{...}" options suffix.
	if idx := strings.Index(s, ",{"); idx >= 0 {
		optStr := strings.TrimSpace(s[idx+1:])
		var opt URLOptions
		if err := json.Unmarshal([]byte(optStr), &opt); err == nil {
			s = strings.TrimSpace(s[:idx])
			if m := strings.ToUpper(strings.TrimSpace(opt.Method)); m != "" {
				res.Method = m
			}
			res.Body = opt.Body
			res.Charset = strings.TrimSpace(opt.Charset)
			for k, v := range opt.Headers {
				res.Headers[k] = v
			}
		}
	}

	res.URL = ResolveURL(baseURL, s)
	if res.Method == http.MethodPost && res.Body != "" {
		res.Body = strings.ReplaceAll(res.Body, "{{key}}", key)
		res.Body = strings.ReplaceAll(res.Body, "{{page}}", fmt.Sprintf("%d", page))
	}
	return res
}

// ResolveURL resolves a possibly relative URL against baseURL.
func ResolveURL(baseURL, target string) string {
	t := strings.TrimSpace(target)
	if t == "" {
		return ""
	}
	if strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
		return t
	}
	if strings.HasPrefix(t, "//") {
		if strings.HasPrefix(baseURL, "https:") {
			return "https:" + t
		}
		return "http:" + t
	}
	if baseURL == "" {
		return t
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return t
	}
	ref, err := url.Parse(t)
	if err != nil {
		return t
	}
	return base.ResolveReference(ref).String()
}

func parseHeaderJSON(raw string) map[string]string {
	out := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

// Fetch executes the AnalyzedURL request and returns the decoded response body
// and the final request URL.
func (c *HTTPClient) Fetch(ctx context.Context, reqDef AnalyzedURL) (string, string, error) {
	if reqDef.URL == "" {
		return "", "", fmt.Errorf("空的请求地址")
	}
	var bodyReader io.Reader
	if reqDef.Method == http.MethodPost && reqDef.Body != "" {
		bodyReader = strings.NewReader(reqDef.Body)
	}
	req, err := http.NewRequestWithContext(ctx, reqDef.Method, reqDef.URL, bodyReader)
	if err != nil {
		return "", "", err
	}
	hasUA := false
	hasCT := false
	for k, v := range reqDef.Headers {
		req.Header.Set(k, v)
		if strings.EqualFold(k, "User-Agent") {
			hasUA = true
		}
		if strings.EqualFold(k, "Content-Type") {
			hasCT = true
		}
	}
	if !hasUA {
		req.Header.Set("User-Agent", defaultUserAgent)
	}
	if reqDef.Method == http.MethodPost && !hasCT {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return "", "", err
	}
	charset := reqDef.Charset
	if charset == "" {
		charset = detectCharsetFromContentType(resp.Header.Get("Content-Type"))
	}
	if charset == "" {
		charset = detectCharsetFromHTMLMeta(data)
	}
	decoded := decodeBody(data, charset)
	finalURL := reqDef.URL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	if resp.StatusCode >= 400 {
		return decoded, finalURL, fmt.Errorf("HTTP %d: %s", resp.StatusCode, finalURL)
	}
	return decoded, finalURL, nil
}

func detectCharsetFromContentType(ct string) string {
	lower := strings.ToLower(ct)
	if idx := strings.Index(lower, "charset="); idx >= 0 {
		cs := strings.TrimSpace(lower[idx+8:])
		if semi := strings.IndexByte(cs, ';'); semi >= 0 {
			cs = cs[:semi]
		}
		return strings.Trim(cs, `"' `)
	}
	return ""
}

var metaCharsetRe = regexp.MustCompile(`(?i)<meta[^>]+charset=["']?([a-zA-Z0-9_-]+)`)

func detectCharsetFromHTMLMeta(data []byte) string {
	head := data
	if len(head) > 2048 {
		head = head[:2048]
	}
	if m := metaCharsetRe.FindSubmatch(head); len(m) == 2 {
		return strings.ToLower(string(m[1]))
	}
	return ""
}

func decodeBody(data []byte, charset string) string {
	cs := strings.ToLower(strings.TrimSpace(charset))
	switch cs {
	case "", "utf-8", "utf8":
		return string(data)
	case "gbk", "gb2312", "gb18030":
		out, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), data)
		if err == nil {
			return string(out)
		}
	case "big5":
		out, _, err := transform.Bytes(traditionalchinese.Big5.NewDecoder(), data)
		if err == nil {
			return string(out)
		}
	}
	return string(data)
}

// evalJS runs a JavaScript snippet in goja with a 2-second timeout interrupt.
func evalJS(script string, vars map[string]any) (string, error) {
	vm := goja.New()
	for k, v := range vars {
		_ = vm.Set(k, v)
	}
	timer := time.AfterFunc(2*time.Second, func() {
		vm.Interrupt("JS execution timeout")
	})
	defer timer.Stop()

	val, err := vm.RunString(script)
	if err != nil {
		return "", err
	}
	if goja.IsUndefined(val) || goja.IsNull(val) {
		return "", nil
	}
	return val.String(), nil
}
