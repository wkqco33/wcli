package wcli

import (
	"fmt"
	"strings"
)

// FlagError 플래그 파싱 또는 존재하지 않는 플래그 등 플래그 입력 구문 오류를 나타냅니다.
type FlagError struct {
	FlagName    string
	CommandName string
	Err         error
}

// Error FlagError의 에러 메시지를 반환합니다.
func (e *FlagError) Error() string {
	if e.CommandName != "" {
		return fmt.Sprintf("command %q flag --%s: %v", e.CommandName, e.FlagName, e.Err)
	}
	return fmt.Sprintf("flag --%s: %v", e.FlagName, e.Err)
}

// Unwrap 원인 에러를 반환합니다.
func (e *FlagError) Unwrap() error {
	return e.Err
}

// ValidationError 필수 플래그 누락 또는 사용자 정의 검증(SetValidation) 실패 오류를 나타냅니다.
type ValidationError struct {
	FlagName    string
	CommandName string
	Err         error
}

// Error ValidationError의 에러 메시지를 반환합니다.
func (e *ValidationError) Error() string {
	if e.CommandName != "" {
		return fmt.Sprintf("command %q flag --%s validation failed: %v", e.CommandName, e.FlagName, e.Err)
	}
	return fmt.Sprintf("flag --%s validation failed: %v", e.FlagName, e.Err)
}

// Unwrap 원인 에러를 반환합니다.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// CommandError 명령어 자체의 실행(예: Run 함수 부재) 또는 훅 실행 오류를 나타냅니다.
type CommandError struct {
	CommandName string
	Err         error
}

// Error CommandError의 에러 메시지를 반환합니다.
func (e *CommandError) Error() string {
	if e.CommandName != "" {
		return fmt.Sprintf("command %q execution error: %v", e.CommandName, e.Err)
	}
	return fmt.Sprintf("command execution error: %v", e.Err)
}

// Unwrap 원인 에러를 반환합니다.
func (e *CommandError) Unwrap() error {
	return e.Err
}

// ConfigError 설정 로드, 파싱, 바인딩 오류를 나타냅니다.
type ConfigError struct {
	Path       string
	ConfigType string
	Key        string
	Err        error
}

// Error ConfigError의 에러 메시지를 반환합니다.
func (e *ConfigError) Error() string {
	var parts []string
	if e.Path != "" {
		parts = append(parts, fmt.Sprintf("file %q", e.Path))
	}
	if e.ConfigType != "" {
		parts = append(parts, fmt.Sprintf("type %q", e.ConfigType))
	}
	if e.Key != "" {
		parts = append(parts, fmt.Sprintf("key %q", e.Key))
	}
	if len(parts) > 0 {
		return fmt.Sprintf("config error (%s): %v", strings.Join(parts, ", "), e.Err)
	}
	return fmt.Sprintf("config error: %v", e.Err)
}

// Unwrap 원인 에러를 반환합니다.
func (e *ConfigError) Unwrap() error {
	return e.Err
}
