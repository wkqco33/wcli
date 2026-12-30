package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Store는 전역 상태와 분리된 인스턴스 기반 설정 저장소입니다.
type Store struct {
	state *configStore
}

// NewStore 새 설정 저장소 인스턴스를 생성합니다.
func NewStore() *Store {
	return &Store{
		state: newConfigStore(),
	}
}

// SetLookupEnv 환경변수 조회 함수를 주입합니다 (테스트 격리 지원).
func (s *Store) SetLookupEnv(fn func(string) (string, bool)) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if fn != nil {
		s.state.lookupEnvFunc = fn
	} else {
		s.state.lookupEnvFunc = os.LookupEnv
	}
}

// SetReadFileFunc 파일 읽기 함수를 주입합니다 (테스트 격리 지원).
func (s *Store) SetReadFileFunc(fn func(string) ([]byte, error)) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if fn != nil {
		s.state.readFileFunc = fn
	} else {
		s.state.readFileFunc = os.ReadFile
	}
}

// SetStatFunc 파일 상태 조회 함수를 주입합니다 (테스트 격리 지원).
func (s *Store) SetStatFunc(fn func(string) (os.FileInfo, error)) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if fn != nil {
		s.state.statFunc = fn
	} else {
		s.state.statFunc = os.Stat
	}
}

// SetUserHomeDirFunc 홈 디렉터리 조회 함수를 주입합니다 (테스트 격리 지원).
func (s *Store) SetUserHomeDirFunc(fn func() (string, error)) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if fn != nil {
		s.state.userHomeDirFunc = fn
	} else {
		s.state.userHomeDirFunc = os.UserHomeDir
	}
}

func (s *Store) getLookupEnv() func(string) (string, bool) {
	s.state.mu.RLock()
	fn := s.state.lookupEnvFunc
	s.state.mu.RUnlock()
	if fn != nil {
		return fn
	}
	return os.LookupEnv
}

func (s *Store) getReadFile() func(string) ([]byte, error) {
	s.state.mu.RLock()
	fn := s.state.readFileFunc
	s.state.mu.RUnlock()
	if fn != nil {
		return fn
	}
	return os.ReadFile
}

func (s *Store) getStat() func(string) (os.FileInfo, error) {
	s.state.mu.RLock()
	fn := s.state.statFunc
	s.state.mu.RUnlock()
	if fn != nil {
		return fn
	}
	return os.Stat
}

func (s *Store) getUserHomeDir() func() (string, error) {
	s.state.mu.RLock()
	fn := s.state.userHomeDirFunc
	s.state.mu.RUnlock()
	if fn != nil {
		return fn
	}
	return os.UserHomeDir
}

// SetConfigFile 설정 파일 경로를 지정하고 확장자에 맞춰 설정 형식을 자동 판별합니다.
func (s *Store) SetConfigFile(path string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.configPath = path

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".json":
		s.state.configType = "json"
	case ".ini", ".cfg", ".conf":
		s.state.configType = "ini"
	case ".yaml", ".yml":
		s.state.configType = "yaml"
	case ".toml":
		s.state.configType = "toml"
	case ".env":
		s.state.configType = "env"
	}
}

// SetConfigType 설정 파일 형식을 명시적으로 지정합니다 ("json", "ini", "yaml", "toml", "env").
func (s *Store) SetConfigType(inType string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.configType = strings.ToLower(inType)
}

// SetEnvPrefix AutomaticEnv 조회 시 환경변수 키 앞에 붙일 접두사를 설정합니다.
func (s *Store) SetEnvPrefix(prefix string) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.envPrefix = strings.ToUpper(prefix)
}

// AutomaticEnv 설정 키 조회 시 대응하는 환경변수 값을 우선 사용하도록 활성화합니다.
func (s *Store) AutomaticEnv() {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.autoEnv = true
}

// SetStrictParsing YAML/TOML/INI 파서의 엄격 모드를 설정합니다.
func (s *Store) SetStrictParsing(strict bool) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.strict = strict
}

// Reset 경로·형식·데이터·환경변수 연동을 포함한 설정 상태를 모두 초기화합니다.
func (s *Store) Reset() {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	s.state.configPath = ""
	s.state.configType = ""
	s.state.data = make(map[string]any)
	s.state.autoEnv = false
	s.state.envPrefix = ""
	s.state.strict = false
}

// ReadInConfig 지정된 설정 파일을 읽어 파싱 결과를 메모리에 적재합니다.
func (s *Store) ReadInConfig() error {
	// getReadFile은 mu.RLock을 잡으므로 쓰기 락 획득 전에 스냅샷한다.
	readFile := s.getReadFile()
	s.state.mu.Lock()
	defer s.state.mu.Unlock()

	if s.state.configPath == "" {
		return &Error{Op: "read config", Err: fmt.Errorf("config file path is not set")}
	}

	path := s.state.configPath
	configType := s.state.configType

	content, err := readFile(path)
	if err != nil {
		return &Error{Op: "read config", Path: path, Type: configType, Err: err}
	}

	var parsed map[string]any
	switch configType {
	case "json":
		err = json.Unmarshal(content, &parsed)
	case "ini":
		parsed, err = parseINIContent(string(content), s.state.strict)
	case "yaml", "yml":
		parsed, err = parseYAMLContent(string(content), s.state.strict)
	case "toml":
		parsed, err = parseTOMLContent(string(content), s.state.strict)
	case "env":
		parsed, err = parseDotEnvContent(string(content))
	default:
		return &Error{Op: "read config", Path: path, Type: configType, Err: ErrUnsupportedType}
	}
	if err != nil {
		return parseError("parse "+configType+" config", path, configType, err)
	}

	s.state.data = NormalizeKeys(parsed).(map[string]any)
	return nil
}

// ReloadConfig 현재 경로와 형식으로 설정 파일을 다시 읽어 기존 데이터를 교체합니다.
func (s *Store) ReloadConfig() error {
	if err := s.ReadInConfig(); err != nil {
		inner := &Error{Op: "reload config", Err: err}
		var cfgErr *Error
		if errors.As(err, &cfgErr) {
			inner.Path = cfgErr.Path
			inner.Type = cfgErr.Type
		}
		return inner
	}
	return nil
}

// AutoDiscoverConfig 지정 경로, 현재 디렉터리, 홈, /etc 순으로 설정 파일을 찾아 로드합니다.
func (s *Store) AutoDiscoverConfig(appName string, extraPaths ...string) error {
	candidates := make([]string, 0, len(extraPaths)+len(configExtensions)*2)

	// 1. 사용자 지정 경로
	candidates = append(candidates, extraPaths...)

	// 2. ./config.*
	for _, ext := range configExtensions {
		candidates = append(candidates, "config"+ext)
	}

	// 3. ~/.appname.*
	userHome := s.getUserHomeDir()
	if home, err := userHome(); err == nil {
		for _, ext := range configExtensions {
			candidates = append(candidates, filepath.Join(home, "."+appName+ext))
		}
	}

	// 4. /etc/appname/config.*
	for _, ext := range configExtensions {
		candidates = append(candidates, filepath.Join("/etc", appName, "config"+ext))
	}

	stat := s.getStat()
	for _, path := range candidates {
		if _, err := stat(path); err == nil {
			s.SetConfigFile(path)
			return s.ReadInConfig()
		}
	}

	return &Error{Op: "discover config", Err: fmt.Errorf("config file not found (app: %s)", appName)}
}

// Get 점 표기법 키로 값을 조회하며 AutomaticEnv가 켜져 있으면 환경변수를 우선합니다.
func (s *Store) Get(key string) any {
	// getLookupEnv은 mu.RLock을 잡으므로 읽기 락 획득 전에 스냅샷한다.
	lookup := s.getLookupEnv()
	s.state.mu.RLock()
	defer s.state.mu.RUnlock()

	if s.state.autoEnv {
		envKey := strings.ReplaceAll(strings.ToUpper(key), ".", "_")
		if s.state.envPrefix != "" {
			envKey = s.state.envPrefix + "_" + envKey
		}
		if envVal, exists := lookup(envKey); exists {
			return envVal
		}
	}
	return getNestedVal(s.state.data, key)
}

// Set 점 표기법 키에 값을 저장합니다.
func (s *Store) Set(key string, value any) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	setNestedMap(s.state.data, key, value)
}

// SetDefault 키에 값이 아직 없을 때만 기본값을 저장합니다.
func (s *Store) SetDefault(key string, value any) {
	s.state.mu.Lock()
	defer s.state.mu.Unlock()
	if getNestedVal(s.state.data, key) == nil {
		setNestedMap(s.state.data, key, value)
	}
}

// GetString 키 값을 문자열로 반환하며 없으면 빈 문자열을 반환합니다.
func (s *Store) GetString(key string) string {
	val := s.Get(key)
	if val == nil {
		return ""
	}
	return fmt.Sprintf("%v", val)
}

// GetInt 키 값을 int로 변환해 반환하며 변환할 수 없으면 0을 반환합니다.
func (s *Store) GetInt(key string) int {
	val := s.Get(key)
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return 0
}

// GetBool 키 값을 bool로 변환해 반환하며 변환할 수 없으면 false를 반환합니다.
func (s *Store) GetBool(key string) bool {
	val := s.Get(key)
	if val == nil {
		return false
	}
	switch v := val.(type) {
	case bool:
		return v
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return false
}

// GetFloat64 키 값을 float64로 변환해 반환하며 변환할 수 없으면 0을 반환합니다.
func (s *Store) GetFloat64(key string) float64 {
	val := s.Get(key)
	if val == nil {
		return 0.0
	}
	switch v := val.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0.0
}

// GetDuration 키 값을 time.Duration으로 변환해 반환하며 변환할 수 없으면 0을 반환합니다.
func (s *Store) GetDuration(key string) time.Duration {
	val := s.Get(key)
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case time.Duration:
		return v
	case int:
		return time.Duration(v)
	case int64:
		return time.Duration(v)
	case float64:
		return time.Duration(v)
	case string:
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return 0
}

// GetStringSlice 키 값을 []string으로 반환하며 쉼표 구분 문자열도 분리합니다.
func (s *Store) GetStringSlice(key string) []string {
	val := s.Get(key)
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case []string:
		return v
	case []any:
		res := make([]string, len(v))
		for i, item := range v {
			res[i] = fmt.Sprintf("%v", item)
		}
		return res
	case string:
		parts := strings.Split(v, ",")
		res := make([]string, 0, len(parts))
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				res = append(res, trimmed)
			}
		}
		return res
	}
	return []string{fmt.Sprintf("%v", val)}
}
