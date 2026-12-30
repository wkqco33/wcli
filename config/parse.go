package config

import (
	"fmt"
	"strings"
)

func getNestedVal(data map[string]any, key string) any {
	parts := strings.Split(key, ".")
	var current any = data
	for _, part := range parts {
		m, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		val, exists := m[strings.ToLower(part)]
		if !exists {
			return nil
		}
		current = val
	}
	return current
}

func setNestedMap(m map[string]any, key string, val any) {
	parts := strings.Split(key, ".")
	current := m
	for i := 0; i < len(parts)-1; i++ {
		part := strings.ToLower(parts[i])
		next, exists := current[part]
		if !exists {
			nextMap := make(map[string]any)
			current[part] = nextMap
			current = nextMap
		} else {
			nextMap, ok := next.(map[string]any)
			if !ok {
				nextMap = make(map[string]any)
				current[part] = nextMap
				current = nextMap
			} else {
				current = nextMap
			}
		}
	}
	current[strings.ToLower(parts[len(parts)-1])] = val
}

// NormalizeKeys 맵 데이터를 재귀적으로 돌며 모든 키를 소문자로 변환하여 정규화합니다.
func NormalizeKeys(val any) any {
	switch m := val.(type) {
	case map[string]any:
		res := make(map[string]any, len(m))
		for k, v := range m {
			res[strings.ToLower(k)] = NormalizeKeys(v)
		}
		return res
	case []any:
		res := make([]any, len(m))
		for i, v := range m {
			res[i] = NormalizeKeys(v)
		}
		return res
	default:
		return val
	}
}

// stripInlineComment 따옴표 밖에서 공백 뒤에 나타난 주석 문자 이후를 제거합니다.
// 값의 첫 문자 위치에서만 따옴표를 인용부로 인정하므로 `COLOR=#ff0000` 처럼 구분자 바로 뒤의
// 주석 문자와 `Bob's app` 처럼 단어 중간의 아포스트로피는 보존됩니다.
func stripInlineComment(s string, marker byte) string {
	var quote byte
	started := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == ' ' || c == '\t' {
			continue
		}
		if (c == '"' || c == '\'') && (!started || prevNonSpaceIsDelimiter(s, i)) {
			quote = c
			started = true
			continue
		}
		if c == marker && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimRight(s[:i], " \t")
		}
		started = true
	}
	return s
}

// prevNonSpaceIsDelimiter i 앞의 첫 비-공백 문자가 배열/맵 구분자인지 확인합니다.
// 인라인 배열(`[1, "a # b"]`) 안의 요소 따옴표를 인용부로 인정하기 위해 사용합니다.
func prevNonSpaceIsDelimiter(s string, i int) bool {
	for j := i - 1; j >= 0; j-- {
		switch s[j] {
		case ' ', '\t':
			continue
		case '[', ',', '{':
			return true
		default:
			return false
		}
	}
	return false
}

func parseConfigScalarOrArray(val string, lineNum int, format string) (any, error) {
	val = strings.TrimSpace(val)
	if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
		return parseInlineArray(val, lineNum, format)
	}
	return strings.Trim(val, `"'`), nil
}

func parseInlineArray(val string, lineNum int, format string) ([]any, error) {
	inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(val, "["), "]"))
	if inner == "" {
		return []any{}, nil
	}

	parts, err := splitInlineArrayItems(inner)
	if err != nil {
		return nil, fmt.Errorf("%s parse error at line %d: %w", format, lineNum, err)
	}
	items := make([]any, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		items = append(items, strings.Trim(part, `"'`))
	}
	return items, nil
}

func splitInlineArrayItems(val string) ([]string, error) {
	var (
		items   []string
		current strings.Builder
		quote   rune
	)

	for _, r := range val {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
			current.WriteRune(r)
		case r == '\'' || r == '"':
			quote = r
			current.WriteRune(r)
		case r == ',':
			items = append(items, current.String())
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quoted string in array")
	}
	items = append(items, current.String())
	return items, nil
}
