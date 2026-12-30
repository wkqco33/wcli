package wcli_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

func TestCommandHelp(t *testing.T) {
	t.Parallel()

	cmd := &wcli.Command{
		Use:           "testapp",
		Short:         "테스트 앱",
		Long:          "이것은 테스트 앱입니다.",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}

	var strVal string
	cmd.Flags().StringVar(&strVal, "name", "n", "world", "이름 설정")

	t.Run("--help 플래그로 도움말 출력 후 nil 반환", func(t *testing.T) {
		err := cmd.Execute([]string{"--help"})
		testutil.AssertNoError(t, err, "--help 실행 후 nil 에러 기대")
	})

	t.Run("-h 플래그로 도움말 출력 후 nil 반환", func(t *testing.T) {
		err := cmd.Execute([]string{"-h"})
		testutil.AssertNoError(t, err, "-h 실행 후 nil 에러 기대")
	})
}

func TestSubCommandHelp(t *testing.T) {
	t.Parallel()

	rootCmd := &wcli.Command{
		Use:           "root",
		Short:         "루트 명령어",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	subCmd := &wcli.Command{
		Use:   "sub",
		Short: "하위 명령어",
		Run:   func(ctx *wcli.Context) error { return nil },
	}
	rootCmd.AddCommand(subCmd)

	t.Run("하위 명령어의 --help 처리", func(t *testing.T) {
		err := rootCmd.Execute([]string{"sub", "--help"})
		testutil.AssertNoError(t, err, "sub --help 실행 후 nil 에러 기대")
	})

	t.Run("Run 없는 루트는 도움말 출력 후 nil 반환", func(t *testing.T) {
		noRunRoot := &wcli.Command{
			Use:           "norun",
			Short:         "실행 함수 없는 루트",
			SilenceErrors: true,
		}
		noRunRoot.AddCommand(&wcli.Command{
			Use:   "child",
			Short: "자식 명령어",
			Run:   func(ctx *wcli.Context) error { return nil },
		})
		err := noRunRoot.Execute([]string{})
		testutil.AssertNoError(t, err, "Run 없는 루트 실행 후 nil 에러 기대")
	})
}

func TestCommandPath(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "ncli"}
	edit := &wcli.Command{Use: "edit [id]"}
	ai := &wcli.Command{Use: "ai"}
	create := &wcli.Command{Use: "create [request...]"}
	root.AddCommand(edit)
	root.AddCommand(ai)
	ai.AddCommand(create)

	tests := []struct {
		name string
		cmd  *wcli.Command
		want string
	}{
		{"루트", root, "ncli"},
		{"1단계 하위", edit, "ncli edit"},
		{"중간 하위", ai, "ncli ai"},
		{"2단계 하위", create, "ncli ai create"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, tt.cmd.CommandPath(), tt.want)
		})
	}
}

func TestUsageLineIncludesCommandPath(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "ncli"}
	edit := &wcli.Command{Use: "edit [id]"}
	root.AddCommand(edit)

	got := edit.UsageLine()
	testutil.AssertContains(t, got, "ncli edit [id]", "UsageLine()에 전체 경로 포함 기대")
}

func TestSubCommandHelpShowsFullPath(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	root := &wcli.Command{Use: "ncli", Short: "앱", OutWriter: &buf, SilenceErrors: true}
	edit := &wcli.Command{Use: "edit [id]", Short: "수정"}
	root.AddCommand(edit)

	err := root.Execute([]string{"edit", "--help"})
	testutil.AssertNoError(t, err, "help 실행 오류")
	testutil.AssertContains(t, buf.String(), "ncli edit [id]", "도움말에 전체 경로가 없습니다")
}

func TestCommandHooks(t *testing.T) {
	t.Parallel()

	var order []string

	cmd := &wcli.Command{
		Use:           "test",
		SilenceErrors: true,
		PreRun: func(ctx *wcli.Context) error {
			order = append(order, "pre")
			return nil
		},
		Run: func(ctx *wcli.Context) error {
			order = append(order, "run")
			return nil
		},
		PostRun: func(ctx *wcli.Context) error {
			order = append(order, "post")
			return nil
		},
	}

	t.Run("PreRun → Run → PostRun 순서 실행", func(t *testing.T) {
		order = nil
		err := cmd.Execute([]string{})
		testutil.AssertNoError(t, err, "실행 실패")
		expected := []string{"pre", "run", "post"}
		testutil.AssertTruef(t, reflect.DeepEqual(order, expected), "실행 순서 불일치. 예상: %v, 실제: %v", expected, order)
	})

	t.Run("PreRun 에러 시 Run, PostRun 미실행", func(t *testing.T) {
		order = nil
		errCmd := &wcli.Command{
			Use:           "errcmd",
			SilenceErrors: true,
			PreRun: func(ctx *wcli.Context) error {
				order = append(order, "pre")
				return wcli.ErrCommandNotFound
			},
			Run: func(ctx *wcli.Context) error {
				order = append(order, "run")
				return nil
			},
			PostRun: func(ctx *wcli.Context) error {
				order = append(order, "post")
				return nil
			},
		}
		err := errCmd.Execute([]string{})
		testutil.AssertErrorIs(t, err, wcli.ErrCommandNotFound, "PreRun 에러가 전파되어야 함")
		expected := []string{"pre"}
		testutil.AssertTruef(t, reflect.DeepEqual(order, expected), "실행 순서 불일치. 예상: %v, 실제: %v", expected, order)
	})

	t.Run("Run 에러 시 PostRun 미실행", func(t *testing.T) {
		order = nil
		errCmd := &wcli.Command{
			Use:           "errcmd2",
			SilenceErrors: true,
			PreRun: func(ctx *wcli.Context) error {
				order = append(order, "pre")
				return nil
			},
			Run: func(ctx *wcli.Context) error {
				order = append(order, "run")
				return wcli.ErrCommandNotFound
			},
			PostRun: func(ctx *wcli.Context) error {
				order = append(order, "post")
				return nil
			},
		}
		err := errCmd.Execute([]string{})
		testutil.AssertErrorIs(t, err, wcli.ErrCommandNotFound, "Run 에러가 전파되어야 함")
		expected := []string{"pre", "run"}
		testutil.AssertTruef(t, reflect.DeepEqual(order, expected), "실행 순서 불일치. 예상: %v, 실제: %v", expected, order)
	})
}

func TestUsageLine(t *testing.T) {
	t.Parallel()

	cmdWithSub := &wcli.Command{Use: "app"}
	cmdWithSub.AddCommand(&wcli.Command{
		Use:   "child",
		Short: "자식",
		Run:   func(ctx *wcli.Context) error { return nil },
	})

	cmdWithFlags := &wcli.Command{Use: "app"}
	var strVal string
	cmdWithFlags.Flags().StringVar(&strVal, "name", "n", "", "이름")

	tests := []struct {
		name     string
		cmd      *wcli.Command
		contains string
	}{
		{
			name:     "단순 명령어",
			cmd:      &wcli.Command{Use: "app"},
			contains: "app",
		},
		{
			name:     "하위 명령어 있는 경우 [command] 포함",
			cmd:      cmdWithSub,
			contains: "[command]",
		},
		{
			name:     "플래그 있는 경우 [flags] 포함",
			cmd:      cmdWithFlags,
			contains: "[flags]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.cmd.UsageLine()
			testutil.AssertContains(t, got, tt.contains)
		})
	}
}
