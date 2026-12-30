package rich_test

import (
	"testing"

	"github.com/wkqco33/wcli/internal/testutil"
	"github.com/wkqco33/wcli/rich"
)

// TestDisplayWidth_Symbols 기호 문자가 전각으로 잘못 분류되어 폭이 1칸씩
// 밀리는 문제를 막습니다. ✓/★/☑ 같은 심볼은 1칸, 이모지 계열 블록만 2칸입니다.
func TestDisplayWidth_Symbols(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want int
	}{
		{"✓ 완료", 6},
		{"★", 1},
		{"☑", 1},
		{"✔", 1},
		{"⌛", 2},
		{"⏩", 2},
		{"◽", 2},
		{"🎬", 2},
	}
	for _, c := range cases {
		testutil.AssertEqualf(t, rich.DisplayWidth(c.in), c.want, "DisplayWidth(%q)", c.in)
	}
}
