package rich_test

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wkqco33/wcli/internal/testutil"
	"github.com/wkqco33/wcli/rich"
)

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_NonTerminal(t *testing.T) {
	// bytes.Buffer는 비터미널 → 정적 텍스트 출력 후 goroutine 없이 종료
	var buf bytes.Buffer
	s := rich.NewSpinner(&buf)
	s.Start("로딩 중")
	s.Stop("[green]✓ 완료[/green]")

	out := buf.String()
	if !strings.Contains(out, "로딩 중") {
		t.Errorf("Start 텍스트가 출력되어야 함, 실제: %q", out)
	}
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_DoubleStop(t *testing.T) {
	// 중복 Stop 호출 시 패닉/데드락 없음
	var buf bytes.Buffer
	s := rich.NewSpinner(&buf)
	s.Start("test")
	s.Stop("ok")
	s.Stop("ok2") // no-op이어야 함
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_UpdateText(t *testing.T) {
	var buf bytes.Buffer
	s := rich.NewSpinner(&buf)
	s.Start("초기 텍스트")
	s.UpdateText("변경된 텍스트")
	s.Stop("")
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_NilWriter(t *testing.T) {
	// nil Writer → os.Stderr로 대체 (패닉 없음)
	s := rich.NewSpinner(nil)
	s.Start("nil 테스트")
	time.Sleep(10 * time.Millisecond)
	s.Stop("")
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_StartAlreadyRunning(t *testing.T) {
	// 이미 실행 중에 Start 재호출 시 텍스트만 업데이트, goroutine 중복 없음
	var buf bytes.Buffer
	s := rich.NewSpinner(&buf)
	s.Start("첫 번째")
	s.Start("두 번째") // 중복 Start
	s.Stop("")
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_StylesAndPreset(t *testing.T) {
	// 다양한 빌트인 스타일 설정 시 문제 없이 동작하는지 테스트
	styles := []rich.SpinnerStyle{
		rich.SpinnerDefault,
		rich.SpinnerDots,
		rich.SpinnerLine,
		rich.SpinnerCircle,
		rich.SpinnerArrow,
		rich.SpinnerBouncing,
	}

	for _, style := range styles {
		var buf bytes.Buffer
		s := rich.NewSpinner(&buf)
		s.SetStyle(style)
		s.Start("로딩")
		time.Sleep(5 * time.Millisecond)
		s.Stop("완료")
	}
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_TerminalAnimateRace(t *testing.T) {
	// isTerminal()은 *os.File이면서 문자 장치(ModeCharDevice)일 때만 true를
	// 반환한다. bytes.Buffer를 쓰는 다른 테스트들은 이 조건을 만족하지 않아
	// animate() goroutine이 아예 실행되지 않으므로, 스피너의 가장 중요한 실행
	// 경로(실제 터미널에서의 애니메이션)가 테스트 커버리지 밖에 있었다.
	// /dev/null은 문자 장치이므로 이를 이용해 animate() goroutine을 실제로
	// 띄워 -race로 s.done 필드 접근에 대한 데이터 레이스를 검증한다.
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("%s 열기 실패, 스킵: %v", os.DevNull, err)
	}
	defer f.Close()

	s := rich.NewSpinner(f)
	s.SetStyle(rich.SpinnerStyle{Frames: []string{"A", "B"}, Interval: time.Millisecond})
	s.Start("동작 중")
	time.Sleep(20 * time.Millisecond) // animate goroutine이 최소 몇 회 틱 하도록 대기
	s.UpdateText("변경됨")
	s.Stop("완료")
}

// TestSpinner_NoColorToggle Start와 Stop 사이에 NoColor가 바뀌어도 패닉이나
// goroutine 누수 없이 동작하는지 확인합니다. NoColor 전역 변수를 전환하므로
// 다른 테스트와 병렬로 실행하지 않고 t.Cleanup으로 원래 값으로 복원합니다.
func TestSpinner_NoColorToggle(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("%s 열기 실패, 스킵: %v", os.DevNull, err)
	}
	defer f.Close()

	orig := rich.NoColor
	t.Cleanup(func() { rich.NoColor = orig })

	// Start는 비터미널 경로(goroutine 없음), Stop은 컬러 경로 → done이 nil이어도 패닉 없음
	t.Run("Start비터미널_Stop컬러", func(t *testing.T) {
		rich.NoColor = true
		s := rich.NewSpinner(f)
		s.Start("비터미널 시작")
		rich.NoColor = false
		testutil.AssertNotPanics(t, func() { s.Stop("완료") })
	})

	// Start는 컬러 경로(goroutine 생성), Stop은 비터미널 경로 → goroutine이 정상 종료
	t.Run("Start컬러_Stop비터미널", func(t *testing.T) {
		runtime.GC()
		base := runtime.NumGoroutine()
		rich.NoColor = false
		s := rich.NewSpinner(f)
		s.SetStyle(rich.SpinnerStyle{Frames: []string{"A"}, Interval: time.Millisecond})
		s.Start("컬러 시작")
		rich.NoColor = true
		s.Stop("완료")

		deadline := time.Now().Add(2 * time.Second)
		for runtime.NumGoroutine() > base && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		testutil.AssertTruef(t, runtime.NumGoroutine() <= base,
			"Stop 후 animate goroutine이 종료되지 않음 (base=%d, now=%d)", base, runtime.NumGoroutine())
	})
}

// rich.NoColor 전역 변수나 시간 의존 동작을 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_CustomStyle(t *testing.T) {
	// 커스텀 스타일 테스트
	customStyle := rich.SpinnerStyle{
		Frames:   []string{"A", "B", "C"},
		Interval: 2 * time.Millisecond,
	}

	var buf bytes.Buffer
	s := rich.NewSpinner(&buf)
	s.SetStyle(customStyle)
	s.Start("동작")
	time.Sleep(10 * time.Millisecond)
	s.Stop("")
}
