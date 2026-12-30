package config_test

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestWatchConfigStopsPreviousWatcher WatchConfig를 다시 호출하면 이전 감시자가 중단되어
// 콜백이 중복 호출되지 않아야 합니다.
func TestWatchConfigStopsPreviousWatcher(t *testing.T) {
	resetConfigState(t)
	t.Cleanup(config.StopWatching)

	path := filepath.Join(t.TempDir(), "config.json")
	testutil.AssertNoError(t, os.WriteFile(path, []byte(`{"key":"v1"}`), 0644))
	config.SetConfigFile(path)
	config.SetConfigType("json")
	testutil.AssertNoError(t, config.ReadInConfig())

	var firstCalls, secondCalls atomic.Int32
	secondCh := make(chan struct{}, 8)

	testutil.AssertNoError(t, config.WatchConfig(10*time.Millisecond, func() {
		firstCalls.Add(1)
	}))
	testutil.AssertNoError(t, config.WatchConfig(10*time.Millisecond, func() {
		secondCalls.Add(1)
		select {
		case secondCh <- struct{}{}:
		default:
		}
	}))

	// 감시자 goroutine이 기준 modtime을 캡처하기 전에 파일이 바뀌는 경합을 피하기 위해
	// 서로 다른 modtime으로 변경을 반복하며 제한 시간 안에 콜백을 기다린다.
	gotSecond := false
	deadline := time.Now().Add(2 * time.Second)
	for attempt := 1; !gotSecond && time.Now().Before(deadline); attempt++ {
		modTime := time.Now().Add(time.Duration(attempt) * time.Second)
		testutil.AssertNoError(t, os.WriteFile(path, []byte(`{"key":"v2"}`), 0644))
		testutil.AssertNoError(t, os.Chtimes(path, modTime, modTime))
		select {
		case <-secondCh:
			gotSecond = true
		case <-time.After(100 * time.Millisecond):
		}
	}
	testutil.AssertTrue(t, gotSecond, "새 감시자의 콜백이 호출되지 않음")

	settleDeadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(settleDeadline) {
		if got := firstCalls.Load(); got != 0 {
			t.Fatalf("이전 감시자의 콜백이 호출됨: %d회", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
	testutil.AssertEqual(t, firstCalls.Load(), int32(0))
	testutil.AssertTrue(t, secondCalls.Load() >= 1, "새 감시자 콜백이 최소 한 번 호출되어야 함")
}
