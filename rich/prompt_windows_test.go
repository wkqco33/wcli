//go:build windows

package rich

import (
	"errors"
	"syscall"
	"testing"
)

// 패키지 레벨 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestReadPasswordNoEcho_에코복원오류반환(t *testing.T) {
	origIsTerm := isTerminalFDFunc
	origGet := getConsoleModeFunc
	origSet := setConsoleModeFunc
	origRead := readPasswordLineFunc
	t.Cleanup(func() {
		isTerminalFDFunc = origIsTerm
		getConsoleModeFunc = origGet
		setConsoleModeFunc = origSet
		readPasswordLineFunc = origRead
	})

	restoreErr := errors.New("restore failed")

	tests := []struct {
		name       string
		restoreErr error
		wantErr    error
	}{
		{name: "정상 복원"},
		{name: "복원 실패 노출", restoreErr: restoreErr, wantErr: restoreErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isTerminalFDFunc = func(int) bool { return true }
			getConsoleModeFunc = func(syscall.Handle, *uint32) error { return nil }
			setCalls := 0
			setConsoleModeFunc = func(syscall.Handle, uint32) error {
				setCalls++
				if setCalls == 1 {
					return nil // 에코 비활성화
				}
				return tt.restoreErr
			}
			readPasswordLineFunc = func() (string, error) { return "secret", nil }

			line, err := readPasswordNoEcho()

			if setCalls != 2 {
				t.Errorf("에코 복원이 호출되어야 함 (setConsoleMode 호출 횟수=%d)", setCalls)
			}
			if line != "secret" {
				t.Errorf("반환된 입력=%q, 기대=%q", line, "secret")
			}
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("복원 오류가 노출되어야 함: got %v", err)
				}
			} else if err != nil {
				t.Errorf("오류가 없어야 하는데 반환됨: %v", err)
			}
		})
	}
}
