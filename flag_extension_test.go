package wcli_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// 프로세스 환경변수를 변경하므로 t.Parallel()을 호출하지 않습니다.
func TestFlagBindEnv(t *testing.T) {
	var token string
	fs := wcli.NewFlagSet()
	fs.StringVar(&token, "token", "t", "", "API Token")

	err := fs.BindEnv("token", "WCLI_TEST_TOKEN")
	testutil.AssertNoError(t, err, "BindEnv 실패")

	// 1. 환경 변수가 없을 때는 빈 문자열 유지
	os.Unsetenv("WCLI_TEST_TOKEN")
	_, err = fs.Parse([]string{})
	testutil.AssertNoError(t, err, "Parse 실패")
	testutil.AssertNoError(t, fs.Validate(), "Validate 실패")
	testutil.AssertEqual(t, token, "", "token이 빈 값이어야 함")

	// 2. 환경 변수가 설정되면 자동으로 주입 확인
	os.Setenv("WCLI_TEST_TOKEN", "example-env-token")
	defer os.Unsetenv("WCLI_TEST_TOKEN")

	// Parse 수행 후 Validate 시 환경변수 바인딩이 일어남
	fs = wcli.NewFlagSet()
	fs.StringVar(&token, "token", "t", "", "API Token")
	_ = fs.BindEnv("token", "WCLI_TEST_TOKEN")

	_, err = fs.Parse([]string{})
	testutil.AssertNoError(t, err, "Parse 실패")
	testutil.AssertNoError(t, fs.Validate(), "Validate 실패")
	testutil.AssertEqual(t, token, "example-env-token", "token에 환경 변수 값이 바인딩되지 않음")
}

// 프로세스 환경변수와 전역 config를 사용하므로 t.Parallel()을 호출하지 않습니다.
func TestFlagPriorityChain(t *testing.T) {
	// 임시 JSON 설정 파일 준비
	jsonContent := `{"server": {"host": "config-host"}}`
	tmpFile, err := os.CreateTemp("", "config-*.json")
	testutil.AssertNoError(t, err, "임시 파일 생성 실패")
	defer os.Remove(tmpFile.Name())
	_, _ = tmpFile.Write([]byte(jsonContent))
	tmpFile.Close()

	config.SetConfigFile(tmpFile.Name())
	config.SetConfigType("json")
	_ = config.ReadInConfig()

	// 1. 설정파일 매핑 작동 검증 (플래그, 환경변수 없을 시)
	var host string
	fs := wcli.NewFlagSet()
	fs.StringVar(&host, "host", "h", "default-host", "Server Host")
	_ = fs.BindEnv("host", "WCLI_TEST_HOST")
	_ = fs.BindConfig("host", "server.host")

	os.Unsetenv("WCLI_TEST_HOST")
	_, _ = fs.Parse([]string{})
	_ = fs.Validate()
	testutil.AssertEqual(t, host, "config-host", "설정파일 값 매핑 실패")

	// 2. 환경변수 우선순위 검증 (설정파일이 있어도 환경변수가 덮어씀)
	os.Setenv("WCLI_TEST_HOST", "env-host")
	defer os.Unsetenv("WCLI_TEST_HOST")

	fs = wcli.NewFlagSet()
	fs.StringVar(&host, "host", "h", "default-host", "Server Host")
	_ = fs.BindEnv("host", "WCLI_TEST_HOST")
	_ = fs.BindConfig("host", "server.host")

	_, _ = fs.Parse([]string{})
	_ = fs.Validate()
	testutil.AssertEqual(t, host, "env-host", "환경변수 우선순위 적용 실패")

	// 3. CLI 플래그 최우선순위 검증 (설정파일, 환경변수가 있어도 CLI 값이 덮어씀)
	fs = wcli.NewFlagSet()
	fs.StringVar(&host, "host", "h", "default-host", "Server Host")
	_ = fs.BindEnv("host", "WCLI_TEST_HOST")
	_ = fs.BindConfig("host", "server.host")

	_, _ = fs.Parse([]string{"--host", "cli-host"})
	_ = fs.Validate()
	testutil.AssertEqual(t, host, "cli-host", "CLI 플래그 최우선 적용 실패")
}

// 전역 config 상태를 초기화하므로 t.Parallel()을 호출하지 않습니다.
func TestBindConfigStringSliceAcrossFormats(t *testing.T) {
	tests := []struct {
		name     string
		ext      string
		content  string
		expected []string
	}{
		{
			name:     "json",
			ext:      ".json",
			content:  `{"server":{"tags":["blue","green"]}}`,
			expected: []string{"blue", "green"},
		},
		{
			name: "yaml",
			ext:  ".yaml",
			content: "server:\n" +
				"  tags:\n" +
				"    - blue\n" +
				"    - green\n",
			expected: []string{"blue", "green"},
		},
		{
			name:     "toml",
			ext:      ".toml",
			content:  "[server]\ntags = [\"blue\", \"green\"]\n",
			expected: []string{"blue", "green"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.Reset()
			tmpFile, err := os.CreateTemp("", "flag-config-*"+tt.ext)
			testutil.AssertNoError(t, err, "임시 파일 생성 실패")
			defer os.Remove(tmpFile.Name())
			_, err = tmpFile.Write([]byte(tt.content))
			testutil.AssertNoError(t, err, "임시 파일 쓰기 실패")
			tmpFile.Close()

			config.SetConfigFile(tmpFile.Name())
			if tt.ext == ".json" {
				config.SetConfigType("json")
			}
			err = config.ReadInConfig()
			testutil.AssertNoError(t, err, "ReadInConfig 실패")

			tags := []string{"default"}
			fs := wcli.NewFlagSet()
			fs.StringSliceVar(&tags, "tag", "", []string{"default"}, "태그")
			err = fs.BindConfig("tag", "server.tags")
			testutil.AssertNoError(t, err, "BindConfig 실패")

			_, err = fs.Parse(nil)
			testutil.AssertNoError(t, err, "Parse 실패")
			err = fs.Validate()
			testutil.AssertNoError(t, err, "Validate 실패")
			testutil.AssertTruef(t, reflect.DeepEqual(tags, tt.expected),
				"BindConfig 배열 바인딩 실패: got=%v want=%v", tags, tt.expected)
		})
	}
}

func TestFlagMarkAllowed(t *testing.T) {
	t.Parallel()

	var mode string
	fs := wcli.NewFlagSet()
	fs.StringVar(&mode, "mode", "m", "", "실행 모드")
	err := fs.MarkAllowed("mode", "dev", "staging", "prod")
	testutil.AssertNoError(t, err, "MarkAllowed 실패")

	// 1. 허용된 값 -> 정상
	_, err = fs.Parse([]string{"--mode", "dev"})
	testutil.AssertNoError(t, err, "Parse 실패")
	testutil.AssertNoError(t, fs.Validate(), "'dev'는 허용된 값이므로 Validate 통과해야 함")

	// 2. 허용되지 않은 값 -> 에러
	fs = wcli.NewFlagSet()
	fs.StringVar(&mode, "mode", "m", "", "실행 모드")
	_ = fs.MarkAllowed("mode", "dev", "staging", "prod")

	_, err = fs.Parse([]string{"--mode", "invalid"})
	testutil.AssertNoError(t, err, "Parse 실패")
	err = fs.Validate()
	testutil.AssertError(t, err, "허용되지 않은 값이므로 Validate 에러가 발생해야 함")
	testutil.AssertContains(t, err.Error(), "must be one of", "에러 메시지에 'must be one of' 포함 기대")
}

// TestEnvBoundStringSliceReplacesDefault 환경변수로 공급된 문자열 슬라이스 플래그는
// 기본값에 누적되지 않고 쉼표 구분으로 분리되어 값을 대체한다.
func TestEnvBoundStringSliceReplacesDefault(t *testing.T) {
	t.Parallel()

	t.Run("환경변수 값으로 기본값 대체", func(t *testing.T) {
		t.Parallel()

		const key = "WCLI_TEST_TAGS"
		var tags []string
		fs := wcli.NewFlagSet()
		fs.StringSliceVar(&tags, "tag", "", []string{"default"}, "태그")
		err := fs.BindEnv("tag", key)
		testutil.AssertNoError(t, err, "BindEnv 실패")
		fs.SetLookupEnv(func(k string) (string, bool) {
			if k == key {
				return "blue,green", true
			}
			return "", false
		})

		_, err = fs.Parse(nil)
		testutil.AssertNoError(t, err)
		testutil.AssertNoError(t, fs.Validate())
		testutil.AssertLen(t, tags, 2)
		testutil.AssertEqual(t, tags[0], "blue")
		testutil.AssertEqual(t, tags[1], "green")
	})

	t.Run("CLI 인자는 기본값에 누적", func(t *testing.T) {
		t.Parallel()

		var tags []string
		fs := wcli.NewFlagSet()
		fs.StringSliceVar(&tags, "tag", "", []string{"default"}, "태그")

		_, err := fs.Parse([]string{"--tag", "blue"})
		testutil.AssertNoError(t, err)
		testutil.AssertNoError(t, fs.Validate())
		testutil.AssertLen(t, tags, 2)
		testutil.AssertEqual(t, tags[0], "default")
		testutil.AssertEqual(t, tags[1], "blue")
	})
}

// TestPersistentFlagInjectedGettersSurviveMerge 하위 커맨드의 로컬 플래그를 병합해도
// 루트 persistent 플래그셋에 주입한 env/config 조회 함수가 기본값으로 덮이지 않아야 한다.
func TestPersistentFlagInjectedGettersSurviveMerge(t *testing.T) {
	t.Parallel()

	t.Run("주입한 env 조회 함수 유지", func(t *testing.T) {
		t.Parallel()

		const key = "WCLI_TEST_MERGE_ENV_ISOLATION"
		var token string
		var subRan bool

		root := &wcli.Command{Use: "app", SilenceErrors: true}
		root.PersistentFlags().StringVar(&token, "token", "t", "default", "토큰")
		err := root.PersistentFlags().BindEnv("token", key)
		testutil.AssertNoError(t, err, "BindEnv 실패")
		root.PersistentFlags().SetLookupEnv(func(k string) (string, bool) {
			if k == key {
				return "from-mock", true
			}
			return "", false
		})

		sub := &wcli.Command{
			Use: "sub",
			Run: func(ctx *wcli.Context) error {
				subRan = true
				return nil
			},
		}
		sub.Flags().BoolVar(new(bool), "local", "", false, "로컬 플래그")
		root.AddCommand(sub)

		_, _, err = testutil.ExecuteCommand(root, "sub")
		testutil.AssertNoError(t, err)
		testutil.AssertTrue(t, subRan, "하위 커맨드가 실행되어야 함")
		testutil.AssertEqual(t, token, "from-mock")
	})

	t.Run("주입한 config 조회 함수 유지", func(t *testing.T) {
		t.Parallel()

		const key = "server.token"
		var token string
		var subRan bool

		root := &wcli.Command{Use: "app", SilenceErrors: true}
		root.PersistentFlags().StringVar(&token, "token", "t", "default", "토큰")
		err := root.PersistentFlags().BindConfig("token", key)
		testutil.AssertNoError(t, err, "BindConfig 실패")
		root.PersistentFlags().SetConfigGetter(func(k string) any {
			if k == key {
				return "from-config"
			}
			return nil
		})

		sub := &wcli.Command{
			Use: "sub",
			Run: func(ctx *wcli.Context) error {
				subRan = true
				return nil
			},
		}
		sub.Flags().BoolVar(new(bool), "local", "", false, "로컬 플래그")
		root.AddCommand(sub)

		_, _, err = testutil.ExecuteCommand(root, "sub")
		testutil.AssertNoError(t, err)
		testutil.AssertTrue(t, subRan, "하위 커맨드가 실행되어야 함")
		testutil.AssertEqual(t, token, "from-config")
	})
}
