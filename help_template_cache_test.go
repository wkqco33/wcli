package wcli

import (
	"fmt"
	"testing"
	"text/template"
)

// TestTemplateCacheBounded 서로 다른 도움말 템플릿을 대량으로 컴파일해도
// 패키지 수준 템플릿 캐시가 상한(maxTemplateCacheSize)을 넘지 않는지 검증한다.
// 패키지 전역 캐시를 초기화하고 크기를 단정하므로 t.Parallel()을 호출하지 않는다.
// (같은 패키지 테스트는 internal/testutil을 import하면 순환 import가 되므로 t.Fatalf를 사용한다.)
func TestTemplateCacheBounded(t *testing.T) {
	clearCache := func() {
		templateCache.mu.Lock()
		templateCache.entries = make(map[string]*template.Template)
		templateCache.mu.Unlock()
	}
	clearCache()
	t.Cleanup(clearCache)

	for i := 0; i < maxTemplateCacheSize; i++ {
		tmplStr := fmt.Sprintf("T%d {{.Name}}", i)
		if _, err := getOrCompileTemplate(tmplStr); err != nil {
			t.Fatalf("템플릿 컴파일 실패: %s: %v", tmplStr, err)
		}
	}
	templateCache.mu.RLock()
	full := len(templateCache.entries)
	templateCache.mu.RUnlock()
	if full != maxTemplateCacheSize {
		t.Fatalf("캐시 크기 불일치: got %d, want %d", full, maxTemplateCacheSize)
	}

	// 상한에 도달한 뒤 새 템플릿을 저장하면 캐시를 비우고 새 항목만 유지한다
	if _, err := getOrCompileTemplate("overflow {{.Name}}"); err != nil {
		t.Fatalf("템플릿 컴파일 실패: %v", err)
	}
	templateCache.mu.RLock()
	after := len(templateCache.entries)
	templateCache.mu.RUnlock()
	if after != 1 {
		t.Fatalf("상한 초과 후 캐시 크기 불일치: got %d, want 1", after)
	}
}
