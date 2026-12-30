package wcli_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

func TestFlagParsing(t *testing.T) {
	t.Parallel()

	var strVal string
	var intVal int
	var boolVal bool

	cmd := &wcli.Command{
		Use:   "testcmd",
		Short: "플래그 테스트 커맨드",
		Run: func(ctx *wcli.Context) error {
			testutil.AssertTruef(t, len(ctx.Args) == 1 && ctx.Args[0] == "arg1",
				"예상되는 인자가 다름: %v", ctx.Args)
			return nil
		},
	}

	cmd.Flags().StringVar(&strVal, "name", "n", "default", "이름 설정")
	cmd.Flags().IntVar(&intVal, "count", "c", 0, "카운트 설정")
	cmd.Flags().BoolVar(&boolVal, "verbose", "v", false, "상세 출력")

	args := []string{"--name", "tester", "-c", "5", "-v", "arg1"}

	err := cmd.Execute(args)
	testutil.AssertNoError(t, err, "명령어 실행 실패")

	testutil.AssertEqual(t, strVal, "tester", "strVal이 다름")
	testutil.AssertEqual(t, intVal, 5, "intVal이 다름")
	testutil.AssertEqual(t, boolVal, true, "boolVal이 다름")
}

func TestFlagEqualSyntax(t *testing.T) {
	t.Parallel()

	var strVal string
	var intVal int
	var boolVal bool

	cmd := &wcli.Command{
		Use: "testcmd",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().StringVar(&strVal, "output", "o", "", "출력 파일")
	cmd.Flags().IntVar(&intVal, "count", "c", 0, "카운트")
	cmd.Flags().BoolVar(&boolVal, "verbose", "v", false, "상세 출력")

	err := cmd.Execute([]string{"--output=file.txt", "--count=5", "--verbose=true"})
	testutil.AssertNoError(t, err, "--name=value 형식 실행 실패")
	testutil.AssertEqual(t, strVal, "file.txt", "strVal 불일치")
	testutil.AssertEqual(t, intVal, 5, "intVal 불일치")
	testutil.AssertEqual(t, boolVal, true, "boolVal 불일치")

	// --verbose=false 형식
	err = cmd.Execute([]string{"--verbose=false"})
	testutil.AssertNoError(t, err, "--verbose=false 실행 실패")
	testutil.AssertEqual(t, boolVal, false, "boolVal 불일치")
}

func TestFlagDoubleDashTerminator(t *testing.T) {
	t.Parallel()

	var strVal string
	cmd := &wcli.Command{
		Use: "testcmd",
		Run: func(ctx *wcli.Context) error {
			testutil.AssertTruef(t, len(ctx.Args) == 2 && ctx.Args[0] == "--not-a-flag" && ctx.Args[1] == "arg2",
				"예상되는 positional args 불일치: %v", ctx.Args)
			return nil
		},
	}
	cmd.Flags().StringVar(&strVal, "name", "n", "", "이름")

	err := cmd.Execute([]string{"--name", "test", "--", "--not-a-flag", "arg2"})
	testutil.AssertNoError(t, err, "-- 종결자 테스트 실패")
	testutil.AssertEqual(t, strVal, "test", "strVal 불일치")
}

// TestShortFlagCluster 결합 단축 플래그(-vh, -ab, -ofile, -vo file)를 검증한다.
func TestShortFlagCluster(t *testing.T) {
	t.Parallel()

	t.Run("bool 묶음", func(t *testing.T) {
		var a, b, c bool
		cmd := &wcli.Command{Use: "app", Run: func(ctx *wcli.Context) error { return nil }}
		cmd.Flags().BoolVar(&a, "all", "a", false, "")
		cmd.Flags().BoolVar(&b, "bose", "b", false, "")
		cmd.Flags().BoolVar(&c, "cat", "c", false, "")
		err := cmd.Execute([]string{"-ab"})
		testutil.AssertNoError(t, err, "실행 실패")
		testutil.AssertTruef(t, a && b && !c, "기대 a=true b=true c=false, 실제 a=%v b=%v c=%v", a, b, c)
	})

	t.Run("bool 후 값 플래그 (붙은 값)", func(t *testing.T) {
		var v bool
		var out string
		cmd := &wcli.Command{Use: "app", Run: func(ctx *wcli.Context) error { return nil }}
		cmd.Flags().BoolVar(&v, "verbose", "v", false, "")
		cmd.Flags().StringVar(&out, "out", "o", "", "")
		err := cmd.Execute([]string{"-vofile.txt"})
		testutil.AssertNoError(t, err, "실행 실패")
		testutil.AssertTruef(t, v && out == "file.txt", "기대 v=true out=file.txt, 실제 v=%v out=%q", v, out)
	})

	t.Run("bool 후 값 플래그 (다음 인자)", func(t *testing.T) {
		var v bool
		var out string
		cmd := &wcli.Command{Use: "app", Run: func(ctx *wcli.Context) error { return nil }}
		cmd.Flags().BoolVar(&v, "verbose", "v", false, "")
		cmd.Flags().StringVar(&out, "out", "o", "", "")
		err := cmd.Execute([]string{"-vo", "file.txt"})
		testutil.AssertNoError(t, err, "실행 실패")
		testutil.AssertTruef(t, v && out == "file.txt", "기대 v=true out=file.txt, 실제 v=%v out=%q", v, out)
	})

	t.Run("미등록 문자는 에러", func(t *testing.T) {
		var a bool
		cmd := &wcli.Command{Use: "app", SilenceErrors: true, Run: func(ctx *wcli.Context) error { return nil }}
		cmd.Flags().BoolVar(&a, "all", "a", false, "")
		err := cmd.Execute([]string{"-ax"})
		testutil.AssertError(t, err, "미등록 단축키 -x로 에러가 발생해야 함")
	})

	t.Run("다중 문자 단축키 우선", func(t *testing.T) {
		// "ab"가 단일 단축키로 등록된 경우 결합으로 분해하지 않아야 함
		var v bool
		cmd := &wcli.Command{Use: "app", Run: func(ctx *wcli.Context) error { return nil }}
		cmd.Flags().BoolVar(&v, "verbose", "ab", false, "")
		err := cmd.Execute([]string{"-ab"})
		testutil.AssertNoError(t, err, "실행 실패")
		testutil.AssertTrue(t, v, "다중 문자 단축키 -ab가 단일로 처리되어야 함")
	})
}

// TestHelpShortFlagCluster 결합 단축 플래그에 h가 포함되면 도움말 요청으로 처리한다.
func TestHelpShortFlagCluster(t *testing.T) {
	t.Parallel()

	newCmd := func(ran, verbose *bool, out *string) *wcli.Command {
		cmd := &wcli.Command{
			Use:           "app",
			Short:         "테스트 앱",
			SilenceErrors: true,
			Run: func(ctx *wcli.Context) error {
				*ran = true
				return nil
			},
		}
		cmd.Flags().BoolVar(verbose, "verbose", "v", false, "상세 출력")
		cmd.Flags().StringVar(out, "out", "o", "", "출력 파일")
		return cmd
	}

	t.Run("h가 포함된 결합 플래그는 도움말 출력", func(t *testing.T) {
		t.Parallel()

		var ran, verbose bool
		var out string
		stdout, _, err := testutil.ExecuteCommand(newCmd(&ran, &verbose, &out), "-vh")
		testutil.AssertNoError(t, err)
		testutil.AssertFalse(t, ran, "도움말 요청 시 Run이 실행되면 안 됨")
		testutil.AssertContains(t, stdout, "Usage:")
	})

	t.Run("v 단독은 정상 실행", func(t *testing.T) {
		t.Parallel()

		var ran, verbose bool
		var out string
		_, _, err := testutil.ExecuteCommand(newCmd(&ran, &verbose, &out), "-v")
		testutil.AssertNoError(t, err)
		testutil.AssertTrue(t, ran, "Run이 실행되어야 함")
		testutil.AssertTrue(t, verbose, "-v 플래그가 설정되어야 함")
	})

	t.Run("값 플래그에 붙은 h는 도움말로 오탐하지 않음", func(t *testing.T) {
		t.Parallel()

		var ran, verbose bool
		var out string
		_, _, err := testutil.ExecuteCommand(newCmd(&ran, &verbose, &out), "-ohelp")
		testutil.AssertNoError(t, err)
		testutil.AssertTrue(t, ran, "Run이 실행되어야 함")
		testutil.AssertEqual(t, out, "help")
	})
}

func TestHelpFlagValueNotMisdetected(t *testing.T) {
	t.Parallel()

	var configVal string
	cmd := &wcli.Command{
		Use:           "testcmd",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().StringVar(&configVal, "config", "c", "", "설정값")

	// --config의 값으로 "--help"가 오는 경우 도움말이 오탐되면 안 됨
	err := cmd.Execute([]string{"--config", "--help"})
	testutil.AssertNoError(t, err, "--config --help 실행 시 에러 없어야 함")
	testutil.AssertEqual(t, configVal, "--help", "configVal 불일치")
}

func TestNewFlagTypes(t *testing.T) {
	t.Parallel()

	var f64Val float64
	var durVal time.Duration
	var sliceVal []string

	cmd := &wcli.Command{
		Use: "testcmd",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().Float64Var(&f64Val, "ratio", "r", 0.5, "비율")
	cmd.Flags().DurationVar(&durVal, "timeout", "t", 5*time.Second, "타임아웃")
	cmd.Flags().StringSliceVar(&sliceVal, "tag", "", nil, "태그")

	err := cmd.Execute([]string{"--ratio", "3.14", "--timeout", "1m30s", "--tag", "foo", "--tag", "bar"})
	testutil.AssertNoError(t, err, "새 플래그 타입 실행 실패")
	testutil.AssertEqual(t, f64Val, 3.14, "f64Val 불일치")
	testutil.AssertEqual(t, durVal, 90*time.Second, "durVal 불일치")
	testutil.AssertLen(t, sliceVal, 2, "sliceVal 불일치")
	testutil.AssertEqual(t, sliceVal[0], "foo", "sliceVal 불일치")
	testutil.AssertEqual(t, sliceVal[1], "bar", "sliceVal 불일치")

	// = 구문도 동작해야 함
	err = cmd.Execute([]string{"--ratio=2.71", "--timeout=10s"})
	testutil.AssertNoError(t, err, "= 구문 실행 실패")
	testutil.AssertEqual(t, f64Val, 2.71, "f64Val(= 구문) 불일치")
}

// TestFlagParseFailureKeepsWasSetFalse 변환 실패한 플래그는 wasSet으로 표시되지 않고
// 원인 에러를 errors.Is/메시지로 추적할 수 있어야 한다.
func TestFlagParseFailureKeepsWasSetFalse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		register  func(fs *wcli.FlagSet)
		args      []string
		flagName  string
		wantErr   error
		wantCause string
	}{
		{
			name: "정수 범위 초과",
			register: func(fs *wcli.FlagSet) {
				fs.IntVar(new(int), "count", "c", 0, "")
			},
			args:     []string{"--count", "999999999999999999999999"},
			flagName: "count",
			wantErr:  strconv.ErrRange,
		},
		{
			name: "정수 구문 오류",
			register: func(fs *wcli.FlagSet) {
				fs.IntVar(new(int), "count", "c", 0, "")
			},
			args:     []string{"--count", "abc"},
			flagName: "count",
			wantErr:  strconv.ErrSyntax,
		},
		{
			name: "실수 구문 오류",
			register: func(fs *wcli.FlagSet) {
				fs.Float64Var(new(float64), "ratio", "r", 0, "")
			},
			args:     []string{"--ratio", "abc"},
			flagName: "ratio",
			wantErr:  strconv.ErrSyntax,
		},
		{
			name: "불리언 구문 오류",
			register: func(fs *wcli.FlagSet) {
				fs.BoolVar(new(bool), "verbose", "v", false, "")
			},
			args:     []string{"--verbose=maybe"},
			flagName: "verbose",
		},
		{
			name: "기간 구문 오류",
			register: func(fs *wcli.FlagSet) {
				fs.DurationVar(new(time.Duration), "timeout", "t", 0, "")
			},
			args:      []string{"--timeout", "bogus"},
			flagName:  "timeout",
			wantCause: `time: invalid duration "bogus"`,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fs := wcli.NewFlagSet()
			tt.register(fs)

			_, err := fs.Parse(tt.args)
			testutil.AssertError(t, err)
			if tt.wantErr != nil {
				testutil.AssertErrorIs(t, err, tt.wantErr)
			}
			if tt.wantCause != "" {
				testutil.AssertContains(t, err.Error(), tt.wantCause)
			}
			testutil.AssertFalse(t, fs.Changed(tt.flagName), "변환 실패한 플래그는 wasSet이 아니어야 함")
		})
	}
}

// TestFlagParseFailureDoesNotSatisfyRequired 변환 실패한 필수 플래그는 wasSet으로 남아
// required 검증을 통과시키면 안 된다.
func TestFlagParseFailureDoesNotSatisfyRequired(t *testing.T) {
	t.Parallel()

	fs := wcli.NewFlagSet()
	fs.IntVar(new(int), "count", "c", 0, "")
	testutil.AssertNoError(t, fs.MarkRequired("count"))

	_, err := fs.Parse([]string{"--count", "abc"})
	testutil.AssertError(t, err)

	err = fs.Validate()
	testutil.AssertError(t, err)
	var valErr *wcli.ValidationError
	testutil.AssertErrorAs(t, err, &valErr)
	testutil.AssertEqual(t, valErr.FlagName, "count")
}

// TestFlagSetAllReturnsCopies All()가 반환한 플래그를 변경해도 내부 FlagSet 상태가 오염되지 않아야 한다.
func TestFlagSetAllReturnsCopies(t *testing.T) {
	t.Parallel()

	var name string
	fs := wcli.NewFlagSet()
	fs.StringVar(&name, "name", "n", "", "이름")

	all := fs.All()
	testutil.AssertLen(t, all, 1)
	all[0].Name = "hacked"
	all[0].Type = wcli.TypeInt

	again := fs.All()
	testutil.AssertLen(t, again, 1)
	testutil.AssertEqual(t, again[0].Name, "name")
	testutil.AssertEqual(t, again[0].Type, wcli.TypeString)

	rem, err := fs.Parse([]string{"--name", "alice"})
	testutil.AssertNoError(t, err)
	testutil.AssertLen(t, rem, 0)
	testutil.AssertEqual(t, name, "alice")
}

func TestFlagErrorHandling(t *testing.T) {
	t.Parallel()

	var intVal int

	cmd := &wcli.Command{
		Use: "errcmd",
		Run: func(ctx *wcli.Context) error {
			return nil
		},
	}
	cmd.Flags().IntVar(&intVal, "count", "c", 0, "카운트 설정")

	// 값이 필요한 플래그에 값 미제공
	err := cmd.Execute([]string{"--count"})
	testutil.AssertError(t, err, "에러가 발생해야 함 (값 누락)")

	// 잘못된 타입 제공
	err = cmd.Execute([]string{"--count", "notanumber"})
	testutil.AssertError(t, err, "에러가 발생해야 함 (잘못된 타입)")

	// 알 수 없는 플래그
	err = cmd.Execute([]string{"--unknown"})
	testutil.AssertError(t, err, "에러가 발생해야 함 (알 수 없는 플래그)")
}
