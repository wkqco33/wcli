package config_test

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestAutoDiscoverConfig_Found(t *testing.T) {
	resetConfigState(t)
	dir := t.TempDir()
	cfgPath := dir + "/config.json"
	os.WriteFile(cfgPath, []byte(`{"key":"value"}`), 0644)

	err := config.AutoDiscoverConfig("testapp", cfgPath)
	testutil.AssertNoError(t, err, "AutoDiscoverConfig 오류")
	testutil.AssertEqualf(t, config.Get("key"), "value", "'key' 값 불일치")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestAutoDiscoverConfig_NotFound(t *testing.T) {
	resetConfigState(t)
	err := config.AutoDiscoverConfig("nonexistent_app_xyz123")
	testutil.AssertError(t, err, "파일이 없을 때 에러 기대")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestTypedGetHelpers(t *testing.T) {
	resetConfigState(t)
	config.Set("test.str", "hello")
	config.Set("test.int_str", "123")
	config.Set("test.int_raw", 456)
	config.Set("test.bool_str", "true")
	config.Set("test.bool_raw", false)
	config.Set("test.float_str", "1.23")
	config.Set("test.duration_str", "5s")
	config.Set("test.slice_str", "a, b, c")

	testutil.AssertEqualf(t, config.GetString("test.str"), "hello", "GetString 실패")
	testutil.AssertEqualf(t, config.GetInt("test.int_str"), 123, "GetInt(str) 실패")
	testutil.AssertEqualf(t, config.GetInt("test.int_raw"), 456, "GetInt(raw) 실패")
	testutil.AssertTruef(t, config.GetBool("test.bool_str"), "GetBool(str) 실패: %v", config.GetBool("test.bool_str"))
	testutil.AssertTruef(t, !config.GetBool("test.bool_raw"), "GetBool(raw) 실패: %v", config.GetBool("test.bool_raw"))
	testutil.AssertEqualf(t, config.GetFloat64("test.float_str"), 1.23, "GetFloat64 실패")
	testutil.AssertEqualf(t, config.GetDuration("test.duration_str"), 5*time.Second, "GetDuration 실패")

	slice := config.GetStringSlice("test.slice_str")
	expectedSlice := []string{"a", "b", "c"}
	testutil.AssertTruef(t, reflect.DeepEqual(slice, expectedSlice), "GetStringSlice 실패: %v, 기대: %v", slice, expectedSlice)
}

// 프로세스 환경변수(os.Setenv)와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestAutomaticEnv(t *testing.T) {
	resetConfigState(t)
	config.AutomaticEnv()

	// 1. 환경변수 미설정 시 기존 세팅값
	config.Set("database.port", 3306)
	testutil.AssertEqualf(t, config.GetInt("database.port"), 3306, "기본 포트 반환 실패")

	// 2. 환경변수 설정 시 덮어쓰기 확인
	os.Setenv("DATABASE_PORT", "5432")
	defer os.Unsetenv("DATABASE_PORT")
	testutil.AssertEqualf(t, config.GetInt("database.port"), 5432, "환경변수 덮어쓰기 실패")

	// 3. 접두사(Prefix) 설정 시 동작 확인
	config.SetEnvPrefix("MYAPP")
	os.Setenv("MYAPP_DATABASE_PORT", "9999")
	defer os.Unsetenv("MYAPP_DATABASE_PORT")

	testutil.AssertEqualf(t, config.GetInt("database.port"), 9999, "글로벌 접두사 적용된 환경변수 적용 실패")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestReloadConfig(t *testing.T) {
	resetConfigState(t)
	tmpFile, err := os.CreateTemp("", "config-reload-*.json")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	// 1. 초기값 쓰기 및 로드
	_, err = tmpFile.Write([]byte(`{"key": "value1"}`))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	config.SetConfigType("json")
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	testutil.AssertEqualf(t, config.GetString("key"), "value1", "초기값 로드 실패")

	// 2. 파일 변경
	testutil.AssertNoError(t, os.WriteFile(tmpFile.Name(), []byte(`{"key": "value2"}`), 0644), "임시 파일 갱신 실패")

	// 3. 리로드
	testutil.AssertNoError(t, config.ReloadConfig(), "ReloadConfig 실패")

	testutil.AssertEqualf(t, config.GetString("key"), "value2", "리로드 후 변경값 로드 실패")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestSetDefaultDoesNotOverrideExisting(t *testing.T) {
	resetConfigState(t)

	config.Set("app.port", 8080)
	config.SetDefault("app.port", 9090)

	got := config.GetInt("app.port")
	testutil.AssertEqualf(t, got, 8080, "SetDefault는 기존 값을 덮어쓰면 안 됨")
}

// 프로세스 환경변수(t.Setenv)와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestResetClearsGlobalState(t *testing.T) {
	resetConfigState(t)

	config.Set("app.name", "from-store")
	config.SetEnvPrefix("APP")
	config.AutomaticEnv()
	t.Setenv("APP_APP_NAME", "from-env")

	got := config.Get("app.name")
	testutil.AssertEqualf(t, got, "from-env", "Reset 전 env 우선순위가 적용되어야 함")

	config.Reset()

	got = config.Get("app.name")
	testutil.AssertTruef(t, got == nil, "Reset 후 저장된 값이 남아 있으면 안 됨: %v", got)
}
