// Package logging provides lightweight, structured console logging with dynamic level control and markup support.
package logging

import (
	"fmt"
	"io"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wkqco33/wcli/rich"
)

// LogLevel 로그 레벨을 나타내는 정수 타입
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

// String 로그 레벨의 문자열 표현을 반환합니다.
func (l LogLevel) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// markup rich 마크업이 적용된 로그 레벨 문자열을 반환합니다.
func (l LogLevel) markup() string {
	switch l {
	case LevelDebug:
		return "[dim]DEBUG[/dim]"
	case LevelInfo:
		return "[blue]INFO[/blue]"
	case LevelWarn:
		return "[yellow]WARN[/yellow]"
	case LevelError:
		return "[red][bold]ERROR[/bold][/red]"
	default:
		return l.String()
	}
}

// Logger wcli 내부 및 애플리케이션 실행 중 로그를 기록하는 인터페이스
type Logger interface {
	Log(level LogLevel, format string, args ...any)
}

// DefaultLogger 기본 콘솔/출력 로거 구현체
// MinLevel은 생성/구조체 리터럴 초기화용으로만 사용하고, 실행 중 변경은
// SetMinLevel(동시 호출 안전)을 사용하세요. Log는 SetMinLevel이 한 번이라도
// 호출됐으면 원자적으로 저장된 값을, 아니면 이 필드를 읽습니다.
type DefaultLogger struct {
	Writer    io.Writer
	MinLevel  LogLevel
	UseMarkup bool

	minLevel atomic.Int32
	levelSet atomic.Bool
}

var nowFunc = time.Now

// NewDefaultLogger 새 DefaultLogger 인스턴스를 생성합니다.
func NewDefaultLogger(w io.Writer, minLevel LogLevel, useMarkup bool) *DefaultLogger {
	l := &DefaultLogger{
		Writer:    w,
		MinLevel:  minLevel,
		UseMarkup: useMarkup,
	}
	l.SetMinLevel(minLevel)
	return l
}

// SetMinLevel 실행 중 로그 최소 레벨을 동시 호출 안전하게 변경합니다.
func (l *DefaultLogger) SetMinLevel(level LogLevel) {
	l.minLevel.Store(int32(level))
	l.levelSet.Store(true)
}

// minLevelValue 현재 최소 레벨을 반환합니다.
func (l *DefaultLogger) minLevelValue() LogLevel {
	if l.levelSet.Load() {
		return LogLevel(l.minLevel.Load())
	}
	return l.MinLevel
}

// Log 지정된 레벨로 로그를 출력합니다.
func (l *DefaultLogger) Log(level LogLevel, format string, args ...any) {
	if level < l.minLevelValue() || l.Writer == nil {
		return
	}

	timeStr := nowFunc().Format("2006-01-02 15:04:05")
	var msg string
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	} else {
		msg = format
	}

	if l.UseMarkup {
		rich.Fprintln(l.Writer, "%s \\[%s] %s", timeStr, level.markup(), rich.EscapeMarkup(msg))
	} else {
		fmt.Fprintf(l.Writer, "%s [%s] %s\n", timeStr, level.String(), msg)
	}

}

// NoOpLogger 아무 작동도 하지 않는 빈 로거 (기본값 설정용)
type NoOpLogger struct{}

// Log NoOpLogger는 아무것도 기록하지 않습니다.
func (n *NoOpLogger) Log(level LogLevel, format string, args ...any) {}

// LoggerManager는 전역 상태와 분리 가능한 인스턴스 기반 로거 컨테이너입니다.
type LoggerManager struct {
	mu     sync.RWMutex
	logger Logger
}

// NewLoggerManager 새 로거 매니저를 생성합니다.
func NewLoggerManager() *LoggerManager {
	return &LoggerManager{logger: &NoOpLogger{}}
}

// isNilLogger 인터페이스 값이 nil이거나 nil 포인터/맵/슬라이스 등을 감싼 typed-nil인지 확인합니다.
func isNilLogger(l Logger) bool {
	if l == nil {
		return true
	}
	v := reflect.ValueOf(l)
	switch v.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan, reflect.Interface:
		return v.IsNil()
	}
	return false
}

// SetLogger 매니저의 로거를 설정합니다.
// typed-nil 로거는 NoOpLogger로 대체됩니다.
func (m *LoggerManager) SetLogger(l Logger) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !isNilLogger(l) {
		m.logger = l
	} else {
		m.logger = &NoOpLogger{}
	}
}

// GetLogger 매니저의 로거를 반환합니다.
func (m *LoggerManager) GetLogger() Logger {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.logger
}

// Global Logger (기본은 NoOpLogger).
var globalManager = NewLoggerManager()

// SetLogger 전역 로거를 주입합니다.
func SetLogger(l Logger) {
	globalManager.SetLogger(l)
}

// GetLogger 전역 로거를 획득합니다.
func GetLogger() Logger {
	return globalManager.GetLogger()
}

// Debug 디버그 레벨 로그를 기록합니다.
func Debug(format string, args ...any) {
	GetLogger().Log(LevelDebug, format, args...)
}

// Info 인포 레벨 로그를 기록합니다.
func Info(format string, args ...any) {
	GetLogger().Log(LevelInfo, format, args...)
}

// Warn 워닝 레벨 로그를 기록합니다.
func Warn(format string, args ...any) {
	GetLogger().Log(LevelWarn, format, args...)
}

// Error 에러 레벨 로그를 기록합니다.
func Error(format string, args ...any) {
	GetLogger().Log(LevelError, format, args...)
}
