package wcli_test

import (
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestFlagGroupConstraintsUnknownFlag 등록되지 않은 플래그 이름이 그룹 제약에 전달되면
// 조용히 무시되지 않고 FlagError를 반환한다.
func TestFlagGroupConstraintsUnknownFlag(t *testing.T) {
	t.Parallel()

	t.Run("상호 배제 미등록 플래그", func(t *testing.T) {
		t.Parallel()

		var password string
		fs := wcli.NewFlagSet()
		fs.StringVar(&password, "password", "p", "", "비밀번호")

		err := fs.MarkFlagsMutuallyExclusive("password", "pasword")
		testutil.AssertError(t, err)
		var flagErr *wcli.FlagError
		testutil.AssertErrorAs(t, err, &flagErr)
		testutil.AssertEqual(t, flagErr.FlagName, "pasword")
	})

	t.Run("필수 동반 미등록 플래그", func(t *testing.T) {
		t.Parallel()

		var password string
		fs := wcli.NewFlagSet()
		fs.StringVar(&password, "password", "p", "", "비밀번호")

		err := fs.MarkFlagsRequiredTogether("password", "pasword")
		testutil.AssertError(t, err)
		var flagErr *wcli.FlagError
		testutil.AssertErrorAs(t, err, &flagErr)
		testutil.AssertEqual(t, flagErr.FlagName, "pasword")
	})

	t.Run("등록된 플래그만 전달하면 제약 등록 성공", func(t *testing.T) {
		t.Parallel()

		var jsonOut, yamlOut bool
		fs := wcli.NewFlagSet()
		fs.BoolVar(&jsonOut, "json", "j", false, "JSON 출력")
		fs.BoolVar(&yamlOut, "yaml", "y", false, "YAML 출력")

		testutil.AssertNoError(t, fs.MarkFlagsMutuallyExclusive("json", "yaml"))
		testutil.AssertNoError(t, fs.MarkFlagsRequiredTogether("json", "yaml"))
	})
}

func TestFlagExclusive(t *testing.T) {
	var jsonOut bool
	var yamlOut bool

	fs := wcli.NewFlagSet()
	fs.BoolVar(&jsonOut, "json", "j", false, "JSON output")
	fs.BoolVar(&yamlOut, "yaml", "y", false, "YAML output")
	testutil.AssertNoError(t, fs.MarkFlagsMutuallyExclusive("json", "yaml"))

	// 1. 하나만 설정되었을 때는 성공
	_, err := fs.Parse([]string{"--json"})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if err := fs.Validate(); err != nil {
		t.Errorf("Validate 실패하면 안 됨: %v", err)
	}

	// 2. 둘 다 설정되었을 때는 Validate 에러 발생
	fs = wcli.NewFlagSet()
	fs.BoolVar(&jsonOut, "json", "j", false, "JSON output")
	fs.BoolVar(&yamlOut, "yaml", "y", false, "YAML output")
	testutil.AssertNoError(t, fs.MarkFlagsMutuallyExclusive("json", "yaml"))

	_, err = fs.Parse([]string{"--json", "--yaml"})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	err = fs.Validate()
	if err == nil {
		t.Error("상호 배제 검증 에러가 발생해야 함")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("에러 메시지에 'mutually exclusive'가 포함되어야 함, 실제: %v", err)
	}
}

func TestFlagRequiredTogether(t *testing.T) {
	var user string
	var password string

	fs := wcli.NewFlagSet()
	fs.StringVar(&user, "user", "u", "", "Username")
	fs.StringVar(&password, "password", "p", "", "Password")
	testutil.AssertNoError(t, fs.MarkFlagsRequiredTogether("user", "password"))

	// 1. 둘 다 설정 안 됨 -> 정상
	_, err := fs.Parse([]string{})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if err := fs.Validate(); err != nil {
		t.Errorf("Validate 실패하면 안 됨: %v", err)
	}

	// 2. 하나만 설정됨 -> 에러
	fs = wcli.NewFlagSet()
	fs.StringVar(&user, "user", "u", "", "Username")
	fs.StringVar(&password, "password", "p", "", "Password")
	testutil.AssertNoError(t, fs.MarkFlagsRequiredTogether("user", "password"))

	_, err = fs.Parse([]string{"--user", "alice"})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	err = fs.Validate()
	if err == nil {
		t.Error("동반 지정 제약조건으로 인해 검증 에러가 발생해야 함")
	}

	// 3. 둘 다 설정됨 -> 정상
	fs = wcli.NewFlagSet()
	fs.StringVar(&user, "user", "u", "", "Username")
	fs.StringVar(&password, "password", "p", "", "Password")
	testutil.AssertNoError(t, fs.MarkFlagsRequiredTogether("user", "password"))

	_, err = fs.Parse([]string{"--user", "alice", "--password", "secret"})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if err := fs.Validate(); err != nil {
		t.Errorf("Validate 실패하면 안 됨: %v", err)
	}
}

// TestExclusiveViaExecute 그룹 제약이 Execute() 경로(combined FlagSet)에서도
// 동작하는지 검증한다. merge()가 그룹 정보를 복사하지 않으면 제약이 무력화된다.
func TestExclusiveViaExecute(t *testing.T) {
	var jsonOut, yamlOut bool
	cmd := &wcli.Command{
		Use:           "app",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	cmd.Flags().BoolVar(&jsonOut, "json", "j", false, "JSON output")
	cmd.Flags().BoolVar(&yamlOut, "yaml", "y", false, "YAML output")
	cmd.Flags().MarkFlagsMutuallyExclusive("json", "yaml")

	// 하나만 설정 -> 정상
	if err := cmd.Execute([]string{"--json"}); err != nil {
		t.Errorf("단일 플래그는 통과해야 함: %v", err)
	}
	// 둘 다 설정 -> 상호 배제 에러
	err := cmd.Execute([]string{"--json", "--yaml"})
	if err == nil {
		t.Fatal("상호 배제 검증 에러가 발생해야 함")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("에러 메시지에 'mutually exclusive' 포함 기대, 실제: %v", err)
	}
}

// TestRequiredTogetherViaPersistent persistent 플래그에 건 동반 제약이
// 하위 커맨드 Execute 경로에서도 동작하는지 검증한다.
func TestRequiredTogetherViaPersistent(t *testing.T) {
	var user, password string
	root := &wcli.Command{Use: "app"}
	root.PersistentFlags().StringVar(&user, "user", "u", "", "Username")
	root.PersistentFlags().StringVar(&password, "password", "p", "", "Password")
	root.PersistentFlags().MarkFlagsRequiredTogether("user", "password")

	sub := &wcli.Command{
		Use:           "run",
		SilenceErrors: true,
		Run:           func(ctx *wcli.Context) error { return nil },
	}
	root.AddCommand(sub)

	// 하나만 설정 -> 에러
	err := root.Execute([]string{"run", "--user", "alice"})
	if err == nil {
		t.Fatal("동반 지정 제약으로 검증 에러가 발생해야 함")
	}
	// 둘 다 설정 -> 정상
	if err := root.Execute([]string{"run", "--user", "alice", "--password", "secret"}); err != nil {
		t.Errorf("둘 다 설정 시 통과해야 함: %v", err)
	}
}
