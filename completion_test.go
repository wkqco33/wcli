package wcli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

func newTestRootForCompletion() *wcli.Command {
	root := &wcli.Command{Use: "myapp", Short: "테스트 앱"}

	deploy := &wcli.Command{Use: "deploy", Short: "배포 실행"}
	var env string
	deploy.Flags().StringVar(&env, "env", "e", "", "환경 (prod/staging)")
	var dryRun bool
	deploy.Flags().BoolVar(&dryRun, "dry-run", "", false, "실제 실행 안 함")

	root.AddCommand(deploy)
	root.AddCommand(&wcli.Command{Use: "status", Short: "상태 확인"})
	return root
}

func TestGenFishCompletion_Basic(t *testing.T) {
	t.Parallel()

	root := newTestRootForCompletion()

	var buf strings.Builder
	err := wcli.GenFishCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenFishCompletion 오류")
	out := buf.String()

	// 앱 이름 포함
	testutil.AssertContains(t, out, "complete -c myapp", "앱 이름 'myapp' 이 출력에 없음")
	// 서브커맨드 등록
	testutil.AssertContains(t, out, "-a deploy", "서브커맨드 'deploy' 가 출력에 없음")
	testutil.AssertContains(t, out, "-a status", "서브커맨드 'status' 가 출력에 없음")
}

func TestGenFishCompletion_SubFlags(t *testing.T) {
	t.Parallel()

	root := newTestRootForCompletion()

	var buf strings.Builder
	err := wcli.GenFishCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenFishCompletion 오류")
	out := buf.String()

	// deploy 서브커맨드 플래그
	testutil.AssertContains(t, out, "__fish_seen_subcommand_from deploy", "deploy 서브커맨드 조건이 출력에 없음")
	testutil.AssertContains(t, out, "-l env", "--env 플래그가 출력에 없음")
	testutil.AssertContains(t, out, "-l dry-run", "--dry-run 플래그가 출력에 없음")
}

func TestGenFishCompletion_NotSeenCondition(t *testing.T) {
	t.Parallel()

	root := newTestRootForCompletion()

	var buf strings.Builder
	err := wcli.GenFishCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenFishCompletion 오류")
	out := buf.String()

	// 루트 레벨 완성에 not __fish_seen_subcommand_from 조건 포함
	testutil.AssertContains(t, out, "not __fish_seen_subcommand_from", "not __fish_seen_subcommand_from 조건이 출력에 없음")
}

func TestGenFishCompletion_EscapeDesc(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "app", Short: "앱"}
	root.AddCommand(&wcli.Command{Use: "run", Short: "it's a command"})

	var buf strings.Builder
	err := wcli.GenFishCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenFishCompletion 오류")
	out := buf.String()

	// 작은따옴표 이스케이프 확인
	testutil.AssertNotContains(t, out, "it's", "작은따옴표가 이스케이프되지 않음")
}

func TestGenBashCompletion_Basic(t *testing.T) {
	t.Parallel()

	root := newTestRootForCompletion()

	var buf strings.Builder
	err := wcli.GenBashCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenBashCompletion 오류")
	out := buf.String()

	for _, want := range []string{
		"_myapp_bash_autocomplete()",
		`complete -F _myapp_bash_autocomplete myapp`,
		`case "${subcmd}" in`,
		"deploy)",
		"opts=\"--dry-run --env -e\"",
		"opts=\"deploy status\"",
		"--env",
		"--dry-run",
		"-e",
	} {
		testutil.AssertContains(t, out, want, "bash completion 출력에 누락된 항목 있음")
	}
}

func TestGenBashCompletion_NoSubCommands(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "single"}
	var verbose bool
	root.Flags().BoolVar(&verbose, "verbose", "v", false, "상세 출력")

	var buf strings.Builder
	err := wcli.GenBashCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenBashCompletion 오류")
	out := buf.String()

	testutil.AssertContains(t, out, `opts="--verbose -v"`, "단일 커맨드 옵션 출력 불일치")
	testutil.AssertNotContains(t, out, `case "${subcmd}" in`, "서브커맨드가 없는데 case 분기가 포함됨")
}

func TestGenZshCompletion_Basic(t *testing.T) {
	t.Parallel()

	root := newTestRootForCompletion()

	var buf strings.Builder
	err := wcli.GenZshCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenZshCompletion 오류")
	out := buf.String()

	for _, want := range []string{
		"#compdef myapp",
		`"deploy:배포 실행"`,
		`"status:상태 확인"`,
		"'--env[환경 (prod/staging)]'",
		"'--dry-run[실제 실행 안 함]'",
	} {
		testutil.AssertContains(t, out, want, "zsh completion 출력에 누락된 항목 있음")
	}
}

func TestGenZshCompletion_EscapeDesc(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "app", Short: "앱"}
	root.AddCommand(&wcli.Command{Use: "run", Short: `it'"'"'s "$danger" [cmd]`})

	var buf strings.Builder
	err := wcli.GenZshCompletion(root, &buf)
	testutil.AssertNoError(t, err, "GenZshCompletion 오류")
	out := buf.String()

	testutil.AssertNotContains(t, out, `it's`, "zsh 설명 문자열의 위험 문자가 제거되어야 함")
	testutil.AssertNotContains(t, out, `$danger`, "zsh 설명 문자열의 위험 문자가 제거되어야 함")
	testutil.AssertNotContains(t, out, `[cmd]`, "zsh 설명 문자열의 위험 문자가 제거되어야 함")
	testutil.AssertContains(t, out, `run:its danger \[cmd\]`, "zsh 설명 문자열 이스케이프 결과가 예상과 다름")
}

func TestNewCompletionCommand(t *testing.T) {
	t.Parallel()

	root := newTestRootForCompletion()

	t.Run("shell 미지정", func(t *testing.T) {
		cmd := wcli.NewCompletionCommand(root)
		cmd.SilenceErrors = true
		err := cmd.Execute(nil)
		testutil.AssertError(t, err, "shell 미지정 에러가 필요함")
		testutil.AssertContains(t, err.Error(), "please specify a shell")
	})

	t.Run("미지원 shell", func(t *testing.T) {
		cmd := wcli.NewCompletionCommand(root)
		cmd.SilenceErrors = true
		err := cmd.Execute([]string{"powershell"})
		testutil.AssertError(t, err, "미지원 shell 에러가 필요함")
		testutil.AssertContains(t, err.Error(), "unsupported shell type")
	})

	t.Run("bash 출력은 root writer 사용", func(t *testing.T) {
		var buf bytes.Buffer
		root.OutWriter = &buf
		cmd := wcli.NewCompletionCommand(root)
		cmd.SilenceErrors = true
		err := cmd.Execute([]string{"bash"})
		testutil.AssertNoError(t, err, "bash completion 실행 실패")
		testutil.AssertContains(t, buf.String(), "_myapp_bash_autocomplete", "root writer로 bash completion이 출력되어야 함")
	})
}
