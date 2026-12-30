package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

// stubFileFuncs 패키지 수준 I/O 주입 함수를 안전한 기본값(파일 없음)으로 대체하고
// 테스트 종료 시 원래 값으로 복원합니다. os.Chdir 없이 경로 분기를 검증할 수 있습니다.
func stubFileFuncs(t *testing.T) {
	t.Helper()
	origStat, origRead, origWrite, origOpen := statFileFunc, readFileFunc, writeFileFunc, openFileFunc
	t.Cleanup(func() {
		statFileFunc, readFileFunc, writeFileFunc, openFileFunc = origStat, origRead, origWrite, origOpen
	})
	statFileFunc = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	readFileFunc = func(string) ([]byte, error) { return nil, os.ErrNotExist }
	writeFileFunc = func(string, []byte, os.FileMode) error { return nil }
	openFileFunc = func(string) (*os.File, error) { return nil, os.ErrNotExist }
}

func findCheckResult(results []checkResult, name string) (checkResult, bool) {
	for _, r := range results {
		if r.Name == name {
			return r, true
		}
	}
	return checkResult{}, false
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestRunDoctor_주입된IO와잘못된replace경로(t *testing.T) {
	stubFileFuncs(t)

	statFileFunc = func(name string) (os.FileInfo, error) {
		if name == "main.go" {
			return nil, nil
		}
		return nil, os.ErrNotExist
	}
	readFileFunc = func(name string) ([]byte, error) {
		switch name {
		case "go.mod":
			return []byte("module myapp\nrequire github.com/wkqco33/wcli v0.0.0\nreplace github.com/wkqco33/wcli => ./broken\n"), nil
		case "main.go":
			return []byte("package main\n// wcli:commands\n"), nil
		}
		return nil, os.ErrNotExist
	}

	results := runDoctor()

	mainRow, ok := findCheckResult(results, "main.go 존재")
	testutil.AssertTrue(t, ok)
	testutil.AssertEqual(t, mainRow.Status, "ok")

	goModRow, ok := findCheckResult(results, "go.mod 존재")
	testutil.AssertTrue(t, ok)
	testutil.AssertEqual(t, goModRow.Status, "ok")

	replaceRow, ok := findCheckResult(results, "replace 경로 유효성")
	testutil.AssertTrue(t, ok, "replace 경로 유효성 행이 있어야 함")
	testutil.AssertEqual(t, replaceRow.Status, "fail")
	testutil.AssertContains(t, replaceRow.Detail, "./broken")
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestRunDoctor_권한오류는파일없음과구분(t *testing.T) {
	t.Run("main.go stat 권한 오류", func(t *testing.T) {
		stubFileFuncs(t)
		statFileFunc = func(name string) (os.FileInfo, error) { return nil, os.ErrPermission }
		readFileFunc = func(name string) ([]byte, error) {
			if name == "go.mod" {
				return []byte("module myapp\n"), nil
			}
			return nil, os.ErrNotExist
		}

		row, ok := findCheckResult(runDoctor(), "main.go 존재")
		testutil.AssertTrue(t, ok)
		testutil.AssertEqual(t, row.Status, "fail")
		testutil.AssertContains(t, row.Detail, "permission denied")
		testutil.AssertNotContains(t, row.Detail, "없음")
	})

	t.Run("go.mod 읽기 권한 오류", func(t *testing.T) {
		stubFileFuncs(t)
		statFileFunc = func(name string) (os.FileInfo, error) {
			if name == "main.go" {
				return nil, nil
			}
			return nil, os.ErrNotExist
		}
		readFileFunc = func(name string) ([]byte, error) {
			if name == "go.mod" {
				return nil, os.ErrPermission
			}
			return nil, os.ErrNotExist
		}

		row, ok := findCheckResult(runDoctor(), "go.mod 존재")
		testutil.AssertTrue(t, ok)
		testutil.AssertEqual(t, row.Status, "fail")
		testutil.AssertContains(t, row.Detail, "permission denied")
		testutil.AssertNotContains(t, row.Detail, "go.mod 없음")
	})

	t.Run("replace 경로 stat 권한 오류", func(t *testing.T) {
		stubFileFuncs(t)
		statFileFunc = func(name string) (os.FileInfo, error) {
			if name == "main.go" {
				return nil, nil
			}
			return nil, os.ErrPermission
		}
		readFileFunc = func(name string) ([]byte, error) {
			if name == "go.mod" {
				return []byte("module myapp\nrequire github.com/wkqco33/wcli v0.0.0\nreplace github.com/wkqco33/wcli => ./locked\n"), nil
			}
			return nil, os.ErrNotExist
		}

		row, ok := findCheckResult(runDoctor(), "replace 경로 유효성")
		testutil.AssertTrue(t, ok)
		testutil.AssertEqual(t, row.Status, "fail")
		testutil.AssertContains(t, row.Detail, "permission denied")
		testutil.AssertNotContains(t, row.Detail, "찾을 수 없습니다")
	})
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestBuildAddCmd_권한오류전파(t *testing.T) {
	stubFileFuncs(t)
	statFileFunc = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }

	err := buildAddCmd().Execute([]string{"create"})
	testutil.AssertErrorIs(t, err, os.ErrPermission)
	testutil.AssertNotContains(t, err.Error(), "루트 디렉토리가 아닙니다")
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestInjectCommandToMain_읽기오류래핑(t *testing.T) {
	stubFileFuncs(t)
	errRead := errors.New("read boom")
	readFileFunc = func(string) ([]byte, error) { return nil, errRead }

	err := injectCommandToMain("CreateCmd")
	testutil.AssertErrorIs(t, err, errRead)
	testutil.AssertContains(t, err.Error(), "main.go")
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestRenderToFile_템플릿에러분기(t *testing.T) {
	t.Run("파싱 오류", func(t *testing.T) {
		stubFileFuncs(t)
		err := renderToFile("x.go", "{{", initData{})
		testutil.AssertError(t, err)
		testutil.AssertContains(t, err.Error(), "템플릿 파싱 에러")
	})

	t.Run("실행 오류", func(t *testing.T) {
		stubFileFuncs(t)
		err := renderToFile("x.go", "{{.NoSuchField}}", initData{})
		testutil.AssertError(t, err)
		testutil.AssertContains(t, err.Error(), "템플릿 실행 에러")
	})

	t.Run("기록 오류", func(t *testing.T) {
		stubFileFuncs(t)
		errWrite := errors.New("write boom")
		writeFileFunc = func(string, []byte, os.FileMode) error { return errWrite }

		err := renderToFile("x.go", "ok", initData{})
		testutil.AssertErrorIs(t, err, errWrite)
		testutil.AssertContains(t, err.Error(), "파일 기록 에러")
	})
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestDetectWcliPath_스캐너오류(t *testing.T) {
	stubFileFuncs(t)

	f, err := os.CreateTemp(t.TempDir(), "gitmodules-*")
	testutil.AssertNoError(t, err)
	defer f.Close()
	// bufio.Scanner 기본 토큰 상한(64KB)을 초과하는 줄을 넣어 scanner.Err 경로를 검증한다.
	_, err = f.WriteString("[submodule \"wcli\"]\npath = " + strings.Repeat("a", 70000) + "\n")
	testutil.AssertNoError(t, err)
	_, err = f.Seek(0, 0)
	testutil.AssertNoError(t, err)

	openFileFunc = func(string) (*os.File, error) { return f, nil }

	_, err = detectWcliPath(".")
	testutil.AssertError(t, err)
	testutil.AssertErrorIs(t, err, bufio.ErrTooLong)
	testutil.AssertContains(t, err.Error(), ".gitmodules 읽기 오류")
}

// 패키지 레벨 I/O 훅 변수를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestExitCode_오류유형별종료코드(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "오류 없음", err: nil, want: 0},
		{name: "FlagError", err: &wcli.FlagError{FlagName: "unknown", Err: errors.New("unknown flag")}, want: 2},
		{name: "ValidationError", err: &wcli.ValidationError{FlagName: "name", Err: errors.New("required")}, want: 2},
		{name: "래핑된 FlagError", err: fmt.Errorf("context: %w", &wcli.FlagError{FlagName: "x", Err: errors.New("bad")}), want: 2},
		{name: "래핑된 ValidationError", err: fmt.Errorf("context: %w", &wcli.ValidationError{FlagName: "y", Err: errors.New("bad")}), want: 2},
		{name: "알 수 없는 커맨드", err: &wcli.CommandError{CommandName: "app", Err: wcli.ErrCommandNotFound}, want: 2},
		{name: "일반 오류", err: errors.New("boom"), want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, exitCode(tt.err), tt.want)
		})
	}
}
