package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestLoadEnvOverrideRequiresWithEnv WithEnv 없이 Load하면 OS 환경변수가 파일 값을 덮어쓰지 않아야 합니다.
// 프로세스 환경변수(testutil.SetEnv)를 변경하므로 t.Parallel을 사용하지 않습니다.
func TestLoadEnvOverrideRequiresWithEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	testutil.AssertNoError(t, os.WriteFile(path, []byte("PORT: 8080\n"), 0644))
	testutil.SetEnv(t, "PORT", "9999")

	type cfg struct {
		Port int `wcli:"PORT"`
	}

	var fileOnly cfg
	testutil.AssertNoError(t, config.Load(&fileOnly, config.WithFiles(path)))
	testutil.AssertEqual(t, fileOnly.Port, 8080)

	var withEnv cfg
	testutil.AssertNoError(t, config.Load(&withEnv, config.WithFiles(path), config.WithEnv()))
	testutil.AssertEqual(t, withEnv.Port, 9999)
}

// TestLoadWithINIFiles WithFiles가 .ini/.cfg/.conf 확장자를 INI로 파싱하는지 검증합니다.
func TestLoadWithINIFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		filename string
	}{
		{name: "ini 확장자 지원", filename: "config.ini"},
		{name: "cfg 확장자 지원", filename: "config.cfg"},
		{name: "conf 확장자 지원", filename: "config.conf"},
	}

	type iniCfg struct {
		Host string `wcli:"HOST"`
		DB   struct {
			User string `wcli:"USER"`
		} `wcli:"DATABASE"`
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), tt.filename)
			content := "host = example.com\n[DATABASE]\nUSER = root\n"
			testutil.AssertNoError(t, os.WriteFile(path, []byte(content), 0644))

			var c iniCfg
			testutil.AssertNoError(t, config.Load(&c, config.WithFiles(path)))
			testutil.AssertEqual(t, c.Host, "example.com")
			testutil.AssertEqual(t, c.DB.User, "root")
		})
	}
}

// TestLoadWithDotEnvViaWithFiles WithFiles가 .env 파일을 소스로 로드하는지 검증합니다.
func TestLoadWithDotEnvViaWithFiles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), ".env")
	testutil.AssertNoError(t, os.WriteFile(path, []byte("HOST=env.example.com\n"), 0644))

	type cfg struct {
		Host string `wcli:"HOST"`
	}
	var c cfg
	testutil.AssertNoError(t, config.Load(&c, config.WithFiles(path)))
	testutil.AssertEqual(t, c.Host, "env.example.com")
}

// TestLoadWithFilesRejectsUnknownExtension 지원하지 않는 확장자는 조용히 무시하지 않고 경로를 포함한 에러를 반환해야 합니다.
func TestLoadWithFilesRejectsUnknownExtension(t *testing.T) {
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
	testutil.AssertContains(t, err.Error(), "config.txt")
}
