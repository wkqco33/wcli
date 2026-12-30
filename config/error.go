package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// 호출자가 설정 로드 실패 원인을 분기할 수 있도록 하는 센티널 에러입니다.
var (
	// ErrParse 설정 파일 구문/파싱 실패를 나타냅니다.
	ErrParse = errors.New("parse error")
	// ErrUnsupportedType 지원하지 않는 설정 형식 또는 확장자를 나타냅니다.
	ErrUnsupportedType = errors.New("unsupported config type")
)

// Error 설정 로드 과정의 실패를 작업(Op), 파일 경로(Path), 설정 형식(Type) 컨텍스트와 함께 나타냅니다.
type Error struct {
	Op   string
	Path string
	Type string
	Err  error
}

// Error 작업/경로/형식 컨텍스트와 원인을 포함한 메시지를 반환합니다.
func (e *Error) Error() string {
	msg := e.Op
	if msg == "" {
		msg = "config error"
	}
	var attrs []string
	if e.Path != "" {
		attrs = append(attrs, fmt.Sprintf("file %q", e.Path))
	}
	if e.Type != "" {
		attrs = append(attrs, fmt.Sprintf("type %q", e.Type))
	}
	if len(attrs) > 0 {
		msg += " (" + strings.Join(attrs, ", ") + ")"
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

// Unwrap 원인 에러를 반환해 errors.Is/As 분기를 지원합니다.
func (e *Error) Unwrap() error {
	return e.Err
}

// parseError 파싱 실패를 ErrParse와 경로/형식 컨텍스트로 감쌉니다.
func parseError(op, path, configType string, err error) error {
	return &Error{
		Op:   op,
		Path: path,
		Type: configType,
		Err:  fmt.Errorf("%w: %w", ErrParse, err),
	}
}

// configTypeFromPath 확장자에서 설정 형식 이름을 정규화해 반환합니다(".yaml" -> "yaml").
func configTypeFromPath(path string) string {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	if ext == "" {
		return "unknown"
	}
	return ext
}
