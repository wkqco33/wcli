package config_test

import (
	"os"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestStrictParsingINIErrorIncludesLine(t *testing.T) {
	resetConfigState(t)
	tmpFile, err := os.CreateTemp("", "strict-*.ini")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	content := "ok=value\ninvalid_line\n"
	_, err = tmpFile.Write([]byte(content))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	config.SetConfigType("ini")
	config.SetStrictParsing(true)

	err = config.ReadInConfig()
	testutil.AssertError(t, err, "엄격 모드에서 INI 구문 오류가 감지되어야 함")
	testutil.AssertContains(t, err.Error(), "line 2", "에러에 줄 번호가 포함되어야 함")
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadWithStrictParsing(t *testing.T) {
	resetConfigState(t)
	testutil.AssertNoError(t, os.WriteFile("strict.yaml", []byte("app:\n  ok: yes\n  bad\n"), 0644))
	defer os.Remove("strict.yaml")

	type cfg struct {
		App struct {
			Ok string `wcli:"ok"`
		} `wcli:"app"`
	}
	var c cfg
	err := config.Load(&c, config.WithFiles("strict.yaml"), config.WithStrictParsing(true))
	testutil.AssertError(t, err, "엄격 모드에서 YAML 구문 오류가 감지되어야 함")
	testutil.AssertContains(t, err.Error(), "line 3", "에러에 줄 번호가 포함되어야 함")
}

func TestStoreIsolation(t *testing.T) {
	t.Parallel()
	s1 := config.NewStore()
	s2 := config.NewStore()

	s1.Set("app.name", "one")
	s2.Set("app.name", "two")

	got1 := s1.GetString("app.name")
	testutil.AssertEqualf(t, got1, "one", "s1 격리 실패")
	got2 := s2.GetString("app.name")
	testutil.AssertEqualf(t, got2, "two", "s2 격리 실패")
}

func TestStore_DependencyInjection(t *testing.T) {
	t.Parallel()
	s := config.NewStore()

	// 가상 환경변수 맵 주입
	mockEnv := map[string]string{
		"MYAPP_DATABASE_HOST": "10.0.0.1",
		"MYAPP_PORT":          "9000",
	}
	s.SetLookupEnv(func(key string) (string, bool) {
		val, ok := mockEnv[key]
		return val, ok
	})
	s.SetEnvPrefix("MYAPP")
	s.AutomaticEnv()

	gotHost := s.GetString("database.host")
	testutil.AssertEqualf(t, gotHost, "10.0.0.1", "주입된 mock Env 조회 실패")
	gotPort := s.GetInt("port")
	testutil.AssertEqualf(t, gotPort, 9000, "주입된 mock Env Int 조회 실패")

	// 가상 파일 리더 주입
	mockFiles := map[string]string{
		"/virtual/app.json": `{"server":{"port":8080,"name":"virtual-srv"}}`,
	}
	s.SetReadFileFunc(func(path string) ([]byte, error) {
		if content, ok := mockFiles[path]; ok {
			return []byte(content), nil
		}
		return nil, os.ErrNotExist
	})
	s.SetConfigFile("/virtual/app.json")
	testutil.AssertNoError(t, s.ReadInConfig(), "가상 파일 읽기 실패")

	gotName := s.GetString("server.name")
	testutil.AssertEqualf(t, gotName, "virtual-srv", "가상 파일 내용 조회 실패")
}
