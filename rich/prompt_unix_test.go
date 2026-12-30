//go:build linux || darwin

package rich

import (
	"errors"
	"syscall"
	"testing"
)

// 패키지 레벨 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestReadPasswordNoEcho_에코복원오류반환(t *testing.T) {
	origIsTerm, origGet, origSet, origRead := isTerminalFDFunc, getTermiosFunc, setTermiosFunc, readPasswordLineFunc
	t.Cleanup(func() {
		isTerminalFDFunc, getTermiosFunc, setTermiosFunc, readPasswordLineFunc = origIsTerm, origGet, origSet, origRead
	})

	restoreErr := errors.New("restore failed")
	readErr := errors.New("read failed")

	tests := []struct {
		name       string
		readLine   string
		readErr    error
		restoreErr error
		wantLine   string
	}{
		{
			name:     "정상 복원",
			readLine: "secret",
			wantLine: "secret",
		},
		{
			name:       "복원 실패만 발생",
			readLine:   "secret",
			restoreErr: restoreErr,
			wantLine:   "secret",
		},
		{
			name:       "읽기 실패와 복원 실패를 모두 보존",
			readErr:    readErr,
			restoreErr: restoreErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isTerminalFDFunc = func(int) bool { return true }
			getTermiosFunc = func(int) (*syscall.Termios, error) { return &syscall.Termios{}, nil }
			setCalls := 0
			setTermiosFunc = func(int, *syscall.Termios) error {
				setCalls++
				if setCalls == 1 {
					return nil // 에코 비활성화
				}
				return tt.restoreErr
			}
			readPasswordLineFunc = func() (string, error) { return tt.readLine, tt.readErr }

			line, err := readPasswordNoEcho()

			if setCalls != 2 {
				t.Errorf("에코 복원이 호출되어야 함 (setTermios 호출 횟수=%d)", setCalls)
			}
			if line != tt.wantLine {
				t.Errorf("반환된 입력=%q, 기대=%q", line, tt.wantLine)
			}
			if tt.readErr != nil && !errors.Is(err, tt.readErr) {
				t.Errorf("읽기 오류가 보존되어야 함: got %v", err)
			}
			if tt.restoreErr != nil && !errors.Is(err, tt.restoreErr) {
				t.Errorf("복원 오류가 노출되어야 함: got %v", err)
			}
			if tt.readErr == nil && tt.restoreErr == nil && err != nil {
				t.Errorf("오류가 없어야 하는데 반환됨: %v", err)
			}
		})
	}
}
