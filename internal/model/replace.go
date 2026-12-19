package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ReplaceRule defines a Legado compatible content/title cleanup replacement rule.
type ReplaceRule struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Group              string `json:"group,omitempty"`
	Pattern            string `json:"pattern"`
	Replacement        string `json:"replacement"`
	Scope              string `json:"scope,omitempty"`
	ScopeTitle         bool   `json:"scopeTitle"`
	ScopeContent       bool   `json:"scopeContent"`
	ExcludeScope       string `json:"excludeScope,omitempty"`
	IsEnabled          bool   `json:"isEnabled"`
	IsRegex            bool   `json:"isRegex"`
	TimeoutMillisecond int64  `json:"timeoutMillisecond"`
	Order              int    `json:"order"`
}

// UnmarshalJSON applies Legado defaults when optional fields are missing.
func (r *ReplaceRule) UnmarshalJSON(data []byte) error {
	type alias ReplaceRule
	aux := alias{
		ScopeContent:       true,
		IsEnabled:          true,
		IsRegex:            true,
		TimeoutMillisecond: 3000,
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*r = ReplaceRule(aux)
	return nil
}

// DisplayNameGroup returns "name (group)" when group is set.
func (r ReplaceRule) DisplayNameGroup() string {
	if strings.TrimSpace(r.Group) == "" {
		return r.Name
	}
	return fmt.Sprintf("%s (%s)", r.Name, r.Group)
}

// ParseReplaceRulesJSON parses either a JSON array or a single ReplaceRule object.
func ParseReplaceRulesJSON(data []byte) ([]ReplaceRule, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, errors.New("空的替换规则 JSON")
	}
	var list []ReplaceRule
	switch trimmed[0] {
	case '[':
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("解析替换规则数组失败: %w", err)
		}
	case '{':
		var single ReplaceRule
		if err := json.Unmarshal(trimmed, &single); err != nil {
			return nil, fmt.Errorf("解析替换规则对象失败: %w", err)
		}
		list = []ReplaceRule{single}
	default:
		return nil, errors.New("替换规则 JSON 必须为对象或数组")
	}

	baseID := time.Now().UnixMilli()
	out := make([]ReplaceRule, 0, len(list))
	for i, rule := range list {
		if rule.Pattern == "" {
			continue
		}
		if rule.ID == 0 {
			rule.ID = baseID + int64(i)
		}
		if strings.TrimSpace(rule.Name) == "" {
			rule.Name = rule.Pattern
		}
		out = append(out, rule)
	}
	if len(out) == 0 {
		return nil, errors.New("未找到包含有效 pattern 的替换规则")
	}
	return out, nil
}
