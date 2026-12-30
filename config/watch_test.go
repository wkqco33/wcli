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

// newWatchedStore 테스트용 Store를 만들고 config.json 내용을 로드합니다.
func newWatchedStore(t *testing.T, content string) (*config.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	testutil.AssertNoError(t, os.WriteFile(path, []byte(content), 0644))
	s := config.NewStore()
	s.SetConfigFile(path)
	s.SetConfigType("json")
	testutil.AssertNoError(t, s.ReadInConfig())
	t.Cleanup(s.StopWatching)
	return s, path
}

// triggerWriteUntilEvent 파일을 서로 다른 미래 modtime으로 반복 기록하며 기대한 콜백을 기다립니다.
// 감시자 goroutine이 기준 modtime을 캡처하기 전에 파일이 바뀌는 경합을 피하기 위해 반복 기록합니다.
func triggerWriteUntilEvent(t *testing.T, path string, content []byte, events <-chan error, wantNil bool, timeout time.Duration) error {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for attempt := 1; time.Now().Before(deadline); attempt++ {
		modTime := time.Now().Add(time.Duration(attempt) * time.Second)
		testutil.AssertNoError(t, os.WriteFile(path, content, 0644))
		testutil.AssertNoError(t, os.Chtimes(path, modTime, modTime))
		select {
		case err := <-events:
			if (err == nil) == wantNil {
				return err
			}
		case <-time.After(100 * time.Millisecond):
		}
	}
	testutil.AssertTruef(t, false, "기대한 콜백(wantNil=%v)이 제한 시간 안에 호출되지 않음", wantNil)
	return nil
}

// TestStoreWatchConfigStopsPreviousWatcher WatchConfig를 다시 호출하면 이전 감시자가 중단되어
// 콜백이 중복 호출되지 않아야 합니다.
func TestStoreWatchConfigStopsPreviousWatcher(t *testing.T) {
	t.Parallel()

	s, path := newWatchedStore(t, `{"key":"v1"}`)

	var firstCalls, secondCalls atomic.Int32
	events := make(chan error, 8)

	testutil.AssertNoError(t, s.WatchConfig(10*time.Millisecond, func(error) {
		firstCalls.Add(1)
	}))
	testutil.AssertNoError(t, s.WatchConfig(10*time.Millisecond, func(err error) {
		secondCalls.Add(1)
		select {
		case events <- err:
		default:
		}
	}))

	triggerWriteUntilEvent(t, path, []byte(`{"key":"v2"}`), events, true, 2*time.Second)
	testutil.AssertEqual(t, s.GetString("key"), "v2")

	settleDeadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(settleDeadline) {
		got := firstCalls.Load()
		testutil.AssertEqualf(t, got, int32(0), "이전 감시자의 콜백이 호출됨")
		time.Sleep(10 * time.Millisecond)
	}
	testutil.AssertEqual(t, firstCalls.Load(), int32(0))
	testutil.AssertTrue(t, secondCalls.Load() >= 1, "새 감시자 콜백이 최소 한 번 호출되어야 함")
}

// TestStoreWatchConfigReportsReloadError 파일이 손상되면 콜백이 비-nil 에러를 받고 기존 설정을 유지하며,
// 정상 파일로 복구되면 nil 에러를 받아야 합니다.
func TestStoreWatchConfigReportsReloadError(t *testing.T) {
	t.Parallel()

	s, path := newWatchedStore(t, `{"key":"v1"}`)

	events := make(chan error, 8)
	testutil.AssertNoError(t, s.WatchConfig(10*time.Millisecond, func(err error) {
		select {
		case events <- err:
		default:
		}
	}))

	errEvent := triggerWriteUntilEvent(t, path, []byte(`{"key":`), events, false, 2*time.Second)
	testutil.AssertErrorIs(t, errEvent, config.ErrParse)
	testutil.AssertEqual(t, s.GetString("key"), "v1", "리로드 실패 시 기존 설정이 유지되어야 함")

	triggerWriteUntilEvent(t, path, []byte(`{"key":"v2"}`), events, true, 2*time.Second)
	testutil.AssertEqual(t, s.GetString("key"), "v2")
}

// TestStoreWatchConfigIsolation 두 Store의 감시자가 서로 독립적으로 동작해야 합니다.
func TestStoreWatchConfigIsolation(t *testing.T) {
	t.Parallel()

	s1, path1 := newWatchedStore(t, `{"key":"one"}`)
	s2, path2 := newWatchedStore(t, `{"key":"two"}`)

	events1 := make(chan error, 8)
	events2 := make(chan error, 8)
	testutil.AssertNoError(t, s1.WatchConfig(10*time.Millisecond, func(err error) {
		select {
		case events1 <- err:
		default:
		}
	}))
	testutil.AssertNoError(t, s2.WatchConfig(10*time.Millisecond, func(err error) {
		select {
		case events2 <- err:
		default:
		}
	}))

	// s2 감시자를 시작해도 s1 감시자가 중단되지 않아야 한다.
	triggerWriteUntilEvent(t, path1, []byte(`{"key":"one-updated"}`), events1, true, 2*time.Second)
	testutil.AssertEqual(t, s1.GetString("key"), "one-updated")
	testutil.AssertEqual(t, s2.GetString("key"), "two")

	// s2 감시자는 s2 파일만 감시해야 한다.
	triggerWriteUntilEvent(t, path2, []byte(`{"key":"two-updated"}`), events2, true, 2*time.Second)
	testutil.AssertEqual(t, s2.GetString("key"), "two-updated")
	testutil.AssertEqual(t, s1.GetString("key"), "one-updated")
}
