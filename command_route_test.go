package wcli_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestRouteWithFlagsBeforeSubcommand 서브커맨드 앞에 플래그가 온 경우에도
// 플래그 파싱 후 라우팅이 수행되는지 검증합니다. (예: `root --config X sub`)
func TestRouteWithFlagsBeforeSubcommand(t *testing.T) {
	t.Parallel()

	var configVal string
	var subRan bool
	var subArgs []string

	root := &wcli.Command{
		Use:           "root",
		SilenceErrors: true,
	}
	root.PersistentFlags().StringVar(&configVal, "config", "c", "", "설정 파일")

	sub := &wcli.Command{
		Use: "sub",
		Run: func(ctx *wcli.Context) error {
			subRan = true
			subArgs = append([]string(nil), ctx.Args...)
			return nil
		},
	}
	root.AddCommand(sub)

	t.Run("서브커맨드 앞에 persistent 플래그", func(t *testing.T) {
		configVal = ""
		subRan = false
		subArgs = nil

		err := root.Execute([]string{"--config", "prod.yaml", "sub", "nodes"})
		if err != nil {
			t.Fatalf("실행 실패: %v", err)
		}
		if !subRan {
			t.Fatal("서브커맨드가 실행되어야 함")
		}
		if configVal != "prod.yaml" {
			t.Errorf("config 값 불일치. 예상: prod.yaml, 실제: %s", configVal)
		}
		if !reflect.DeepEqual(subArgs, []string{"nodes"}) {
			t.Errorf("서브커맨드 인자 불일치. 예상: [nodes], 실제: %v", subArgs)
		}
	})

	t.Run("서브커맨드 앞에 인라인 플래그", func(t *testing.T) {
		configVal = ""
		subRan = false

		err := root.Execute([]string{"--config=dev.yaml", "sub"})
		if err != nil {
			t.Fatalf("실행 실패: %v", err)
		}
		if !subRan {
			t.Fatal("서브커맨드가 실행되어야 함")
		}
		if configVal != "dev.yaml" {
			t.Errorf("config 값 불일치. 예상: dev.yaml, 실제: %s", configVal)
		}
	})

	t.Run("서브커맨드 뒤에 플래그 (기존 동작 유지)", func(t *testing.T) {
		configVal = ""
		subRan = false

		err := root.Execute([]string{"sub", "--config", "after.yaml"})
		if err != nil {
			t.Fatalf("실행 실패: %v", err)
		}
		if !subRan {
			t.Fatal("서브커맨드가 실행되어야 함")
		}
		if configVal != "after.yaml" {
			t.Errorf("config 값 불일치. 예상: after.yaml, 실제: %s", configVal)
		}
	})
}

// TestHelpFlagBeforeSubcommand 서브커맨드 앞에 플래그가 있고 서브커맨드 뒤에 --help가 온 경우,
// 루트가 아닌 서브커맨드의 도움말이 출력되는지 검증합니다.
func TestHelpFlagBeforeSubcommand(t *testing.T) {
	t.Parallel()

	var outBuf strings.Builder
	root := &wcli.Command{
		Use:       "root",
		OutWriter: &outBuf,
	}
	root.PersistentFlags().StringVar(new(string), "config", "c", "", "설정 파일")

	sub := &wcli.Command{
		Use: "sub",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	root.AddCommand(sub)

	err := root.Execute([]string{"--config", "x.yaml", "sub", "--help"})
	if err != nil {
		t.Fatalf("실행 실패: %v", err)
	}
	out := outBuf.String()
	if !strings.Contains(out, "sub") {
		t.Errorf("서브커맨드 도움말이 출력되어야 함. 실제 출력: %q", out)
	}
	if strings.Contains(out, "root") && !strings.Contains(out, "Usage:") {
		// 루트 도움말이 아닌지 확인 (루트 도움말에는 Usage: root가 포함됨)
		t.Errorf("루트 도움말이 출력됨: %q", out)
	}
}

// TestVersionFlagBeforeSubcommand 서브커맨드 앞에 --version이 오면 루트 버전이,
// 서브커맨드 뒤에 --version이 오면 서브커맨드 버전이 출력되는지 검증합니다.
func TestVersionFlagBeforeSubcommand(t *testing.T) {
	t.Parallel()

	var outBuf strings.Builder
	root := &wcli.Command{
		Use:       "root",
		Version:   "root v1.0.0",
		OutWriter: &outBuf,
	}
	sub := &wcli.Command{
		Use:     "sub",
		Version: "sub v2.0.0",
		Run:     func(ctx *wcli.Context) error { return nil },
	}
	root.AddCommand(sub)

	t.Run("서브커맨드 앞 --version → 루트 버전", func(t *testing.T) {
		outBuf.Reset()
		err := root.Execute([]string{"--version", "sub"})
		if err != nil {
			t.Fatalf("실행 실패: %v", err)
		}
		if !strings.Contains(outBuf.String(), "root v1.0.0") {
			t.Errorf("루트 버전이 출력되어야 함: %q", outBuf.String())
		}
	})

	t.Run("서브커맨드 뒤 --version → 서브커맨드 버전", func(t *testing.T) {
		outBuf.Reset()
		err := root.Execute([]string{"sub", "--version"})
		if err != nil {
			t.Fatalf("실행 실패: %v", err)
		}
		if !strings.Contains(outBuf.String(), "sub v2.0.0") {
			t.Errorf("서브커맨드 버전이 출력되어야 함: %q", outBuf.String())
		}
	})
}

// TestUnknownPositionalStopsSubcommandRouting 서브커맨드는 플래그 뒤에만 올 수 있으며,
// 첫 번째 비-플래그 토큰이 서브커맨드가 아니면 뒤의 서브커맨드 이름으로 라우팅하지 않는다.
func TestUnknownPositionalStopsSubcommandRouting(t *testing.T) {
	t.Parallel()

	var rootArgs []string
	var subRan bool

	root := &wcli.Command{
		Use:           "app",
		SilenceErrors: true,
		Run: func(ctx *wcli.Context) error {
			rootArgs = append([]string(nil), ctx.Args...)
			return nil
		},
	}
	root.AddCommand(&wcli.Command{
		Use: "status",
		Run: func(ctx *wcli.Context) error {
			subRan = true
			return nil
		},
	})

	_, _, err := testutil.ExecuteCommand(root, "foo", "status")
	testutil.AssertNoError(t, err)
	testutil.AssertFalse(t, subRan, "서브커맨드가 라우팅되면 안 됨")
	testutil.AssertLen(t, rootArgs, 2)
	testutil.AssertEqual(t, rootArgs[0], "foo")
	testutil.AssertEqual(t, rootArgs[1], "status")
}

// TestNearMissPositionalRunsWhenRunDefined 커맨드에 Run이 있으면 서브커맨드 이름과
// 유사한 positional 토큰도 unknown command 제안 에러 대신 Run의 인자로 전달된다.
func TestNearMissPositionalRunsWhenRunDefined(t *testing.T) {
	t.Parallel()

	var rootArgs []string
	var subRan bool

	root := &wcli.Command{
		Use:           "app",
		SilenceErrors: true,
		Run: func(ctx *wcli.Context) error {
			rootArgs = append([]string(nil), ctx.Args...)
			return nil
		},
	}
	root.AddCommand(&wcli.Command{
		Use: "sub",
		Run: func(ctx *wcli.Context) error {
			subRan = true
			return nil
		},
	})

	_, _, err := testutil.ExecuteCommand(root, "subs")
	testutil.AssertNoError(t, err)
	testutil.AssertFalse(t, subRan, "서브커맨드가 라우팅되면 안 됨")
	testutil.AssertLen(t, rootArgs, 1)
	testutil.AssertEqual(t, rootArgs[0], "subs")
}

// TestSuggestCommandsDeterministicOrder 유사 커맨드 제안은 맵 순회와 무관하게 항상 같은 순서로 반환된다.
func TestSuggestCommandsDeterministicOrder(t *testing.T) {
	t.Parallel()

	const want = "unknown command \"hat\"\n\nDid you mean?\n  bat\n  cat"

	for i := 0; i < 20; i++ {
		root := &wcli.Command{Use: "app", SilenceErrors: true}
		root.AddCommand(&wcli.Command{Use: "cat"})
		root.AddCommand(&wcli.Command{Use: "bat"})

		_, _, err := testutil.ExecuteCommand(root, "hat")
		testutil.AssertError(t, err)
		testutil.AssertEqual(t, err.Error(), want)
	}
}

// TestSubcommandAfterClusterValueFlag 결합 단축 플래그(-vo file.txt) 뒤에 오는 서브커맨드도 라우팅되어야 합니다.
func TestSubcommandAfterClusterValueFlag(t *testing.T) {
	t.Parallel()

	var subRan bool
	var gotOut string

	root := &wcli.Command{Use: "app", SilenceErrors: true}
	root.PersistentFlags().BoolVar(new(bool), "verbose", "v", false, "verbose")
	root.PersistentFlags().StringVar(&gotOut, "out", "o", "", "output")
	sub := &wcli.Command{
		Use: "status",
		Run: func(ctx *wcli.Context) error {
			subRan = true
			return nil
		},
	}
	sub.Flags().StringVar(&gotOut, "out", "o", "", "output")
	root.AddCommand(sub)

	_, _, err := testutil.ExecuteCommand(root, "-vo", "file.txt", "status")
	testutil.AssertNoError(t, err)
	testutil.AssertTrue(t, subRan, "서브커맨드가 라우팅되어야 함")
}

// TestHelpShortFlagClusterWithValueH h가 값 플래그의 단축키로 등록되면 -hlocalhost를 도움말로 오인하지 않아야 합니다.
func TestHelpShortFlagClusterWithValueH(t *testing.T) {
	t.Parallel()

	var host string
	var ran bool

	root := &wcli.Command{
		Use:           "demo",
		SilenceErrors: true,
		Run: func(ctx *wcli.Context) error {
			ran = true
			return nil
		},
	}
	root.Flags().StringVar(&host, "host", "h", "", "host")
	root.Flags().BoolVar(new(bool), "verbose", "v", false, "verbose")

	_, _, err := testutil.ExecuteCommand(root, "-hlocalhost", "-v")
	testutil.AssertNoError(t, err)
	testutil.AssertTrue(t, ran, "도움말이 아니라 Run이 실행되어야 함")
	testutil.AssertEqual(t, host, "localhost")
}
