package config_test

import (
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestStoreHookGettersConcurrentWithSetters Store 훅 재설정과 AutoDiscoverConfig/ReadInConfig/Get 호출이
// 동시에 일어나도 데이터 레이스 없이 동작해야 합니다.
func TestStoreHookGettersConcurrentWithSetters(t *testing.T) {
	t.Parallel()

	s := config.NewStore()
	s.SetConfigFile("/virtual/app.json")
	s.AutomaticEnv()

	validHook := func(string) ([]byte, error) {
		return []byte(`{"key":"value"}`), nil
	}
	altHook := func(string) ([]byte, error) {
		return []byte(`{"key":"alt"}`), nil
	}
	missingStat := func(string) (os.FileInfo, error) {
		return nil, errors.New("not found")
	}
	homeDir := func() (string, error) {
		return "/virtual/home", nil
	}
	noEnv := func(string) (string, bool) {
		return "", false
	}

	// goroutine 시작 전에 비블로킹 훅을 먼저 설치해 실제 OS 접근을 배제한다.
	s.SetReadFileFunc(validHook)
	s.SetStatFunc(missingStat)
	s.SetUserHomeDirFunc(homeDir)
	s.SetLookupEnv(noEnv)

	const iterations = 200
	var wg sync.WaitGroup
	errCh := make(chan error, 4)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			if i%2 == 0 {
				s.SetReadFileFunc(validHook)
			} else {
				s.SetReadFileFunc(altHook)
			}
			s.SetStatFunc(missingStat)
			s.SetUserHomeDirFunc(homeDir)
			s.SetLookupEnv(noEnv)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			if err := s.AutoDiscoverConfig("raceapp"); err == nil {
				errCh <- errors.New("파일이 없는데 AutoDiscoverConfig가 성공함")
				return
			}
			if err := s.ReadInConfig(); err != nil {
				errCh <- err
				return
			}
			_ = s.GetString("key")
		}
	}()

	wg.Wait()
	close(errCh)
	for err := range errCh {
		testutil.AssertNoError(t, err, "동시 훅 재설정 중 오류")
	}

	s.SetReadFileFunc(validHook)
	s.SetStatFunc(missingStat)
	testutil.AssertNoError(t, s.ReadInConfig())
	testutil.AssertEqual(t, s.GetString("key"), "value")
}
