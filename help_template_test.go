package wcli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

func TestCustomHelpTemplate(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	cmd := &wcli.Command{
		Use:          "testapp",
		Short:        "짧은 설명",
		Long:         "긴 설명 내용",
		Version:      "1.2.3",
		OutWriter:    &buf,
		HelpTemplate: `Name: {{.Name}} / Version: {{.Version}}`,
		Run:          func(ctx *wcli.Context) error { return nil },
	}

	err := cmd.Execute([]string{"--help"})
	testutil.AssertNoError(t, err, "--help 실행 에러")

	output := buf.String()
	expected := "Name: testapp / Version: 1.2.3"
	testutil.AssertContains(t, output, expected, "예상되는 템플릿 결과가 포함되지 않음")
}

func TestDefaultHelpTemplateRender(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	cmd := &wcli.Command{
		Use:       "testapp",
		Short:     "이것은 기본 앱",
		OutWriter: &buf,
		Run:       func(ctx *wcli.Context) error { return nil },
	}
	var verbose bool
	cmd.Flags().BoolVar(&verbose, "verbose", "v", false, "상세 출력")

	err := cmd.Execute([]string{"--help"})
	testutil.AssertNoError(t, err, "--help 실행 에러")

	output := buf.String()
	testutil.AssertContains(t, output, "Usage:", "기본 도움말 출력 불량")
	testutil.AssertContains(t, output, "testapp [flags]", "기본 도움말 출력 불량")
}

func TestSubcommandGroups(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "app", Short: "테스트 앱"}
	root.AddCommand(&wcli.Command{Use: "deploy", Short: "배포", GroupName: "배포 관리"})
	root.AddCommand(&wcli.Command{Use: "rollback", Short: "롤백", GroupName: "배포 관리"})
	root.AddCommand(&wcli.Command{Use: "logs", Short: "로그 조회", GroupName: "운영"})
	root.AddCommand(&wcli.Command{Use: "status", Short: "상태 확인"}) // 그룹 없음

	var buf bytes.Buffer
	root.OutWriter = &buf
	root.Help()
	out := buf.String()

	// 그룹 헤더 출력
	testutil.AssertContains(t, out, "배포 관리:", "'배포 관리:' 그룹 헤더가 출력에 없음")
	testutil.AssertContains(t, out, "운영:", "'운영:' 그룹 헤더가 출력에 없음")

	// 그룹 내 커맨드 출력
	testutil.AssertContains(t, out, "deploy", "'deploy' 커맨드가 출력에 없음")
	testutil.AssertContains(t, out, "rollback", "'rollback' 커맨드가 출력에 없음")

	// 그룹 없는 커맨드는 Available Commands에 출력
	testutil.AssertContains(t, out, "Available Commands", "'Available Commands' 섹션이 출력에 없음")
	testutil.AssertContains(t, out, "status", "'status' 커맨드가 출력에 없음")
}

func TestFlagGroupNoteInHelp(t *testing.T) {
	t.Parallel()

	cmd := &wcli.Command{Use: "app", Short: "테스트"}
	var jsonFlag, yamlFlag bool
	cmd.Flags().BoolVar(&jsonFlag, "json", "", false, "JSON 출력")
	cmd.Flags().BoolVar(&yamlFlag, "yaml", "", false, "YAML 출력")
	cmd.Flags().MarkFlagsMutuallyExclusive("json", "yaml")

	var buf bytes.Buffer
	cmd.OutWriter = &buf
	cmd.Help()
	out := buf.String()

	testutil.AssertContains(t, out, "mutually exclusive", "'mutually exclusive' 주석이 출력에 없음")
	testutil.AssertContains(t, out, "json", "플래그 이름이 출력에 없음")
	testutil.AssertContains(t, out, "yaml", "플래그 이름이 출력에 없음")
}

func TestCategorizedLocalFlagsInHelp(t *testing.T) {
	t.Parallel()

	cmd := &wcli.Command{Use: "app", Short: "테스트"}
	var host, token string
	var verbose bool

	cmd.Flags().StringVar(&host, "host", "H", "localhost", "대상 호스트")
	cmd.Flags().StringVar(&token, "token", "t", "", "인증 토큰")
	cmd.Flags().BoolVar(&verbose, "verbose", "v", false, "상세 출력")

	err := cmd.Flags().SetCategory("host", "연결")
	testutil.AssertNoError(t, err, "host 카테고리 설정 실패")
	err = cmd.Flags().SetCategory("token", "인증")
	testutil.AssertNoError(t, err, "token 카테고리 설정 실패")

	var buf bytes.Buffer
	cmd.OutWriter = &buf
	cmd.Help()
	out := buf.String()

	testutil.AssertContains(t, out, "Flags:", "'Flags:' 섹션이 출력에 없음")
	testutil.AssertContains(t, out, "연결:", "카테고리 헤더가 출력에 없음")
	testutil.AssertContains(t, out, "인증:", "카테고리 헤더가 출력에 없음")
	testutil.AssertContains(t, out, "host", "카테고리 플래그 출력 누락")
	testutil.AssertContains(t, out, "token", "카테고리 플래그 출력 누락")
	testutil.AssertContains(t, out, "verbose", "카테고리 플래그 출력 누락")
	testutil.AssertTruef(t, strings.Index(out, "verbose") <= strings.Index(out, "연결:"),
		"카테고리 없는 플래그는 카테고리 헤더보다 먼저 출력되어야 함: %q", out)
}

func TestCategorizedGlobalFlagsInHelp(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "app", Short: "테스트 앱"}
	child := &wcli.Command{Use: "serve", Short: "서버 실행"}
	root.AddCommand(child)

	var configPath, profile string
	root.PersistentFlags().StringVar(&configPath, "config", "c", "", "설정 파일 경로")
	root.PersistentFlags().StringVar(&profile, "profile", "p", "default", "실행 프로필")

	err := root.PersistentFlags().SetCategory("config", "입력")
	testutil.AssertNoError(t, err, "config 카테고리 설정 실패")
	err = root.PersistentFlags().SetCategory("profile", "실행")
	testutil.AssertNoError(t, err, "profile 카테고리 설정 실패")

	var buf bytes.Buffer
	child.OutWriter = &buf
	child.Help()
	out := buf.String()

	testutil.AssertContains(t, out, "Global Flags:", "'Global Flags:' 섹션이 출력에 없음")
	testutil.AssertContains(t, out, "입력:", "글로벌 플래그 카테고리 헤더가 출력에 없음")
	testutil.AssertContains(t, out, "실행:", "글로벌 플래그 카테고리 헤더가 출력에 없음")
	testutil.AssertContains(t, out, "config", "글로벌 플래그 출력 누락")
	testutil.AssertContains(t, out, "profile", "글로벌 플래그 출력 누락")
}

func TestCustomHelpTemplateFlagFields(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	cmd := &wcli.Command{
		Use:          "custom_app",
		Short:        "커스텀 템플릿 테스트",
		OutWriter:    &buf,
		HelpTemplate: `{{range .LocalFlags}}Flag: {{.Name}} ({{.Shorthand}}), Type: {{.TypeStr}}, Required: {{.Required}}, Usage: {{.Usage}}{{end}}`,
		Run:          func(ctx *wcli.Context) error { return nil },
	}

	var name string
	cmd.Flags().StringVar(&name, "name", "n", "", "사용자 이름")
	_ = cmd.Flags().MarkRequired("name")

	err := cmd.Execute([]string{"--help"})
	testutil.AssertNoError(t, err, "--help 실행 에러")

	out := buf.String()
	testutil.AssertContains(t, out, "Flag: name (n), Type: string, Required: true, Usage: 사용자 이름",
		"커스텀 템플릿 플래그 필드 렌더링 실패")
}

// TestBrokenHelpTemplateReturnsError 잘못된 HelpTemplate은 Execute에서 실제 에러로 반환되고
// ErrWriter에 한 번만 출력되어야 한다.
func TestBrokenHelpTemplateReturnsError(t *testing.T) {
	t.Parallel()

	var errBuf bytes.Buffer
	cmd := &wcli.Command{
		Use:          "app",
		ErrWriter:    &errBuf,
		HelpTemplate: "{{.Bad",
		Run:          func(ctx *wcli.Context) error { return nil },
	}

	err := cmd.Execute([]string{"--help"})
	testutil.AssertError(t, err)
	testutil.AssertContains(t, err.Error(), "help template")
	out := errBuf.String()
	testutil.AssertContains(t, out, "Error:")
	testutil.AssertContains(t, out, "help template")
	testutil.AssertNotContains(t, out, "Help template error:")
	testutil.AssertEqual(t, strings.Count(out, "help template"), 1)
}

// TestAllGroupedSubcommandsHelp 모든 서브커맨드가 그룹에 속하면 Available Commands 헤더를
// 출력하지 않고, 그룹 목록과 하단 --help 안내 문구는 유지한다.
func TestAllGroupedSubcommandsHelp(t *testing.T) {
	t.Parallel()

	root := &wcli.Command{Use: "app", Short: "테스트 앱"}
	root.AddCommand(&wcli.Command{Use: "deploy", Short: "배포", GroupName: "배포 관리"})
	root.AddCommand(&wcli.Command{Use: "rollback", Short: "롤백", GroupName: "배포 관리"})

	var buf bytes.Buffer
	root.OutWriter = &buf
	root.Help()
	out := buf.String()

	testutil.AssertNotContains(t, out, "Available Commands")
	testutil.AssertContains(t, out, "배포 관리:")
	testutil.AssertContains(t, out, "deploy")
	testutil.AssertContains(t, out, `Use "app [command] --help"`)
	testutil.AssertContains(t, out, "for more information about a command")
}
