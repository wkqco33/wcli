package config

import (
	"bufio"
	"fmt"
	"strings"
)

func parseINIContent(content string, strict bool) (map[string]any, error) {
	data := make(map[string]any)
	scanner := bufio.NewScanner(strings.NewReader(content))
	var currentSection string
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		// 섹션 헤더에 붙은 인라인 주석(`[db] ; 코멘트`)을 먼저 제거
		if strings.HasPrefix(line, "[") {
			line = strings.TrimSpace(stripInlineComment(line, ';'))
			if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
				currentSection = strings.TrimSpace(line[1 : len(line)-1])
				continue
			}
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			if strict {
				return nil, fmt.Errorf("ini parse error at line %d: expected key=value pair", lineNum)
			}
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(stripInlineComment(parts[1], ';'))

		if len(val) >= 2 && strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
			val = val[1 : len(val)-1]
		}

		fullKey := key
		if currentSection != "" {
			fullKey = currentSection + "." + key
		}

		setNestedMap(data, fullKey, val)
	}

	return data, scanner.Err()
}

func parseTOMLContent(content string, strict bool) (map[string]any, error) {
	data := make(map[string]any)
	currentMap := data
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 섹션 헤더에 붙은 인라인 주석(`[db] # 주석`)을 먼저 제거
		if strings.HasPrefix(line, "[") {
			line = strings.TrimSpace(stripInlineComment(line, '#'))
			// [section] 또는 [section.subsection] 처리
			if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") && strict {
				return nil, fmt.Errorf("toml parse error at line %d: array of tables is not supported", lineNum)
			}
			if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
				section := strings.TrimSpace(strings.Trim(line, "[]"))
				currentMap = getOrCreateNestedMap(data, section)
				continue
			}
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(stripInlineComment(parts[1], '#'))
			parsed, err := parseConfigScalarOrArray(val, lineNum, "toml")
			if err != nil {
				return nil, err
			}
			setNestedMap(currentMap, key, parsed)
		} else if strict {
			return nil, fmt.Errorf("toml parse error at line %d: expected key = value", lineNum)
		}
	}

	return data, scanner.Err()
}

// getOrCreateNestedMap 점 표기법 경로에서 중첩 맵을 가져오거나 생성합니다.
func getOrCreateNestedMap(root map[string]any, path string) map[string]any {
	parts := strings.Split(path, ".")
	current := root
	for _, part := range parts {
		if m, ok := current[part].(map[string]any); ok {
			current = m
		} else {
			m := make(map[string]any)
			current[part] = m
			current = m
		}
	}
	return current
}

func parseDotEnvContent(content string) (map[string]any, error) {
	data := make(map[string]any)
	scanner := bufio.NewScanner(strings.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(stripInlineComment(parts[1], '#'))
			val = strings.Trim(val, `"'`)
			data[key] = val
		}
	}

	return data, scanner.Err()
}
