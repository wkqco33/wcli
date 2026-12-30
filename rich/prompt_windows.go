//go:build windows

package rich

import (
	"fmt"
	"os"
	"syscall"
)

// enableEchoInput Windows 콘솔 입력 모드의 ENABLE_ECHO_INPUT 플래그
const enableEchoInput = 0x0004

func isTerminalFD(fd int) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(fd), &mode) == nil
}

// setConsoleMode SetConsoleMode는 syscall 패키지에 노출되어 있지 않아 kernel32에서 직접 호출합니다.
func setConsoleMode(handle syscall.Handle, mode uint32) error {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")
	r1, _, err := proc.Call(uintptr(handle), uintptr(mode))
	if r1 == 0 {
		if err != nil && err != syscall.Errno(0) {
			return err
		}
		return syscall.EINVAL
	}
	return nil
}

// readPasswordNoEcho Windows 콘솔에서 ENABLE_ECHO_INPUT을 끄고 비밀번호를 읽습니다.
// 콘솔이 아니거나 모드 변경에 실패하면 일반 입력으로 폴백합니다.
func readPasswordNoEcho() (string, error) {
	in := os.Stdin
	fd := int(in.Fd())
	if !isTerminalFD(fd) {
		return readLineRaw(getLineReader(in))
	}

	handle := syscall.Handle(fd)
	var origMode uint32
	if err := syscall.GetConsoleMode(handle, &origMode); err != nil {
		return readLineRaw(getLineReader(in))
	}
	if err := setConsoleMode(handle, origMode&^enableEchoInput); err != nil {
		return readLineRaw(getLineReader(in))
	}

	line, err := readLineRaw(getLineReader(in))

	// 에코 설정을 원래대로 복원하고 줄바꿈을 출력합니다.
	setConsoleMode(handle, origMode)
	fmt.Fprintln(os.Stderr)

	return line, err
}
