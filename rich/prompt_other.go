//go:build !windows && !linux && !darwin

package rich

import "os"

// linux/darwin/windows 외 플랫폼용 폴백입니다.
// 터미널 에코 제어를 구현하지 않으므로 터미널로 취급하지 않고 일반 입력으로 읽습니다.
func isTerminalFD(fd int) bool {
	return false
}

func readPasswordNoEcho() (string, error) {
	return readLineRaw(getLineReader(os.Stdin))
}
