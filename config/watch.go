package config

import (
	"fmt"
	"os"
	"time"
)

// WatchConfig 전역 저장소의 설정 파일 변경을 폴링 방식으로 감시합니다.
// 이미 실행 중인 감시가 있으면 중단 후 새로 시작합니다.
func WatchConfig(interval time.Duration, callback OnConfigChange) error {
	return globalStore.WatchConfig(interval, callback)
}

// StopWatching 전역 저장소의 설정 파일 감시를 중단합니다.
func StopWatching() {
	globalStore.StopWatching()
}

// WatchConfig 설정 파일 변경을 폴링 방식으로 감시합니다.
// 변경이 감지되면 이 Store의 ReloadConfig()를 다시 호출하고 결과 에러와 함께 callback을 실행합니다.
// interval이 0이면 기본값 2초를 사용합니다.
// 이미 실행 중인 감시가 있으면 중단 후 새로 시작합니다.
func (s *Store) WatchConfig(interval time.Duration, callback OnConfigChange) error {
	s.state.watchMu.Lock()
	defer s.state.watchMu.Unlock()

	if s.state.watchRunning {
		close(s.state.watchStop)
		s.state.watchRunning = false
	}

	s.state.mu.RLock()
	configPath := s.state.configPath
	s.state.mu.RUnlock()

	if configPath == "" {
		return &Error{Op: "watch config", Err: fmt.Errorf("config file path is not set")}
	}

	if interval <= 0 {
		interval = 2 * time.Second
	}

	stopCh := make(chan struct{})
	s.state.watchStop = stopCh
	s.state.watchRunning = true

	go func() {
		lastMod := getFileModTime(configPath)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				select {
				case <-stopCh:
					return
				default:
				}
				if mod := getFileModTime(configPath); mod != lastMod {
					lastMod = mod
					err := s.ReloadConfig()
					if callback != nil {
						callback(err)
					}
				}
			}
		}
	}()

	return nil
}

// StopWatching 설정 파일 감시를 중단합니다.
func (s *Store) StopWatching() {
	s.state.watchMu.Lock()
	defer s.state.watchMu.Unlock()
	if s.state.watchRunning {
		close(s.state.watchStop)
		s.state.watchRunning = false
	}
}

func getFileModTime(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}
