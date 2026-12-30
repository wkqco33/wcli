package wcli

import "sort"

// levenshtein 두 문자열 간의 편집 거리(Levenshtein distance)를 계산합니다.
// rolling array 방식으로 O(m*n) 시간, O(min(m,n)) 공간을 사용합니다.
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) < len(rb) {
		ra, rb = rb, ra
	}
	// rb가 더 짧거나 같은 길이
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		curr := make([]int, len(rb)+1)
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = min3(del, ins, sub)
		}
		prev = curr
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// suggestCommands input 과 유사한 커맨드 이름 목록을 반환합니다.
// 편집 거리 임계값: min(2, len(input)/2)
func suggestCommands(input string, cmdMap map[string]*Command) []string {
	if len(input) == 0 {
		return nil
	}
	threshold := len(input) / 2
	if threshold > 2 {
		threshold = 2
	}
	if threshold == 0 {
		threshold = 1
	}

	// 중복 제거를 위해 커맨드 이름 집합 구성
	seen := make(map[string]bool)
	var suggestions []string
	for _, cmd := range cmdMap {
		name := cmd.Name()
		if seen[name] {
			continue
		}
		seen[name] = true
		if levenshtein(input, name) <= threshold {
			suggestions = append(suggestions, name)
		}
	}
	// 맵 순회 순서는 비결정적이므로 제안 순서를 이름순으로 고정한다.
	sort.Strings(suggestions)
	return suggestions
}
