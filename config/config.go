// Package config provides zero-dependency configuration loading (JSON, YAML, TOML, ENV) and struct binding for wcli.
package config

import (
	"os"
	"sync"
	"time"
)

type configStore struct {
	mu              sync.RWMutex
	configPath      string
	configType      string
	data            map[string]any
	autoEnv         bool
	envPrefix       string
	strict          bool
	lookupEnvFunc   func(string) (string, bool)
	readFileFunc    func(string) ([]byte, error)
	statFunc        func(string) (os.FileInfo, error)
	userHomeDirFunc func() (string, error)
	watchMu         sync.Mutex
	watchRunning    bool
	watchStop       chan struct{}
}

func newConfigStore() *configStore {
	return &configStore{
		data:            make(map[string]any),
		lookupEnvFunc:   os.LookupEnv,
		readFileFunc:    os.ReadFile,
		statFunc:        os.Stat,
		userHomeDirFunc: os.UserHomeDir,
	}
}

var globalStore = NewStore()

// Reset 전역 설정 상태를 초기화합니다.
// 테스트 격리와 재초기화가 필요한 장기 실행 프로세스에서 사용할 수 있습니다.
func Reset() {
	globalStore.Reset()
}

// SetConfigFile 설정 파일 경로를 지정합니다.
func SetConfigFile(path string) {
	globalStore.SetConfigFile(path)
}

// SetConfigType 설정 파일 형식을 명시적으로 지정합니다 ("json", "ini", "yaml", "toml", "env").
func SetConfigType(inType string) {
	globalStore.SetConfigType(inType)
}

// SetEnvPrefix 환경변수 연동 시 사용할 글로벌 접두사를 설정합니다.
func SetEnvPrefix(prefix string) {
	globalStore.SetEnvPrefix(prefix)
}

// AutomaticEnv 설정 키 조회 시 대응하는 환경변수가 존재하는 경우, 환경변수 값을 최우선으로 연동하도록 활성화합니다.
func AutomaticEnv() {
	globalStore.AutomaticEnv()
}

// SetStrictParsing YAML/TOML/INI 경량 파서의 엄격 모드를 설정합니다.
// true이면 지원하지 않는 문법이나 잘못된 구문을 줄 번호 포함 에러로 반환합니다.
func SetStrictParsing(strict bool) {
	globalStore.SetStrictParsing(strict)
}

// ReadInConfig 설정 파일을 읽어 메모리에 로드합니다.
func ReadInConfig() error {
	return globalStore.ReadInConfig()
}

// ReloadConfig 이미 지정된 설정 파일 경로와 파일 형식 정보를 사용하여 설정을 디스크에서 다시 읽어옵니다.
func ReloadConfig() error {
	return globalStore.ReloadConfig()
}

// Get 설정 맵에서 계층형 점 표기법(예: "database.port")으로 값을 획득합니다.
func Get(key string) any {
	return globalStore.Get(key)
}

// GetString 설정 키 값을 string으로 획득하며, 존재하지 않거나 변환할 수 없으면 빈 문자열을 반환합니다.
func GetString(key string) string {
	return globalStore.GetString(key)
}

// GetInt 설정 키 값을 int로 획득하며, 존재하지 않거나 변환할 수 없으면 0을 반환합니다.
func GetInt(key string) int {
	return globalStore.GetInt(key)
}

// GetBool 설정 키 값을 bool로 획득하며, 존재하지 않거나 변환할 수 없으면 false를 반환합니다.
func GetBool(key string) bool {
	return globalStore.GetBool(key)
}

// GetFloat64 설정 키 값을 float64로 획득하며, 존재하지 않거나 변환할 수 없으면 0.0을 반환합니다.
func GetFloat64(key string) float64 {
	return globalStore.GetFloat64(key)
}

// GetDuration 설정 키 값을 time.Duration으로 획득하며, 존재하지 않거나 변환할 수 없으면 0을 반환합니다.
func GetDuration(key string) time.Duration {
	return globalStore.GetDuration(key)
}

// GetStringSlice 설정 키 값을 []string으로 획득합니다.
func GetStringSlice(key string) []string {
	return globalStore.GetStringSlice(key)
}

// Set 설정 맵에 계층형 점 표기법으로 값을 설정합니다.
func Set(key string, value any) {
	globalStore.Set(key, value)
}

// SetDefault 해당 키가 없을 때만 기본값을 설정합니다.
func SetDefault(key string, value any) {
	globalStore.SetDefault(key, value)
}

// configExtensions 지원 설정 파일 확장자 목록 (우선순위 순서)
var configExtensions = []string{".yaml", ".yml", ".toml", ".ini", ".json", ".env"}

// AutoDiscoverConfig appName 기반으로 표준 경로를 순서대로 탐색해 설정 파일을 로드합니다.
// 탐색 순서: extraPaths → ./config.* → ~/.appname.* → /etc/appname/config.*
// 첫 번째로 존재하는 파일을 로드하며, 아무 파일도 없으면 에러를 반환합니다.
func AutoDiscoverConfig(appName string, extraPaths ...string) error {
	return globalStore.AutoDiscoverConfig(appName, extraPaths...)
}

// OnConfigChange 설정 파일 변경 시 호출될 콜백 타입. 리로드 결과 에러를 전달합니다(성공 시 nil).
type OnConfigChange func(err error)
