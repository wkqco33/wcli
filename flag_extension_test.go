package wcli_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

func TestFlagBindEnv(t *testing.T) {
	var token string
	fs := wcli.NewFlagSet()
	fs.StringVar(&token, "token", "t", "", "API Token")

	err := fs.BindEnv("token", "WCLI_TEST_TOKEN")
	if err != nil {
		t.Fatalf("BindEnv 실패: %v", err)
	}

	// 1. 환경 변수가 없을 때는 빈 문자열 유지
	os.Unsetenv("WCLI_TEST_TOKEN")
	_, err = fs.Parse([]string{})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if err := fs.Validate(); err != nil {
		t.Fatalf("Validate 실패: %v", err)
	}
	if token != "" {
		t.Errorf("token이 빈 값이어야 함, 실제: %q", token)
	}

	// 2. 환경 변수가 설정되면 자동으로 주입 확인
	os.Setenv("WCLI_TEST_TOKEN", "example-env-token")
	defer os.Unsetenv("WCLI_TEST_TOKEN")

	// Parse 수행 후 Validate 시 환경변수 바인딩이 일어남
	fs = wcli.NewFlagSet()
	fs.StringVar(&token, "token", "t", "", "API Token")
	_ = fs.BindEnv("token", "WCLI_TEST_TOKEN")

	_, err = fs.Parse([]string{})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if err := fs.Validate(); err != nil {
		t.Fatalf("Validate 실패: %v", err)
	}
	if token != "example-env-token" {
		t.Errorf("token에 환경 변수 값이 바인딩되지 않음, 실제: %q", token)
	}
}

func TestFlagPriorityChain(t *testing.T) {
	// 임시 JSON 설정 파일 준비
	jsonContent := `{"server": {"host": "config-host"}}`
	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatalf("임시 파일 생성 실패: %v", err)
	}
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
	if host != "config-host" {
		t.Errorf("설정파일 값 매핑 실패: 예상 config-host, 실제 %q", host)
	}

	// 2. 환경변수 우선순위 검증 (설정파일이 있어도 환경변수가 덮어씀)
	os.Setenv("WCLI_TEST_HOST", "env-host")
	defer os.Unsetenv("WCLI_TEST_HOST")

	fs = wcli.NewFlagSet()
	fs.StringVar(&host, "host", "h", "default-host", "Server Host")
	_ = fs.BindEnv("host", "WCLI_TEST_HOST")
	_ = fs.BindConfig("host", "server.host")

	_, _ = fs.Parse([]string{})
	_ = fs.Validate()
	if host != "env-host" {
		t.Errorf("환경변수 우선순위 적용 실패: 예상 env-host, 실제 %q", host)
	}

	// 3. CLI 플래그 최우선순위 검증 (설정파일, 환경변수가 있어도 CLI 값이 덮어씀)
	fs = wcli.NewFlagSet()
	fs.StringVar(&host, "host", "h", "default-host", "Server Host")
	_ = fs.BindEnv("host", "WCLI_TEST_HOST")
	_ = fs.BindConfig("host", "server.host")

	_, _ = fs.Parse([]string{"--host", "cli-host"})
	_ = fs.Validate()
	if host != "cli-host" {
		t.Errorf("CLI 플래그 최우선 적용 실패: 예상 cli-host, 실제 %q", host)
	}
}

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
			if err != nil {
				t.Fatalf("임시 파일 생성 실패: %v", err)
			}
			defer os.Remove(tmpFile.Name())
			if _, err := tmpFile.Write([]byte(tt.content)); err != nil {
				t.Fatalf("임시 파일 쓰기 실패: %v", err)
			}
			tmpFile.Close()

			config.SetConfigFile(tmpFile.Name())
			if tt.ext == ".json" {
				config.SetConfigType("json")
			}
			if err := config.ReadInConfig(); err != nil {
				t.Fatalf("ReadInConfig 실패: %v", err)
			}

			tags := []string{"default"}
			fs := wcli.NewFlagSet()
			fs.StringSliceVar(&tags, "tag", "", []string{"default"}, "태그")
			if err := fs.BindConfig("tag", "server.tags"); err != nil {
				t.Fatalf("BindConfig 실패: %v", err)
			}

			if _, err := fs.Parse(nil); err != nil {
				t.Fatalf("Parse 실패: %v", err)
			}
			if err := fs.Validate(); err != nil {
				t.Fatalf("Validate 실패: %v", err)
			}
			if !reflect.DeepEqual(tags, tt.expected) {
				t.Fatalf("BindConfig 배열 바인딩 실패: got=%v want=%v", tags, tt.expected)
			}
		})
	}
}

func TestFlagMarkAllowed(t *testing.T) {
	var mode string
	fs := wcli.NewFlagSet()
	fs.StringVar(&mode, "mode", "m", "", "실행 모드")
	if err := fs.MarkAllowed("mode", "dev", "staging", "prod"); err != nil {
		t.Fatalf("MarkAllowed 실패: %v", err)
	}

	// 1. 허용된 값 -> 정상
	_, err := fs.Parse([]string{"--mode", "dev"})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if err := fs.Validate(); err != nil {
		t.Errorf("'dev'는 허용된 값이므로 Validate 통과해야 함: %v", err)
	}

	// 2. 허용되지 않은 값 -> 에러
	fs = wcli.NewFlagSet()
	fs.StringVar(&mode, "mode", "m", "", "실행 모드")
	_ = fs.MarkAllowed("mode", "dev", "staging", "prod")

	_, err = fs.Parse([]string{"--mode", "invalid"})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	err = fs.Validate()
	if err == nil {
		t.Error("허용되지 않은 값이므로 Validate 에러가 발생해야 함")
	}
	if !strings.Contains(err.Error(), "must be one of") {
		t.Errorf("에러 메시지에 'must be one of' 포함 기대, 실제: %v", err)
	}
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
		if err := fs.BindEnv("tag", key); err != nil {
			t.Fatalf("BindEnv 실패: %v", err)
		}
		fs.SetLookupEnv(func(k string) (string, bool) {
			if k == key {
				return "blue,green", true
			}
			return "", false
		})

		_, err := fs.Parse(nil)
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
		if err := root.PersistentFlags().BindEnv("token", key); err != nil {
			t.Fatalf("BindEnv 실패: %v", err)
		}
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

		_, _, err := testutil.ExecuteCommand(root, "sub")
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
		if err := root.PersistentFlags().BindConfig("token", key); err != nil {
			t.Fatalf("BindConfig 실패: %v", err)
		}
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

		_, _, err := testutil.ExecuteCommand(root, "sub")
		testutil.AssertNoError(t, err)
		testutil.AssertTrue(t, subRan, "하위 커맨드가 실행되어야 함")
		testutil.AssertEqual(t, token, "from-config")
	})
}
