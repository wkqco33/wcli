package config_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// --- 글로벌 config store 테스트 (SetConfigFile / ReadInConfig / Get) ---

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestJSONConfig(t *testing.T) {
	resetConfigState(t)
	jsonContent := `{
		"app": {
			"name": "testapp",
			"port": 8080,
			"debug": true
		},
		"database": "postgresql"
	}`

	tmpFile, err := os.CreateTemp("", "config-*.json")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(jsonContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	config.SetConfigType("json")

	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	dbVal := config.Get("database")
	testutil.AssertEqualf(t, dbVal, "postgresql", "database 값 불일치")

	appName := config.Get("app.name")
	testutil.AssertEqualf(t, appName, "testapp", "app.name 값 불일치")

	portVal := config.Get("app.port")
	testutil.AssertTruef(t, portVal == 8080.0 || portVal == float64(8080), "app.port 값 불일치: %v (타입: %v)", portVal, reflect.TypeOf(portVal))

	debugVal := config.Get("app.debug")
	testutil.AssertTruef(t, debugVal == true, "app.debug 값 불일치: %v", debugVal)
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestINIConfig(t *testing.T) {
	resetConfigState(t)
	iniContent := `
# 글로벌 코멘트
database = postgresql

[server]
host = localhost
port = 9000
ssl = "false"
`
	tmpFile, err := os.CreateTemp("", "config-*.ini")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(iniContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	config.SetConfigType("ini")

	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	dbVal := config.Get("database")
	testutil.AssertEqualf(t, dbVal, "postgresql", "database 값 불일치")

	hostVal := config.Get("server.host")
	testutil.AssertEqualf(t, hostVal, "localhost", "server.host 값 불일치")

	portVal := config.Get("server.port")
	testutil.AssertEqualf(t, portVal, "9000", "server.port 값 불일치")

	sslVal := config.Get("server.ssl")
	testutil.AssertEqualf(t, sslVal, "false", "server.ssl 값 불일치")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestYAMLConfig(t *testing.T) {
	resetConfigState(t)
	yamlContent := `
app:
  name: testapp
  port: 8080
database: postgresql
`
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(yamlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	testutil.AssertEqualf(t, config.Get("database"), "postgresql", "database 값 불일치")
	testutil.AssertEqualf(t, config.Get("app.name"), "testapp", "app.name 값 불일치")
	testutil.AssertEqualf(t, config.Get("app.port"), "8080", "app.port 값 불일치")
}

// TestYAMLListOfMaps YAML 리스트-오브-맵 파싱을 검증합니다.
// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestYAMLListOfMaps(t *testing.T) {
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
	tmpFile, err := os.CreateTemp("", "config-list-*.yaml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(yamlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	servers, ok := config.Get("servers").([]any)
	testutil.AssertTruef(t, ok, "servers가 []any가 아님: %T", config.Get("servers"))
	testutil.AssertLen(t, servers, 2, "servers 길이 불일치")

	first, ok := servers[0].(map[string]any)
	testutil.AssertTruef(t, ok, "servers[0]이 map이 아님: %T", servers[0])
	testutil.AssertEqualf(t, first["name"], "alpha", "servers[0].name 불일치")
	testutil.AssertEqualf(t, first["host"], "localhost", "servers[0].host 불일치")
	testutil.AssertEqualf(t, first["port"], "8080", "servers[0].port 불일치")

	second, ok := servers[1].(map[string]any)
	testutil.AssertTruef(t, ok, "servers[1]이 map이 아님: %T", servers[1])
	testutil.AssertEqualf(t, second["name"], "beta", "servers[1].name 불일치")
	testutil.AssertEqualf(t, second["host"], "example.com", "servers[1].host 불일치")
}

// TestYAMLListOfMapsMixed 스칼라 리스트와 리스트-오브-맵이 혼재된 YAML 파싱을 검증합니다.
// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestYAMLListOfMapsMixed(t *testing.T) {
	resetConfigState(t)
	yamlContent := `
names:
  - foo
  - bar
servers:
  - name: alpha
    host: localhost
`
	tmpFile, err := os.CreateTemp("", "config-mixed-*.yaml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(yamlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	names, ok := config.Get("names").([]any)
	testutil.AssertTruef(t, ok && len(names) == 2, "names 파싱 실패: %v (%T)", config.Get("names"), config.Get("names"))
	testutil.AssertTruef(t, names[0] == "foo" && names[1] == "bar", "names 값 불일치: %v", names)

	servers, ok := config.Get("servers").([]any)
	testutil.AssertTruef(t, ok && len(servers) == 1, "servers 파싱 실패: %v (%T)", config.Get("servers"), config.Get("servers"))
	first, ok := servers[0].(map[string]any)
	testutil.AssertTruef(t, ok, "servers[0]이 map이 아님: %T", servers[0])
	testutil.AssertTruef(t, first["name"] == "alpha" && first["host"] == "localhost", "servers[0] 값 불일치: %v", first)
}

// TestYAMLListOfMapsSameIndent 키와 같은 들여쓰기에 리스트가 오는 경우를 검증합니다.
// (예: `server:\n- name: foo`)
// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestYAMLListOfMapsSameIndent(t *testing.T) {
	resetConfigState(t)
	yamlContent := `
server:
- name: alpha
  host: localhost
  port: 8080
- name: beta
  host: example.com
  port: 9090
`
	tmpFile, err := os.CreateTemp("", "config-sameindent-*.yaml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(yamlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	servers, ok := config.Get("server").([]any)
	testutil.AssertTruef(t, ok, "server가 []any가 아님: %T (%v)", config.Get("server"), config.Get("server"))
	testutil.AssertLen(t, servers, 2, "server 길이 불일치")

	first, ok := servers[0].(map[string]any)
	testutil.AssertTruef(t, ok, "server[0]이 map이 아님: %T", servers[0])
	testutil.AssertTruef(t, first["name"] == "alpha" && first["host"] == "localhost" && first["port"] == "8080", "server[0] 값 불일치: %v", first)

	second, ok := servers[1].(map[string]any)
	testutil.AssertTruef(t, ok, "server[1]이 map이 아님: %T", servers[1])
	testutil.AssertTruef(t, second["name"] == "beta" && second["host"] == "example.com" && second["port"] == "9090", "server[1] 값 불일치: %v", second)
}

// TestYAMLListOfMapsSameIndentNested 중첩 맵 안에서 키와 같은 들여쓰기에 리스트가 오는 경우를 검증합니다.
// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestYAMLListOfMapsSameIndentNested(t *testing.T) {
	resetConfigState(t)
	yamlContent := `
app:
  server:
  - name: alpha
    host: localhost
  other: value
`
	tmpFile, err := os.CreateTemp("", "config-sameindent-nested-*.yaml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(yamlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	servers, ok := config.Get("app.server").([]any)
	testutil.AssertTruef(t, ok, "app.server가 []any가 아님: %T (%v)", config.Get("app.server"), config.Get("app.server"))
	testutil.AssertLen(t, servers, 1, "app.server 길이 불일치")
	first, ok := servers[0].(map[string]any)
	testutil.AssertTruef(t, ok, "app.server[0]이 map이 아님: %T", servers[0])
	testutil.AssertTruef(t, first["name"] == "alpha" && first["host"] == "localhost", "app.server[0] 값 불일치: %v", first)

	testutil.AssertEqualf(t, config.Get("app.other"), "value", "app.other 값 불일치")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestTOMLConfig(t *testing.T) {
	resetConfigState(t)
	tomlContent := `
database = "postgresql"

[app]
name = "testapp"
port = "8080"
`
	tmpFile, err := os.CreateTemp("", "config-*.toml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(tomlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	testutil.AssertEqualf(t, config.Get("database"), "postgresql", "database 값 불일치")
	testutil.AssertEqualf(t, config.Get("app.name"), "testapp", "app.name 값 불일치")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestDotEnvConfig(t *testing.T) {
	resetConfigState(t)
	envContent := `
# 환경 설정
DATABASE=postgresql
APP_NAME=testapp
APP_PORT=8080
`
	tmpFile, err := os.CreateTemp("", "config-*.env")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(envContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	testutil.AssertEqualf(t, config.Get("DATABASE"), "postgresql", "DATABASE 값 불일치")
	testutil.AssertEqualf(t, config.Get("APP_NAME"), "testapp", "APP_NAME 값 불일치")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestTOMLNestedSection(t *testing.T) {
	resetConfigState(t)
	tomlContent := `
[server]
host = "localhost"
port = "8080"

[server.tls]
cert = "/etc/ssl/cert.pem"
key = "/etc/ssl/key.pem"
`
	tmpFile, err := os.CreateTemp("", "config-nested-*.toml")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(tomlContent))
	testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

	testutil.AssertEqualf(t, config.Get("server.host"), "localhost", "server.host 불일치")
	testutil.AssertEqualf(t, config.Get("server.tls.cert"), "/etc/ssl/cert.pem", "server.tls.cert 불일치")
	testutil.AssertEqualf(t, config.Get("server.tls.key"), "/etc/ssl/key.pem", "server.tls.key 불일치")
}

// 전역 config store 상태를 사용하므로 t.Parallel을 사용하지 않습니다.
func TestConfigArraySupportAcrossFormats(t *testing.T) {
	tests := []struct {
		name         string
		ext          string
		content      string
		expectedIPs  []string
		expectedTags []string
		expectedNone []string
	}{
		{
			name:         "json",
			ext:          ".json",
			content:      `{"ips":["127.0.0.1","10.0.0.1"],"tags":["prod"],"empty":[]}`,
			expectedIPs:  []string{"127.0.0.1", "10.0.0.1"},
			expectedTags: []string{"prod"},
			expectedNone: []string{},
		},
		{
			name: "yaml",
			ext:  ".yaml",
			content: "ips:\n" +
				"  - 127.0.0.1\n" +
				"  - 10.0.0.1\n" +
				"tags: [prod]\n" +
				"empty: []\n",
			expectedIPs:  []string{"127.0.0.1", "10.0.0.1"},
			expectedTags: []string{"prod"},
			expectedNone: []string{},
		},
		{
			name:         "toml",
			ext:          ".toml",
			content:      "ips = [\"127.0.0.1\", \"10.0.0.1\"]\ntags = [\"prod\"]\nempty = []\n",
			expectedIPs:  []string{"127.0.0.1", "10.0.0.1"},
			expectedTags: []string{"prod"},
			expectedNone: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfigState(t)
			tmpFile, err := os.CreateTemp("", "config-array-*"+tt.ext)
			testutil.AssertNoError(t, err, "임시 파일 생성 실패")
			defer os.Remove(tmpFile.Name())
			_, err = tmpFile.Write([]byte(tt.content))
			testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
			tmpFile.Close()

			config.SetConfigFile(tmpFile.Name())
			if tt.ext == ".json" {
				config.SetConfigType("json")
			}
			testutil.AssertNoError(t, config.ReadInConfig(), "ReadInConfig 실패")

			gotIPs := config.GetStringSlice("ips")
			testutil.AssertTruef(t, reflect.DeepEqual(gotIPs, tt.expectedIPs), "ips 배열 파싱 실패: got=%v want=%v", gotIPs, tt.expectedIPs)
			gotTags := config.GetStringSlice("tags")
			testutil.AssertTruef(t, reflect.DeepEqual(gotTags, tt.expectedTags), "tags 단일 배열 파싱 실패: got=%v want=%v", gotTags, tt.expectedTags)
			gotEmpty := config.GetStringSlice("empty")
			testutil.AssertTruef(t, reflect.DeepEqual(gotEmpty, tt.expectedNone), "empty 배열 파싱 실패: got=%v want=%v", gotEmpty, tt.expectedNone)
		})
	}
}
