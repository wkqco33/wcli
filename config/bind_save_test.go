package config

import (
	"errors"
	"testing"
)

// internal/testutil은 루트 wcli를 import해 import cycle이 생기므로 raw t.Errorf/t.Fatalf를 유지합니다.

// failingCloser Close에서 지정한 에러를 반환하는 테스트용 writer입니다.
type failingCloser struct {
	err error
}

func (f failingCloser) Close() error {
	return f.err
}

// TestCloseFilePromotesCloseError saveYAML/saveTOML/saveDotEnv는 os.Create로 실제 파일을 열기 때문에
// Close 실패를 주입할 수 없어, 지연 Close 에러 승격을 담당하는 closeFile 래퍼를 직접 검증합니다.
// (internal/testutil은 루트 wcli를 import하므로 package config 테스트에서는 import cycle이 발생한다.)
func TestCloseFilePromotesCloseError(t *testing.T) {
	t.Parallel()

	closeErr := errors.New("close failed")
	var err error
	func() {
		defer closeFile(failingCloser{err: closeErr}, &err)
	}()

	if !errors.Is(err, closeErr) {
		t.Fatalf("Close 에러가 승격되어야 함: got=%v want=%v", err, closeErr)
	}
}

// TestCloseFilePreservesWriteError 쓰기 에러가 이미 있으면 Close 에러보다 기존 에러를 우선해 반환해야 합니다.
func TestCloseFilePreservesWriteError(t *testing.T) {
	t.Parallel()

	writeErr := errors.New("write failed")
	closeErr := errors.New("close failed")
	err := writeErr
	func() {
		defer closeFile(failingCloser{err: closeErr}, &err)
	}()

	if !errors.Is(err, writeErr) {
		t.Fatalf("기존 쓰기 에러가 유지되어야 함: got=%v want=%v", err, writeErr)
	}
	if errors.Is(err, closeErr) {
		t.Fatalf("기존 에러가 있으면 Close 에러가 덮어쓰면 안 됨: %v", err)
	}
}
