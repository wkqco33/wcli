//go:build linux || darwin

package rich

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	getTermiosFunc = getTermios
	setTermiosFunc = setTermios
)

// readPasswordNoEcho 터미널 에코 없이 비밀번호를 읽습니다.
// 터미널이 아니면 일반 입력으로 폴백합니다.
// 에코 비활성화 후에는 읽기 실패 여부와 무관하게 복원을 defer로 보장하고,
// 복원 오류를 읽기 오류와 함께 반환합니다.
func readPasswordNoEcho() (line string, err error) {
	fd := int(os.Stdin.Fd())
	if !isTerminalFDFunc(fd) {
		return readPasswordLineFunc()
	}

	termios, err := getTermiosFunc(fd)
	if err != nil {
		return readPasswordLineFunc()
	}

	newTermios := *termios
	newTermios.Lflag &^= syscall.ECHO
	if err := setTermiosFunc(fd, &newTermios); err != nil {
		return readPasswordLineFunc()
	}

	defer func() {
		if restoreErr := setTermiosFunc(fd, termios); restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("terminal echo restore failed: %w", restoreErr))
		}
		fmt.Fprintln(os.Stderr)
	}()

	return readPasswordLineFunc()
}

func isTerminalFD(fd int) bool {
	var termios syscall.Termios
	_, _, err := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), ioctlGetTermios, uintptr(unsafe.Pointer(&termios)), 0, 0, 0)
	return err == 0
}

func getTermios(fd int) (*syscall.Termios, error) {
	var termios syscall.Termios
	_, _, err := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), ioctlGetTermios, uintptr(unsafe.Pointer(&termios)), 0, 0, 0)
	if err != 0 {
		return nil, err
	}
	return &termios, nil
}

func setTermios(fd int, termios *syscall.Termios) error {
	_, _, err := syscall.Syscall6(syscall.SYS_IOCTL, uintptr(fd), ioctlSetTermios, uintptr(unsafe.Pointer(termios)), 0, 0, 0)
	if err != 0 {
		return err
	}
	return nil
}
