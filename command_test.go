package wcli_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
	"github.com/wkqco33/wcli/logging"
)

func TestCommandName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		use      string
		expected string
	}{
		{"serve", "serve"},
		{"serve [address]", "serve"},
		{"get [resource] [name]", "get"},
		{"", ""},
	}
	for _, tt := range tests {
		cmd := &wcli.Command{Use: tt.use}
		testutil.AssertEqual(t, cmd.Name(), tt.expected)
	}
}

func TestCommandAliases(t *testing.T) {
	t.Parallel()

	var ran bool
	root := &wcli.Command{Use: "root", Run: func(ctx *wcli.Context) error { return nil }}
	sub := &wcli.Command{
		Use:     "server",
		Aliases: []string{"serve", "s"},
		Run: func(ctx *wcli.Context) error {
			ran = true
			return nil
		},
	}
	root.AddCommand(sub)

	for _, name := range []string{"server", "serve", "s"} {
		ran = false
		err := root.Execute([]string{name})
		testutil.AssertNoErrorf(t, err, "alias %q 실행 실패", name)
		testutil.AssertTruef(t, ran, "alias %q 로 Run이 실행되지 않음", name)
	}
}

func TestOutWriter(t *testing.T) {
	t.Parallel()

	cmd := &wcli.Command{
		Use:   "testapp",
		Short: "test",
		Run:   func(ctx *wcli.Context) error { return nil },
	}

	stdout, _, err := testutil.ExecuteCommand(cmd, "--help")
	testutil.AssertNoError(t, err)
	testutil.AssertContains(t, stdout, "Usage:")
}

// TestSubCommandInheritsWriter 하위 커맨드가 부모의 OutWriter를 상속하되,
// 자식 구조체 필드는 변경되지 않아야 한다(멱등성/동시성 안전).
func TestSubCommandInheritsWriter(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	sub := &wcli.Command{
		Use: "child",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	root := &wcli.Command{
		Use:       "root",
		OutWriter: &buf,
	}
	root.AddCommand(sub)

	err := root.Execute([]string{"child", "--help"})
	testutil.AssertNoError(t, err, "실행 실패")
	testutil.AssertContains(t, buf.String(), "Usage:", "자식 도움말이 부모 OutWriter로 출력되어야 함")
	// 자식 구조체 필드는 건드리면 안 됨
	testutil.AssertTrue(t, sub.OutWriter == nil, "자식 OutWriter 필드가 실행 중 변경됨(mutation 발생)")

	// 두 번째 실행에 다른 Writer를 줘도 첫 실행의 Writer가 남아 오염시키지 않아야 함
	var buf2 bytes.Buffer
	root.OutWriter = &buf2
	err = root.Execute([]string{"child", "--help"})
	testutil.AssertNoError(t, err, "재실행 실패")
	testutil.AssertContains(t, buf2.String(), "Usage:", "재실행 시 새 OutWriter로 출력되어야 함")
}

func TestPersistentFlags(t *testing.T) {
	t.Parallel()

	var verbose bool
	var output string

	root := &wcli.Command{
		Use:           "root",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	root.PersistentFlags().BoolVar(&verbose, "verbose", "v", false, "상세 출력")

	sub := &wcli.Command{
		Use: "sub",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	sub.Flags().StringVar(&output, "output", "o", "", "출력 파일")
	root.AddCommand(sub)

	// 서브커맨드에서 부모의 persistent 플래그 사용
	err := root.Execute([]string{"sub", "--verbose", "--output", "file.txt"})
	testutil.AssertNoError(t, err, "persistent flag 테스트 실패")
	testutil.AssertTrue(t, verbose, "verbose가 true여야 함")
	testutil.AssertEqual(t, output, "file.txt", "output 불일치")
}

func TestPersistentHooks(t *testing.T) {
	t.Parallel()

	var order []string

	root := &wcli.Command{
		Use:           "root",
		SilenceErrors: true,
		PersistentPreRun: func(ctx *wcli.Context) error {
			order = append(order, "root-pre")
			return nil
		},
		PersistentPostRun: func(ctx *wcli.Context) error {
			order = append(order, "root-post")
			return nil
		},
		Run: func(ctx *wcli.Context) error { return nil },
	}

	sub := &wcli.Command{
		Use: "sub",
		PersistentPreRun: func(ctx *wcli.Context) error {
			order = append(order, "sub-pre")
			return nil
		},
		PersistentPostRun: func(ctx *wcli.Context) error {
			order = append(order, "sub-post")
			return nil
		},
		Run: func(ctx *wcli.Context) error {
			order = append(order, "run")
			return nil
		},
	}
	root.AddCommand(sub)

	err := root.Execute([]string{"sub"})
	testutil.AssertNoError(t, err, "실행 실패")
	// 루트→서브 순으로 PersistentPreRun, 서브→루트 순으로 PersistentPostRun
	expected := []string{"root-pre", "sub-pre", "run", "sub-post", "root-post"}
	testutil.AssertTruef(t, reflect.DeepEqual(order, expected),
		"훅 실행 순서 불일치.\n예상: %v\n실제: %v", expected, order)
}

func TestRequiredFlag(t *testing.T) {
	t.Parallel()

	var name string
	cmd := &wcli.Command{
		Use:           "testcmd",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().StringVar(&name, "name", "n", "", "이름")
	err := cmd.Flags().MarkRequired("name")
	testutil.AssertNoError(t, err, "MarkRequired 실패")

	// required 플래그 미설정 → 에러
	err = cmd.Execute([]string{})
	testutil.AssertError(t, err, "required 플래그 미설정 시 에러가 발생해야 함")

	// required 플래그 설정 → 정상
	err = cmd.Execute([]string{"--name", "alice"})
	testutil.AssertNoError(t, err, "required 플래그 설정 후 에러 없어야 함")
}

func TestFlagValidation(t *testing.T) {
	t.Parallel()

	var count int
	cmd := &wcli.Command{
		Use:           "testcmd",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().IntVar(&count, "count", "c", 0, "카운트")
	cmd.Flags().SetValidation("count", func(val string) error {
		if val == "0" {
			return fmt.Errorf("count must be > 0")
		}
		return nil
	})

	err := cmd.Execute([]string{"--count", "0"})
	testutil.AssertError(t, err, "검증 실패 시 에러가 발생해야 함")

	err = cmd.Execute([]string{"--count", "5"})
	testutil.AssertNoError(t, err, "검증 통과 후 에러 없어야 함")
}

func TestVersionFlag(t *testing.T) {
	t.Parallel()

	var buf strings.Builder
	cmd := &wcli.Command{
		Use:       "myapp",
		Version:   "1.2.3",
		OutWriter: &buf,
		Run:       func(ctx *wcli.Context) error { return nil },
	}

	err := cmd.Execute([]string{"--version"})
	testutil.AssertNoError(t, err, "--version 실행 실패")
	testutil.AssertContains(t, buf.String(), "1.2.3", "버전 출력에 '1.2.3'이 없음")
}

// TestVersionNotTriggeredAsFlagValue --version이 비-bool 플래그의 값으로 전달된 경우
// 버전 출력으로 오인하지 않아야 한다.
func TestVersionNotTriggeredAsFlagValue(t *testing.T) {
	t.Parallel()

	var buf strings.Builder
	var name string
	var ran bool
	cmd := &wcli.Command{
		Use:       "myapp",
		Version:   "1.2.3",
		OutWriter: &buf,
		Run:       func(ctx *wcli.Context) error { ran = true; return nil },
	}
	cmd.Flags().StringVar(&name, "name", "n", "", "이름")

	err := cmd.Execute([]string{"--name", "--version"})
	testutil.AssertNoError(t, err, "실행 실패")
	testutil.AssertTrue(t, ran, "Run이 실행되어야 함 (--version은 --name의 값)")
	testutil.AssertEqual(t, name, "--version", "--name 값이 '--version'이어야 함")
	testutil.AssertNotContains(t, buf.String(), "1.2.3", "버전이 출력되면 안 됨")
}

// TestDuplicateFlagPanics 같은 이름/단축키를 두 번 등록하면 panic해야 한다.
func TestDuplicateFlagPanics(t *testing.T) {
	t.Parallel()

	t.Run("같은 이름", func(t *testing.T) {
		var a, b string
		fs := wcli.NewFlagSet()
		fs.StringVar(&a, "out", "o", "", "")
		testutil.AssertPanics(t, func() {
			fs.StringVar(&b, "out", "", "", "")
		}, "중복 이름 등록 시 panic해야 함")
	})
	t.Run("같은 단축키", func(t *testing.T) {
		var a, b string
		fs := wcli.NewFlagSet()
		fs.StringVar(&a, "out", "o", "", "")
		testutil.AssertPanics(t, func() {
			fs.StringVar(&b, "output", "o", "", "")
		}, "중복 단축키 등록 시 panic해야 함")
	})
}

// TestExecuteContext 주입한 컨텍스트가 Run에 전달되고 값/취소가 전파되는지 검증한다.
func TestExecuteContext(t *testing.T) {
	t.Parallel()

	type ctxKey string
	const key ctxKey = "trace"

	// 1. 값 전파
	cmd := &wcli.Command{
		Use: "app",
		Run: func(ctx *wcli.Context) error {
			v := ctx.Value(key)
			testutil.AssertTruef(t, v == "abc", "컨텍스트 값 전파 실패, 기대 'abc' 실제 %v", v)
			return nil
		},
	}
	parent := context.WithValue(context.Background(), key, "abc")
	err := cmd.ExecuteContext(parent, nil)
	testutil.AssertNoError(t, err, "실행 실패")

	// 2. 취소 전파
	cancelCmd := &wcli.Command{
		Use: "app",
		Run: func(ctx *wcli.Context) error {
			return ctx.Err()
		},
	}
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = cancelCmd.ExecuteContext(cctx, nil)
	testutil.AssertErrorIs(t, err, context.Canceled, "취소 전파 실패, 기대 context.Canceled")

	// 3. nil 컨텍스트는 Background로 대체되어 패닉하지 않음
	nilCmd := &wcli.Command{Use: "app", Run: func(ctx *wcli.Context) error { return nil }}
	var nilCtx context.Context
	err = nilCmd.ExecuteContext(nilCtx, nil)
	testutil.AssertNoError(t, err, "nil 컨텍스트 실행 실패")
}

func TestHelpFunc(t *testing.T) {
	t.Parallel()

	var customCalled bool
	var buf strings.Builder
	cmd := &wcli.Command{
		Use:       "myapp",
		OutWriter: &buf,
		HelpFunc: func(cmd *wcli.Command, w io.Writer) {
			customCalled = true
			fmt.Fprintln(w, "custom help output")
		},
		Run: func(ctx *wcli.Context) error { return nil },
	}

	err := cmd.Execute([]string{"--help"})
	testutil.AssertNoError(t, err, "--help 실행 실패")
	testutil.AssertTrue(t, customCalled, "HelpFunc가 호출되지 않음")
	testutil.AssertContains(t, buf.String(), "custom help output", "커스텀 도움말 출력 없음")
}

func TestCommandExecute(t *testing.T) {
	t.Parallel()

	rootCmd := &wcli.Command{
		Use:   "root",
		Short: "루트 명령어",
		Run: func(ctx *wcli.Context) error {
			if len(ctx.Args) > 0 && ctx.Args[0] == "fail" {
				return wcli.ErrCommandNotFound
			}
			return nil
		},
	}

	subCmd := &wcli.Command{
		Use:   "sub",
		Short: "하위 명령어",
		Run: func(ctx *wcli.Context) error {
			testutil.AssertTruef(t, len(ctx.Args) == 1 && ctx.Args[0] == "arg1",
				"예상되는 인자가 다름: %v", ctx.Args)
			return nil
		},
	}

	rootCmd.AddCommand(subCmd)

	t.Run("루트 명령어 실행", func(t *testing.T) {
		err := rootCmd.Execute([]string{})
		testutil.AssertNoError(t, err, "루트 명령어 실행 실패")
	})

	t.Run("하위 명령어 실행", func(t *testing.T) {
		err := rootCmd.Execute([]string{"sub", "arg1"})
		testutil.AssertNoError(t, err, "하위 명령어 실행 실패")
	})

	t.Run("정의되지 않은 하위 명령어 - 루트의 인자로 전달", func(t *testing.T) {
		// sub가 아닌 unknown을 입력하면 루트 명령어의 Run이 실행되며 args로 전달됨
		err := rootCmd.Execute([]string{"unknown"})
		testutil.AssertNoError(t, err, "에러 발생")
	})

	t.Run("루트 명령어 명시적 실패", func(t *testing.T) {
		err := rootCmd.Execute([]string{"fail"})
		testutil.AssertErrorIs(t, err, wcli.ErrCommandNotFound, "기대되는 에러가 발생하지 않음")
	})
}

func TestFuzzyCommandSuggestion(t *testing.T) {
	t.Parallel()

	newRoot := func(errBuf *strings.Builder) *wcli.Command {
		root := &wcli.Command{Use: "app", ErrWriter: errBuf}
		root.AddCommand(&wcli.Command{Use: "deploy", Short: "배포"})
		root.AddCommand(&wcli.Command{Use: "status", Short: "상태"})
		return root
	}

	t.Run("유사 커맨드 제안 포함", func(t *testing.T) {
		var errBuf strings.Builder
		err := newRoot(&errBuf).Execute([]string{"deply"})
		testutil.AssertError(t, err)
		testutil.AssertErrorIs(t, err, wcli.ErrCommandNotFound)
		testutil.AssertNotContains(t, err.Error(), "Did you mean")
		out := errBuf.String()
		testutil.AssertContains(t, out, "deploy")
		testutil.AssertContains(t, out, "Did you mean")
	})

	t.Run("편집거리 큰 입력 - 제안 없이 도움말 출력", func(t *testing.T) {
		// Run이 없는 루트: unknown args → 도움말 출력 → ErrHelp → Execute()에서 nil 반환
		var errBuf strings.Builder
		err := newRoot(&errBuf).Execute([]string{"xyz123"})
		if err != nil {
			// 제안이 있으면 에러, 없으면 nil (help)
			testutil.AssertNotContains(t, err.Error(), "Did you mean")
		}
		testutil.AssertNotContains(t, errBuf.String(), "Did you mean")
	})
}

func TestExecuteWritesErrorToErrWriter(t *testing.T) {
	t.Parallel()

	var errBuf strings.Builder
	cmd := &wcli.Command{
		Use:       "app",
		ErrWriter: &errBuf,
		Run: func(ctx *wcli.Context) error {
			return fmt.Errorf("boom [danger]")
		},
	}

	err := cmd.Execute(nil)
	testutil.AssertError(t, err, "에러가 반환되어야 함")
	out := errBuf.String()
	testutil.AssertContains(t, out, "Error:")
	testutil.AssertContains(t, out, "boom [danger]", "ErrWriter 출력이 예상과 다름")
}

// TestUnknownCommandNotFoundError 알 수 없는 커맨드 오류가 ErrCommandNotFound를 감싸고,
// 제안 문구는 에러 문자열이 아니라 최상위 경계(ErrWriter)에서 출력되는지 검증한다.
func TestUnknownCommandNotFoundError(t *testing.T) {
	t.Parallel()

	var errBuf strings.Builder
	root := &wcli.Command{Use: "app", ErrWriter: &errBuf}
	root.AddCommand(&wcli.Command{Use: "deploy", Short: "배포"})

	err := root.Execute([]string{"deply"})
	testutil.AssertError(t, err)
	testutil.AssertErrorIs(t, err, wcli.ErrCommandNotFound)
	var cmdErr *wcli.CommandError
	testutil.AssertErrorAs(t, err, &cmdErr)
	testutil.AssertNotContains(t, err.Error(), "Did you mean")
	out := errBuf.String()
	testutil.AssertContains(t, out, "Did you mean?")
	testutil.AssertContains(t, out, "deploy")
}

// TestExecutingCommandLogDoesNotLeakArgs 실행 로그에 원본 인자(비밀 플래그 값)가 기록되지 않아야 한다.
func TestExecutingCommandLogDoesNotLeakArgs(t *testing.T) {
	t.Parallel()

	var logBuf strings.Builder
	var token string
	cmd := &wcli.Command{
		Use:           "app",
		SilenceErrors: true,
		Logger:        logging.NewDefaultLogger(&logBuf, logging.LevelDebug, false),
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().StringVar(&token, "token", "t", "", "인증 토큰")

	err := cmd.Execute([]string{"--token", "super-secret-value"})
	testutil.AssertNoError(t, err)
	testutil.AssertEqual(t, token, "super-secret-value")
	logs := logBuf.String()
	testutil.AssertNotContains(t, logs, "super-secret-value")
	testutil.AssertContains(t, logs, `Executing command "app" with 2 args`)
}

// TestExecuteErrorReportedOnce 실행 에러는 ErrWriter로 한 번만 보고되고 Logger LevelError로 중복 보고되지 않아야 한다.
func TestExecuteErrorReportedOnce(t *testing.T) {
	t.Parallel()

	var errBuf, logBuf strings.Builder
	cmd := &wcli.Command{
		Use:       "app",
		ErrWriter: &errBuf,
		Logger:    logging.NewDefaultLogger(&logBuf, logging.LevelDebug, false),
		Run: func(ctx *wcli.Context) error {
			return fmt.Errorf("boom")
		},
	}

	err := cmd.Execute(nil)
	testutil.AssertError(t, err)
	testutil.AssertEqual(t, strings.Count(errBuf.String(), "boom"), 1)
	testutil.AssertNotContains(t, logBuf.String(), "boom")
}

func TestExecuteSilenceErrorsSuppressesErrWriter(t *testing.T) {
	t.Parallel()

	var errBuf strings.Builder
	cmd := &wcli.Command{
		Use:           "app",
		ErrWriter:     &errBuf,
		SilenceErrors: true,
		Run: func(ctx *wcli.Context) error {
			return fmt.Errorf("boom")
		},
	}

	err := cmd.Execute(nil)
	testutil.AssertError(t, err, "에러가 반환되어야 함")
	testutil.AssertEqual(t, errBuf.Len(), 0, "SilenceErrors=true이면 ErrWriter 출력이 없어야 함")
}
