package rich

import (
	"bytes"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// detectingWriter는 동시 Write 호출을 감지하는 io.Writer입니다.
// bytes.Buffer처럼 thread-safe하지 않은 writer에 대한 동시 쓰기(데이터 레이스 및
// 완료 메시지 이후 프레임 출력)를 결정적으로 검출하기 위해 사용합니다.
type detectingWriter struct {
	mu         sync.Mutex
	buf        bytes.Buffer
	inWrite    atomic.Bool
	concurrent atomic.Bool
	writes     atomic.Int32
	frameOnce  sync.Once
	frameStart chan struct{}
}

func newDetectingWriter() *detectingWriter {
	return &detectingWriter{frameStart: make(chan struct{})}
}

func (w *detectingWriter) Write(p []byte) (int, error) {
	if !w.inWrite.CompareAndSwap(false, true) {
		w.concurrent.Store(true)
	}
	// animate 프레임 쓰기(STOP 메시지가 아닌 쓰기)가 시작됐음을 알린다.
	if !bytes.Contains(p, []byte("\r\033[K")) {
		w.frameOnce.Do(func() { close(w.frameStart) })
	}
	w.writes.Add(1)
	// Stop()이 animate의 Write 도중에 호출되도록 충분히 오래 붙잡는다.
	time.Sleep(5 * time.Millisecond)
	w.mu.Lock()
	w.buf.Write(p)
	w.mu.Unlock()
	w.inWrite.Store(false)
	return len(p), nil
}

func (w *detectingWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

// 패키지 내부 필드와 시간 의존 동작을 검증하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_Stop는_animate종료후출력(t *testing.T) {
	orig := isTerminalFunc
	t.Cleanup(func() { isTerminalFunc = orig })
	isTerminalFunc = func(io.Writer) bool { return true }

	w := newDetectingWriter()
	s := NewSpinner(w)
	s.SetStyle(SpinnerStyle{Frames: []string{"A", "B"}, Interval: time.Millisecond})
	s.Start("작업 중")

	select {
	case <-w.frameStart:
	case <-time.After(2 * time.Second):
		t.Fatal("animate 프레임 쓰기가 시작되지 않음")
	}

	s.Stop("완료")

	if w.concurrent.Load() {
		t.Error("Stop과 animate가 같은 writer에 동시에 Write함")
	}
	if got := w.String(); !bytes.HasSuffix([]byte(got), []byte("\r\033[K완료\n")) {
		t.Errorf("완료 메시지가 출력의 마지막이 아님: %q", got)
	}

	writesAfterStop := w.writes.Load()
	time.Sleep(20 * time.Millisecond)
	if got := w.writes.Load(); got != writesAfterStop {
		t.Errorf("Stop 반환 이후 animate가 계속 Write함 (before=%d, after=%d)", writesAfterStop, got)
	}
}

// rich.NoColor 전역 변수를 조정하므로 t.Parallel()을 호출하지 않습니다.
func TestSpinner_StartStop반복_고루틴누수없음(t *testing.T) {
	orig := isTerminalFunc
	t.Cleanup(func() { isTerminalFunc = orig })
	isTerminalFunc = func(io.Writer) bool { return true }

	runtime.GC()
	base := runtime.NumGoroutine()

	s := NewSpinner(io.Discard)
	s.SetStyle(SpinnerStyle{Frames: []string{"A"}, Interval: time.Millisecond})
	for i := 0; i < 10; i++ {
		s.Start("작업")
		time.Sleep(2 * time.Millisecond)
		s.Stop("완료")
	}

	// Stop이 animate goroutine 종료를 기다리므로 반복 후에도 남은 goroutine이 없어야 한다.
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if now := runtime.NumGoroutine(); now > base {
		t.Errorf("Stop 후 animate goroutine이 남아 있음 (base=%d, now=%d)", base, now)
	}
}

// TestSpinner_Stop중_Start호출안전 Stop이 완료 메시지를 출력하는 도중 다른 goroutine이 Start를 호출해도
// writer 동시 쓰기나 프레임 뒤늦은 출력이 발생하지 않아야 합니다.
func TestSpinner_Stop중_Start호출안전(t *testing.T) {
	w := newDetectingWriter()
	s := NewSpinner(w)
	origNoColor := NoColor
	NoColor = false
	defer func() { NoColor = origNoColor }()

	s.Start("first")
	<-w.frameStart // animate가 실제로 프레임을 쓰기 시작할 때까지 대기

	done := make(chan struct{})
	go func() {
		s.Start("second")
		close(done)
	}()
	s.Stop("done")
	<-done
	s.Stop("")

	if w.concurrent.Load() {
		t.Error("writer에 대한 동시 Write가 감지되었습니다")
	}
}
