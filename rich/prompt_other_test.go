//go:build !windows && !linux && !darwin

package rich

import (
	"errors"
	"testing"
)

// 패키지 레벨 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestReadPasswordNoEcho_폴백플랫폼(t *testing.T) {
	if isTerminalFD(0) {
		t.Error("폴백 플랫폼에서는 터미널로 취급하지 않아야 함")
	}

	orig := readPasswordLineFunc
	t.Cleanup(func() { readPasswordLineFunc = orig })

	readPasswordLineFunc = func() (string, error) { return "secret", nil }
	line, err := readPasswordNoEcho()
	if err != nil {
		t.Fatalf("오류 없이 입력을 반환해야 함: %v", err)
	}
	if line != "secret" {
		t.Errorf("반환된 입력=%q, 기대=%q", line, "secret")
	}

	readErr := errors.New("read failed")
	readPasswordLineFunc = func() (string, error) { return "", readErr }
	if _, err := readPasswordNoEcho(); !errors.Is(err, readErr) {
		t.Errorf("읽기 오류가 반환되어야 함: got %v", err)
	}
}
