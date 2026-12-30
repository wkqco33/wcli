package config_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

type testBindConfig struct {
	Port    int     `wcli:"PORT" default:"8080"`
	Host    string  `wcli:"HOST" default:"localhost"`
	Debug   bool    `wcli:"DEBUG"`
	Timeout float64 `default:"30.5"`
	DB      struct {
		User string `wcli:"USER"`
		Pass string `wcli:"PASS"`
	} `wcli:"DATABASE"`
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadDotEnvAndYAML(t *testing.T) {
	resetConfigState(t)
	dotenvContent := "PORT=9090\nDATABASE_USER=admin\n"
	testutil.AssertNoError(t, os.WriteFile(".test_bind.env", []byte(dotenvContent), 0644))
	defer os.Remove(".test_bind.env")

	yamlContent := "HOST: example.com\nDEBUG: true\nDATABASE:\n  PASS: secret\n"
	testutil.AssertNoError(t, os.WriteFile("test_bind.yaml", []byte(yamlContent), 0644))
	defer os.Remove("test_bind.yaml")

	var cfg testBindConfig
	err := config.Load(&cfg,
		config.WithDotEnv(".test_bind.env"),
		config.WithFiles("test_bind.yaml"),
	)
	testutil.AssertNoError(t, err, "Load 실패")

	testutil.AssertEqualf(t, cfg.Port, 9090, "Port 값 불일치")
	testutil.AssertEqualf(t, cfg.Host, "example.com", "Host 값 불일치")
	testutil.AssertTrue(t, cfg.Debug, "Debug는 true여야 함")
	testutil.AssertEqualf(t, cfg.Timeout, 30.5, "Timeout 값 불일치")
	testutil.AssertEqualf(t, cfg.DB.User, "admin", "DB.User 값 불일치")
	testutil.AssertEqualf(t, cfg.DB.Pass, "secret", "DB.Pass 값 불일치")
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadTOML(t *testing.T) {
	resetConfigState(t)
	tomlContent := "PORT = 8888\n[DATABASE]\nUSER = \"root\"\n"
	testutil.AssertNoError(t, os.WriteFile("test_bind.toml", []byte(tomlContent), 0644))
	defer os.Remove("test_bind.toml")

	var cfg testBindConfig
	err := config.Load(&cfg, config.WithFiles("test_bind.toml"))
	testutil.AssertNoError(t, err, "Load 실패")

	testutil.AssertEqualf(t, cfg.Port, 8888, "Port 값 불일치")
	testutil.AssertEqualf(t, cfg.DB.User, "root", "DB.User 값 불일치")
}

// 프로세스 환경변수(os.Setenv)와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadEnvWithPrefix(t *testing.T) {
	resetConfigState(t)
	os.Setenv("WCLI_TEST_PORT", "1234")
	os.Setenv("WCLI_TEST_DATABASE_USER", "env_user")
	defer os.Unsetenv("WCLI_TEST_PORT")
	defer os.Unsetenv("WCLI_TEST_DATABASE_USER")

	type envCfg struct {
		Port int `wcli:"PORT"`
		DB   struct {
			User string `wcli:"USER"`
		} `wcli:"DATABASE"`
	}

	var cfg envCfg
	err := config.Load(&cfg, config.WithEnv(), config.WithPrefix("WCLI_TEST"))
	testutil.AssertNoError(t, err, "Load 실패")

	testutil.AssertEqualf(t, cfg.Port, 1234, "Port 값 불일치")
	testutil.AssertEqualf(t, cfg.DB.User, "env_user", "DB.User 값 불일치")
}

// 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestWriteDefault(t *testing.T) {
	resetConfigState(t)
	type defaultCfg struct {
		Name string `wcli:"NAME" default:"myapp"`
		Port int    `wcli:"PORT" default:"9000"`
	}

	tmpFile, err := os.CreateTemp("", "defaults-*.yaml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	var cfg defaultCfg
	testutil.AssertNoError(t, config.WriteDefault(&cfg, tmpFile.Name()), "WriteDefault 실패")

	info, err := os.Stat(tmpFile.Name())
	testutil.AssertNoError(t, err, "WriteDefault 결과 파일 stat 실패")
	testutil.AssertTrue(t, info.Size() > 0, "WriteDefault로 생성된 파일이 비어있음")
}

// 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoad_NilTarget(t *testing.T) {
	resetConfigState(t)
	err := config.Load(nil)
	testutil.AssertError(t, err, "nil target에서 에러가 발생해야 합니다")
}

// 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoad_NonPointer(t *testing.T) {
	resetConfigState(t)
	type cfg struct{ Port int }
	err := config.Load(cfg{})
	testutil.AssertError(t, err, "비포인터 target에서 에러가 발생해야 합니다")
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadPointer(t *testing.T) {
	resetConfigState(t)
	// TEMP는 Windows에서 항상 설정되는 환경변수(임시 디렉토리 경로)이므로
	// 환경변수와 충돌하지 않는 RATIO 태그를 사용한다.
	yamlContent := "PORT: 9090\nRATIO: 0.85\nSTOP: AI assistant\n"
	testutil.AssertNoError(t, os.WriteFile("test_pointer.yaml", []byte(yamlContent), 0644))
	defer os.Remove("test_pointer.yaml")

	type ptrCfg struct {
		Port *int     `wcli:"PORT"`
		Temp *float64 `wcli:"RATIO"`
		Stop *string  `wcli:"STOP"`
		Seed *int     `wcli:"SEED"` // 지정하지 않은 필드는 nil이어야 함
	}

	var cfg ptrCfg
	err := config.Load(&cfg, config.WithFiles("test_pointer.yaml"))
	testutil.AssertNoError(t, err, "Load 실패")

	testutil.AssertTrue(t, cfg.Port != nil, "Port는 지정되어야 함")
	testutil.AssertEqualf(t, *cfg.Port, 9090, "Port 값 불일치")
	testutil.AssertTrue(t, cfg.Temp != nil, "Temp는 지정되어야 함")
	testutil.AssertEqualf(t, *cfg.Temp, 0.85, "Temp 값 불일치")
	testutil.AssertTrue(t, cfg.Stop != nil, "Stop은 지정되어야 함")
	testutil.AssertEqualf(t, *cfg.Stop, "AI assistant", "Stop 값 불일치")
	testutil.AssertTruef(t, cfg.Seed == nil, "Seed: 지정하지 않았으므로 nil이어야 함, 실제 %v", cfg.Seed)
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadCaseInsensitivity(t *testing.T) {
	resetConfigState(t)
	yamlContent := "host: case.example.com\ndebug: false\ndatabase:\n  pass: example-password\n"
	testutil.AssertNoError(t, os.WriteFile("test_case.yaml", []byte(yamlContent), 0644))
	defer os.Remove("test_case.yaml")

	var cfg testBindConfig
	err := config.Load(&cfg, config.WithFiles("test_case.yaml"))
	testutil.AssertNoError(t, err, "Load 실패")

	testutil.AssertEqualf(t, cfg.Host, "case.example.com", "Host (소문자 파싱/대문자 바인딩) 값 불일치")
	testutil.AssertEqualf(t, cfg.DB.Pass, "example-password", "DB.Pass (소문자 중첩 파싱) 값 불일치")
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadSliceBinding(t *testing.T) {
	resetConfigState(t)
	yamlContent := "ips: 127.0.0.1, 10.0.0.1, 192.168.0.1\nports: 80, 443, 8080\n"
	testutil.AssertNoError(t, os.WriteFile("test_slice.yaml", []byte(yamlContent), 0644))
	defer os.Remove("test_slice.yaml")

	type sliceCfg struct {
		IPs   []string `wcli:"IPS"`
		Ports []int    `wcli:"PORTS"`
	}

	var cfg sliceCfg
	err := config.Load(&cfg, config.WithFiles("test_slice.yaml"))
	testutil.AssertNoError(t, err, "Load 실패")

	expectedIPs := []string{"127.0.0.1", "10.0.0.1", "192.168.0.1"}
	testutil.AssertTruef(t, reflect.DeepEqual(cfg.IPs, expectedIPs), "IPs 바인딩 실패: %v, 기대: %v", cfg.IPs, expectedIPs)

	expectedPorts := []int{80, 443, 8080}
	testutil.AssertTruef(t, reflect.DeepEqual(cfg.Ports, expectedPorts), "Ports 바인딩 실패: %v, 기대: %v", cfg.Ports, expectedPorts)
}

// TestLoadSliceOfStructBinding YAML 리스트-오브-맵을 구조체 슬라이스로 바인딩하는 것을 검증합니다.
// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadSliceOfStructBinding(t *testing.T) {
	resetConfigState(t)
	yamlContent := `
servers:
  - name: alpha
    host: localhost
    port: 8080
  - name: beta
    host: example.com
    port: 9090
`
	testutil.AssertNoError(t, os.WriteFile("test_slice_struct.yaml", []byte(yamlContent), 0644))
	defer os.Remove("test_slice_struct.yaml")

	type serverCfg struct {
		Name string `wcli:"name"`
		Host string `wcli:"host"`
		Port int    `wcli:"port"`
	}
	type sliceCfg struct {
		Servers []serverCfg `wcli:"servers"`
	}

	var cfg sliceCfg
	err := config.Load(&cfg, config.WithFiles("test_slice_struct.yaml"))
	testutil.AssertNoError(t, err, "Load 실패")

	testutil.AssertLen(t, cfg.Servers, 2, "Servers 길이 불일치")
	expected := []serverCfg{
		{Name: "alpha", Host: "localhost", Port: 8080},
		{Name: "beta", Host: "example.com", Port: 9090},
	}
	testutil.AssertTruef(t, reflect.DeepEqual(cfg.Servers, expected), "Servers 바인딩 실패.\n실제: %+v\n기대: %+v", cfg.Servers, expected)
}

// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadArrayBindingAcrossFormats(t *testing.T) {
	tests := []struct {
		name          string
		path          string
		content       string
		expectedIPs   []string
		expectedPorts []int
		expectedEmpty []string
	}{
		{
			name:          "json",
			path:          "test_array.json",
			content:       `{"ips":["127.0.0.1","10.0.0.1"],"ports":[80,443],"empty":[]}`,
			expectedIPs:   []string{"127.0.0.1", "10.0.0.1"},
			expectedPorts: []int{80, 443},
			expectedEmpty: []string{},
		},
		{
			name:          "yaml",
			path:          "test_array.yaml",
			content:       "ips:\n  - 127.0.0.1\n  - 10.0.0.1\nports: [80, 443]\nempty: []\n",
			expectedIPs:   []string{"127.0.0.1", "10.0.0.1"},
			expectedPorts: []int{80, 443},
			expectedEmpty: []string{},
		},
		{
			name:          "toml",
			path:          "test_array.toml",
			content:       "ips = [\"127.0.0.1\", \"10.0.0.1\"]\nports = [80, 443]\nempty = []\n",
			expectedIPs:   []string{"127.0.0.1", "10.0.0.1"},
			expectedPorts: []int{80, 443},
			expectedEmpty: []string{},
		},
	}

	type arrayCfg struct {
		IPs   []string `wcli:"IPS"`
		Ports []int    `wcli:"PORTS"`
		Empty []string `wcli:"EMPTY"`
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState(t)
			testutil.AssertNoError(t, os.WriteFile(tt.path, []byte(tt.content), 0644))
			defer os.Remove(tt.path)

			var cfg arrayCfg
			err := config.Load(&cfg, config.WithFiles(tt.path))
			testutil.AssertNoError(t, err, "Load 실패")

			testutil.AssertTruef(t, reflect.DeepEqual(cfg.IPs, tt.expectedIPs), "IPs 바인딩 실패: got=%v want=%v", cfg.IPs, tt.expectedIPs)
			testutil.AssertTruef(t, reflect.DeepEqual(cfg.Ports, tt.expectedPorts), "Ports 바인딩 실패: got=%v want=%v", cfg.Ports, tt.expectedPorts)
			testutil.AssertTruef(t, reflect.DeepEqual(cfg.Empty, tt.expectedEmpty), "Empty 바인딩 실패: got=%v want=%v", cfg.Empty, tt.expectedEmpty)
		})
	}
}

// TestLoadYAMLParseErrorPropagates YAML/TOML 파싱 실패 시 config.Load가 에러를
// 삼키지 않고 실제로 반환하는지 확인합니다(loadBindSource 내부의 err 변수
// 섀도잉으로 파싱 에러가 무시되던 회귀를 방지).
// 작업 디렉토리의 고정 파일 경로와 전역 config 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestLoadYAMLParseErrorPropagates(t *testing.T) {
	resetConfigState(t)
	// bufio.Scanner의 기본 토큰 한도(약 64KB)를 넘는 한 줄을 만들어
	// parseYAMLContent가 scanner.Err()로 실제 에러를 반환하도록 강제한다.
	tooLong := "name: " + strings.Repeat("x", 70000) + "\n"
	testutil.AssertNoError(t, os.WriteFile("test_toolong.yaml", []byte(tooLong), 0644))
	defer os.Remove("test_toolong.yaml")

	type cfg struct {
		Name string `wcli:"name"`
	}
	var c cfg
	err := config.Load(&c, config.WithFiles("test_toolong.yaml"))
	testutil.AssertErrorf(t, err, "파싱 실패가 예상되었지만 config.Load가 에러 없이 성공했습니다 (c=%+v)", c)
}
