package logging

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// internal/testutil은 루트 wcli를 import해 import cycle이 생기므로 raw t.Errorf/t.Fatalf를 유지합니다.

func TestDefaultLogger(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logger := NewDefaultLogger(&buf, LevelInfo, false)

	// Debug should be ignored
	logger.Log(LevelDebug, "debug message %d", 1)
	if buf.Len() > 0 {
		t.Errorf("expected debug to be filtered out, got %q", buf.String())
	}

	// Info should be printed
	logger.Log(LevelInfo, "info message %s", "hello")
	infoOutput := buf.String()
	if !strings.Contains(infoOutput, "[INFO]") || !strings.Contains(infoOutput, "info message hello") {
		t.Errorf("unexpected info output: %q", infoOutput)
	}

	buf.Reset()
	// Error should be printed
	logger.Log(LevelError, "error message")
	errOutput := buf.String()
	if !strings.Contains(errOutput, "[ERROR]") || !strings.Contains(errOutput, "error message") {
		t.Errorf("unexpected error output: %q", errOutput)
	}
}

func TestNoOpLogger(t *testing.T) {
	t.Parallel()
	logger := &NoOpLogger{}
	// Should not panic, should do nothing
	logger.Log(LevelError, "test message")
}

// TestLogLevelString 모든 레벨의 문자열 표현과 미정의 레벨 처리를 검증한다.
func TestLogLevelString(t *testing.T) {
	t.Parallel()
	cases := map[LogLevel]string{
		LevelDebug:    "DEBUG",
		LevelInfo:     "INFO",
		LevelWarn:     "WARN",
		LevelError:    "ERROR",
		LogLevel(999): "UNKNOWN",
	}
	for level, want := range cases {
		if got := level.String(); got != want {
			t.Errorf("LogLevel(%d).String() = %q, 기대 %q", level, got, want)
		}
	}
}

// TestDefaultLoggerMarkup UseMarkup=true 경로(markup())와 WARN 레벨을 검증한다.
func TestDefaultLoggerMarkup(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logger := NewDefaultLogger(&buf, LevelDebug, true)
	logger.Log(LevelWarn, "조심 %d", 7)
	out := buf.String()
	if !strings.Contains(out, "WARN") || !strings.Contains(out, "조심 7") {
		t.Errorf("markup 출력에 WARN/메시지가 없음: %q", out)
	}
	// markup 모드에서는 대괄호가 리터럴로 출력되어야 함 (이스케이프된 \[)
	if !strings.Contains(out, "[WARN]") {
		t.Errorf("markup 모드에서 '[WARN]' 리터럴 기대: %q", out)
	}
}

// TestPackageLevelHelpers Debug/Info/Warn/Error 전역 헬퍼를 검증한다.
// 전역 logger 상태를 교체하므로 t.Parallel을 사용하지 않습니다.
func TestPackageLevelHelpers(t *testing.T) {
	var buf bytes.Buffer
	SetLogger(NewDefaultLogger(&buf, LevelDebug, false))
	defer SetLogger(nil)

	Debug("d%d", 1)
	Info("i%d", 2)
	Warn("w%d", 3)
	Error("e%d", 4)

	out := buf.String()
	for _, want := range []string{"DEBUG", "d1", "INFO", "i2", "WARN", "w3", "ERROR", "e4"} {
		if !strings.Contains(out, want) {
			t.Errorf("전역 헬퍼 출력에 %q 없음: %q", want, out)
		}
	}
}

// 전역 logger 상태를 교체하므로 t.Parallel을 사용하지 않습니다.
func TestGlobalLogger(t *testing.T) {
	var buf bytes.Buffer
	l := NewDefaultLogger(&buf, LevelDebug, false)
	SetLogger(l)

	if GetLogger() != l {
		t.Errorf("SetLogger/GetLogger mismatch")
	}

	GetLogger().Log(LevelDebug, "test global")
	if !strings.Contains(buf.String(), "test global") {
		t.Errorf("global logger did not output properly: %q", buf.String())
	}

	SetLogger(nil)
	if _, ok := GetLogger().(*NoOpLogger); !ok {
		t.Errorf("expected GetLogger to return NoOpLogger after setting nil")
	}
}

// TestGlobalLoggerConcurrentAccess SetLogger와 Debug/Info/Warn/Error(내부적으로
// GetLogger를 거침)를 여러 goroutine에서 동시에 호출해도 데이터 레이스가 없는지
// 확인합니다. config 패키지의 configStore처럼 뮤텍스로 보호되기 전에는 이 테스트를
// `go test -race`로 돌리면 검출됐어야 합니다.
// 전역 logger 상태를 교체하므로 t.Parallel을 사용하지 않습니다.
func TestGlobalLoggerConcurrentAccess(t *testing.T) {
	defer SetLogger(nil)

	// io.Discard는 동시 쓰기에 안전(내부 상태 없이 바이트를 버림)하므로,
	// 이 테스트에서 검출하려는 레이스가 Writer 자체가 아니라 오직
	// SetLogger/GetLogger의 전역 상태 접근에 있도록 한다.
	var wg sync.WaitGroup
	const n = 50

	wg.Add(n * 2)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			SetLogger(NewDefaultLogger(io.Discard, LevelDebug, false))
		}()
		go func(i int) {
			defer wg.Done()
			Debug("goroutine %d", i)
		}(i)
	}
	wg.Wait()
}

// 패키지 전역 nowFunc 훅을 교체하므로 t.Parallel을 사용하지 않습니다.
func TestDefaultLoggerUsesInjectableClock(t *testing.T) {
	oldNow := nowFunc
	nowFunc = func() time.Time {
		return time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	}
	defer func() { nowFunc = oldNow }()

	var buf bytes.Buffer
	logger := NewDefaultLogger(&buf, LevelInfo, false)
	logger.Log(LevelInfo, "clock test")

	if !strings.Contains(buf.String(), "2026-08-01 10:00:00 [INFO] clock test") {
		t.Fatalf("고정 시계가 반영되어야 함: %q", buf.String())
	}
}

func TestLoggerManagerIsolation(t *testing.T) {
	t.Parallel()
	m1 := NewLoggerManager()
	m2 := NewLoggerManager()

	var b1, b2 bytes.Buffer
	m1.SetLogger(NewDefaultLogger(&b1, LevelDebug, false))
	m2.SetLogger(NewDefaultLogger(&b2, LevelDebug, false))

	m1.GetLogger().Log(LevelInfo, "one")
	m2.GetLogger().Log(LevelInfo, "two")

	if !strings.Contains(b1.String(), "one") || strings.Contains(b1.String(), "two") {
		t.Fatalf("m1 로거 격리 실패: %q", b1.String())
	}
	if !strings.Contains(b2.String(), "two") || strings.Contains(b2.String(), "one") {
		t.Fatalf("m2 로거 격리 실패: %q", b2.String())
	}
}

func TestDefaultLogger_SetMinLevel필터링(t *testing.T) {
	t.Parallel()

	// 생성자를 통한 초기화
	var buf bytes.Buffer
	logger := NewDefaultLogger(&buf, LevelError, false)
	logger.Log(LevelInfo, "무시됨")
	if buf.Len() != 0 {
		t.Fatalf("초기 레벨(LevelError)에서 Info가 출력되면 안 됨: %q", buf.String())
	}

	logger.SetMinLevel(LevelDebug)
	logger.Log(LevelDebug, "디버그 출력")
	if !strings.Contains(buf.String(), "디버그 출력") {
		t.Fatalf("SetMinLevel(LevelDebug) 후 Debug가 출력되어야 함: %q", buf.String())
	}

	// 구조체 리터럴로 생성한 호환 경로
	var literalBuf bytes.Buffer
	literal := &DefaultLogger{Writer: &literalBuf, MinLevel: LevelError}
	literal.Log(LevelInfo, "무시됨")
	if literalBuf.Len() != 0 {
		t.Fatalf("구조체 리터럴 MinLevel이 존중되어야 함: %q", literalBuf.String())
	}
}

func TestDefaultLogger_SetMinLevel과Log_동시호출(t *testing.T) {
	t.Parallel()

	logger := NewDefaultLogger(io.Discard, LevelInfo, false)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if (i+j)%2 == 0 {
					logger.SetMinLevel(LevelDebug)
				} else {
					logger.SetMinLevel(LevelError)
				}
			}
		}(i)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				logger.Log(LevelDebug, "동시 로그 %d", j)
			}
		}()
	}
	wg.Wait()
}

func TestLoggerManager_SetLogger타입드nil대체(t *testing.T) {
	t.Parallel()

	m := NewLoggerManager()

	var typedNil *DefaultLogger
	m.SetLogger(typedNil)
	if _, ok := m.GetLogger().(*NoOpLogger); !ok {
		t.Fatalf("typed-nil 로거는 NoOpLogger로 대체되어야 함: %T", m.GetLogger())
	}

	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		m.GetLogger().Log(LevelInfo, "패닉 없이 무시")
	}()
	if panicked {
		t.Error("typed-nil 대체 후 Log 호출에서 패닉이 발생함")
	}

	var typedNilCustom *nilTestLogger
	m.SetLogger(typedNilCustom)
	if _, ok := m.GetLogger().(*NoOpLogger); !ok {
		t.Fatalf("임의 타입의 typed-nil 로거도 NoOpLogger로 대체되어야 함: %T", m.GetLogger())
	}
}

type nilTestLogger struct{}

func (*nilTestLogger) Log(level LogLevel, format string, args ...any) {}
