package wcli_test

import (
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

// TestRequiredFlagValidationDeterministic 필수 플래그가 둘 이상 동시에
// 누락된 경우, Validate()가 항상 동일한(이름순으로 가장 앞선) 플래그를
// 보고하는지 확인합니다. 내부적으로 map을 그대로 순회하면 Go의 무작위
// 맵 순회 순서 때문에 실행마다 다른 플래그가 보고될 수 있습니다.
func TestRequiredFlagValidationDeterministic(t *testing.T) {
	var zeta, alpha, mid string

	fs := wcli.NewFlagSet()
	// 등록 순서를 알파벳 순서와 다르게 섞어, 등록 순서가 아니라 정렬 순서로
	// 보고되는지도 함께 검증한다.
	fs.StringVar(&zeta, "zeta", "", "", "z")
	fs.StringVar(&alpha, "alpha", "", "", "a")
	fs.StringVar(&mid, "mid", "", "", "m")
	for _, name := range []string{"zeta", "alpha", "mid"} {
		if err := fs.MarkRequired(name); err != nil {
			t.Fatalf("MarkRequired(%s) 실패: %v", name, err)
		}
	}

	for i := 0; i < 50; i++ {
		err := fs.Validate()
		if err == nil {
			t.Fatal("세 플래그 모두 미설정 상태이므로 에러가 발생해야 함")
		}
		valErr, ok := err.(*wcli.ValidationError)
		if !ok {
			t.Fatalf("*wcli.ValidationError 기대, 실제: %T", err)
		}
		if valErr.FlagName != "alpha" {
			t.Fatalf("반복 #%d: 이름순으로 가장 앞선 'alpha'가 보고되어야 하지만 실제: %q", i, valErr.FlagName)
		}
	}
}

func TestFlagSet_Reset(t *testing.T) {
	var strVal string
	var intVal int
	var boolVal bool
	var listVal []string

	fs := wcli.NewFlagSet()
	fs.StringVar(&strVal, "name", "n", "default-name", "")
	fs.IntVar(&intVal, "count", "c", 10, "")
	fs.BoolVar(&boolVal, "verbose", "v", false, "")
	fs.StringSliceVar(&listVal, "items", "i", []string{"a", "b"}, "")

	// 1. 초기값 확인
	if strVal != "default-name" || intVal != 10 || boolVal != false || len(listVal) != 2 {
		t.Fatalf("초기값 불일치: str=%s int=%d bool=%v list=%v", strVal, intVal, boolVal, listVal)
	}

	// 2. 값 변경 파싱
	_, err := fs.Parse([]string{"--name", "custom", "--count", "99", "--verbose", "--items", "c"})
	if err != nil {
		t.Fatalf("파싱 실패: %v", err)
	}
	if strVal != "custom" || intVal != 99 || boolVal != true || len(listVal) != 3 {
		t.Fatalf("파싱 후 값 불일치: str=%s int=%d bool=%v list=%v", strVal, intVal, boolVal, listVal)
	}
	if !fs.Changed("name") || !fs.Changed("count") || !fs.Changed("verbose") || !fs.Changed("items") {
		t.Fatalf("Changed 플래그 상태 불일치")
	}

	// 3. Reset 호출 후 기본값 복원 확인
	fs.Reset()
	if strVal != "default-name" || intVal != 10 || boolVal != false || len(listVal) != 2 {
		t.Fatalf("Reset 후 값 복원 실패: str=%s int=%d bool=%v list=%v", strVal, intVal, boolVal, listVal)
	}
	if fs.Changed("name") || fs.Changed("count") || fs.Changed("verbose") || fs.Changed("items") {
		t.Fatalf("Reset 후 Changed 상태가 false여야 함")
	}
}

func TestCommand_ResetFlags(t *testing.T) {
	var rootFlag string
	var subFlag int

	rootCmd := &wcli.Command{
		Use: "app",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	rootCmd.PersistentFlags().StringVar(&rootFlag, "global", "g", "root-default", "")

	subCmd := &wcli.Command{
		Use: "sub",
		Run: func(ctx *wcli.Context) error { return nil },
	}
	subCmd.Flags().IntVar(&subFlag, "port", "p", 8080, "")
	rootCmd.AddCommand(subCmd)

	// 1차 실행
	if err := rootCmd.Execute([]string{"sub", "--global", "modified", "--port", "9090"}); err != nil {
		t.Fatalf("1차 실행 실패: %v", err)
	}
	if rootFlag != "modified" || subFlag != 9090 {
		t.Fatalf("1차 실행 값 불일치: global=%s port=%d", rootFlag, subFlag)
	}

	// ResetFlags 호출
	rootCmd.ResetFlags()
	if rootFlag != "root-default" || subFlag != 8080 {
		t.Fatalf("ResetFlags 후 값 불일치: global=%s port=%d", rootFlag, subFlag)
	}

	// 2차 실행 (기본값 상태에서 실행 확인)
	if err := rootCmd.Execute([]string{"sub"}); err != nil {
		t.Fatalf("2차 실행 실패: %v", err)
	}
	if rootFlag != "root-default" || subFlag != 8080 {
		t.Fatalf("2차 실행 값 불일치: global=%s port=%d", rootFlag, subFlag)
	}
}

func TestFlagSet_DependencyInjection(t *testing.T) {
	t.Parallel()

	fs := wcli.NewFlagSet()
	var host string
	var port int

	fs.StringVar(&host, "host", "h", "localhost", "서버 호스트")
	fs.IntVar(&port, "port", "p", 80, "서버 포트")

	fs.BindEnv("host", "APP_HOST")
	fs.BindConfig("port", "server.port")

	// Mock 환경변수 및 설정 주입
	mockEnv := map[string]string{
		"APP_HOST": "192.168.1.100",
	}
	fs.SetLookupEnv(func(key string) (string, bool) {
		val, ok := mockEnv[key]
		return val, ok
	})

	mockConfig := map[string]any{
		"server.port": 9999,
	}
	fs.SetConfigGetter(func(key string) any {
		return mockConfig[key]
	})

	// 빈 인자로 Parse 후 Validate 실행
	rem, err := fs.Parse([]string{})
	if err != nil {
		t.Fatalf("Parse 실패: %v", err)
	}
	if len(rem) != 0 {
		t.Fatalf("예상치 못한 남은 인자: %v", rem)
	}

	if err := fs.Validate(); err != nil {
		t.Fatalf("Validate 실패: %v", err)
	}

	if host != "192.168.1.100" {
		t.Fatalf("주입된 env 바인딩 실패. got: %s, want: 192.168.1.100", host)
	}
	if port != 9999 {
		t.Fatalf("주입된 config 바인딩 실패. got: %d, want: 9999", port)
	}
}

// TestValidateEnvErrorDeterministicOrder env 바인딩 검증 에러는 맵 순회 순서와 무관하게
// 플래그 이름 순으로 결정된다.
func TestValidateEnvErrorDeterministicOrder(t *testing.T) {
	t.Parallel()

	for i := 0; i < 20; i++ {
		var alpha, beta int
		fs := wcli.NewFlagSet()
		fs.IntVar(&alpha, "alpha", "", 0, "")
		fs.IntVar(&beta, "beta", "", 0, "")
		testutil.AssertNoError(t, fs.BindEnv("alpha", "WCLI_TEST_ALPHA"))
		testutil.AssertNoError(t, fs.BindEnv("beta", "WCLI_TEST_BETA"))
		fs.SetLookupEnv(func(k string) (string, bool) {
			switch k {
			case "WCLI_TEST_ALPHA", "WCLI_TEST_BETA":
				return "not-a-number", true
			}
			return "", false
		})

		_, err := fs.Parse(nil)
		testutil.AssertNoError(t, err)
		err = fs.Validate()
		testutil.AssertError(t, err)
		var flagErr *wcli.FlagError
		testutil.AssertErrorAs(t, err, &flagErr)
		testutil.AssertEqual(t, flagErr.FlagName, "alpha")
	}
}
