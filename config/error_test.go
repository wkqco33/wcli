package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestReadInConfigTypedParseErrors 지원 포맷의 파싱 실패가 ErrParse와 경로/형식 컨텍스트를 포함해야 합니다.
func TestReadInConfigTypedParseErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		content string
		strict  bool
		wantTyp string
	}{
		{
			name:    "json 파싱 실패",
			path:    "config.json",
			content: `{"broken":`,
			wantTyp: "json",
		},
		{
			name:    "yaml 엄격 모드 파싱 실패",
			path:    "config.yaml",
			content: "invalid_line\n",
			strict:  true,
			wantTyp: "yaml",
		},
		{
			name:    "ini 엄격 모드 파싱 실패",
			path:    "config.ini",
			content: "invalid_line\n",
			strict:  true,
			wantTyp: "ini",
		},
		{
			name:    "toml 엄격 모드 파싱 실패",
			path:    "config.toml",
			content: "[[products]]\nname = \"x\"\n",
			strict:  true,
			wantTyp: "toml",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := readFromContent(tt.path, tt.content, tt.strict)
			err := s.ReadInConfig()
			testutil.AssertError(t, err)
			testutil.AssertErrorIs(t, err, config.ErrParse)

			var cfgErr *config.Error
			testutil.AssertErrorAs(t, err, &cfgErr)
			testutil.AssertEqual(t, cfgErr.Path, tt.path)
			testutil.AssertEqual(t, cfgErr.Type, tt.wantTyp)
			testutil.AssertNotEqual(t, cfgErr.Op, "")
		})
	}
}

// TestReadInConfigUnsupportedType 지원하지 않는 형식은 ErrUnsupportedType으로 분기할 수 있어야 합니다.
func TestReadInConfigUnsupportedType(t *testing.T) {
	t.Parallel()

	s := config.NewStore()
	s.SetConfigFile("config.dat")
	s.SetConfigType("xml")
	s.SetReadFileFunc(func(string) ([]byte, error) {
		return []byte("<config/>"), nil
	})

	err := s.ReadInConfig()
	testutil.AssertErrorIs(t, err, config.ErrUnsupportedType)

	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertEqual(t, cfgErr.Path, "config.dat")
	testutil.AssertEqual(t, cfgErr.Type, "xml")
}

// TestReadInConfigReadErrorPreservesCause 파일 읽기 실패가 *Error로 래핑되면서도 원인 에러를 유지해야 합니다.
func TestReadInConfigReadErrorPreservesCause(t *testing.T) {
	t.Parallel()

	s := config.NewStore()
	s.SetConfigFile("/virtual/missing.json")
	s.SetReadFileFunc(func(string) ([]byte, error) {
		return nil, os.ErrNotExist
	})

	err := s.ReadInConfig()
	testutil.AssertError(t, err)
	testutil.AssertErrorIs(t, err, os.ErrNotExist)

	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertEqual(t, cfgErr.Path, "/virtual/missing.json")
	testutil.AssertEqual(t, cfgErr.Type, "json")
}

// TestReadInConfigPathNotSetTypedError 경로 미설정 실패도 *Error 컨텍스트를 제공해야 합니다.
func TestReadInConfigPathNotSetTypedError(t *testing.T) {
	t.Parallel()

	err := config.NewStore().ReadInConfig()
	testutil.AssertError(t, err)

	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertNotEqual(t, cfgErr.Op, "")
}

// TestReloadConfigPreservesTypedError 리로드 실패가 ErrParse와 *Error를 유지하고 기존 데이터를 보존해야 합니다.
func TestReloadConfigPreservesTypedError(t *testing.T) {
	t.Parallel()

	content := `{"key":"v1"}`
	s := config.NewStore()
	s.SetConfigFile("config.json")
	s.SetReadFileFunc(func(string) ([]byte, error) {
		return []byte(content), nil
	})
	testutil.AssertNoError(t, s.ReadInConfig())
	testutil.AssertEqual(t, s.GetString("key"), "v1")

	content = `{"key":`
	err := s.ReloadConfig()
	testutil.AssertErrorIs(t, err, config.ErrParse)

	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertEqual(t, cfgErr.Op, "reload config")
	testutil.AssertEqual(t, s.GetString("key"), "v1", "리로드 실패 시 기존 데이터가 유지되어야 함")
}

// TestAutoDiscoverConfigNotFoundTypedError 탐색 실패가 앱 이름 컨텍스트를 포함한 *Error여야 합니다.
func TestAutoDiscoverConfigNotFoundTypedError(t *testing.T) {
	t.Parallel()

	s := config.NewStore()
	s.SetUserHomeDirFunc(func() (string, error) {
		return t.TempDir(), nil
	})
	s.SetStatFunc(func(string) (os.FileInfo, error) {
		return nil, os.ErrNotExist
	})

	err := s.AutoDiscoverConfig("nonexistent_app_xyz123")
	testutil.AssertError(t, err)
	testutil.AssertContains(t, err.Error(), "nonexistent_app_xyz123")

	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertEqual(t, cfgErr.Op, "discover config")
}

// TestLoadTypedErrors Load 실패가 ErrUnsupportedType/ErrParse와 경로 컨텍스트를 유지해야 합니다.
func TestLoadTypedErrors(t *testing.T) {
	t.Parallel()

	t.Run("지원하지 않는 확장자", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "config.txt")
		testutil.AssertNoError(t, os.WriteFile(path, []byte("host=value\n"), 0644))

		type cfg struct {
			Host string `wcli:"HOST"`
		}
		var c cfg
		err := config.Load(&c, config.WithFiles(path))
		testutil.AssertError(t, err)
		testutil.AssertErrorIs(t, err, config.ErrUnsupportedType)

		var cfgErr *config.Error
		testutil.AssertErrorAs(t, err, &cfgErr)
		testutil.AssertEqual(t, cfgErr.Path, path)
		testutil.AssertEqual(t, cfgErr.Type, "txt")
	})

	t.Run("파싱 실패", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "config.json")
		testutil.AssertNoError(t, os.WriteFile(path, []byte(`{"broken":`), 0644))

		type cfg struct {
			Host string `wcli:"HOST"`
		}
		var c cfg
		err := config.Load(&c, config.WithFiles(path))
		testutil.AssertError(t, err)
		testutil.AssertErrorIs(t, err, config.ErrParse)

		var cfgErr *config.Error
		testutil.AssertErrorAs(t, err, &cfgErr)
		testutil.AssertEqual(t, cfgErr.Path, path)
		testutil.AssertEqual(t, cfgErr.Type, "json")
	})
}

// TestLoadDotEnvReadErrorIsTyped dotenv 파일 읽기 실패가 경로 컨텍스트를 포함한 *Error여야 합니다.
func TestLoadDotEnvReadErrorIsTyped(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	type cfg struct {
		Host string `wcli:"HOST"`
	}
	var c cfg
	err := config.Load(&c, config.WithDotEnv(dir))
	testutil.AssertError(t, err)

	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertEqual(t, cfgErr.Path, dir)
}

// TestLoadSkipsMissingSources 존재하지 않는 소스 파일은 래핑 이후에도 건너뛰어야 합니다.
func TestLoadSkipsMissingSources(t *testing.T) {
	t.Parallel()

	type cfg struct {
		Host string `wcli:"HOST" default:"localhost"`
	}
	var c cfg
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	testutil.AssertNoError(t, config.Load(&c, config.WithFiles(missing), config.WithDotEnv(missing)))
	testutil.AssertEqual(t, c.Host, "localhost")
}

// TestReloadConfigPreservesErrorContext ReloadConfig가 감싼 Error에 원본 Path/Type 컨텍스트를 보존해야 합니다.
func TestReloadConfigPreservesErrorContext(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.json")
	s := config.NewStore()
	s.SetConfigFile(path)
	s.SetReadFileFunc(func(string) ([]byte, error) {
		return []byte(`{"broken":`), nil
	})
	testutil.AssertError(t, s.ReadInConfig())

	err := s.ReloadConfig()
	testutil.AssertError(t, err)
	var cfgErr *config.Error
	testutil.AssertErrorAs(t, err, &cfgErr)
	testutil.AssertEqual(t, cfgErr.Op, "reload config")
	testutil.AssertEqual(t, cfgErr.Path, path)
	testutil.AssertEqual(t, cfgErr.Type, "json")
	testutil.AssertErrorIs(t, err, config.ErrParse)
}
