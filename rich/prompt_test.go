package rich_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/wkqco33/wcli/internal/testutil"
	"github.com/wkqco33/wcli/rich"
)

func TestFPrompt_Default(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("\n") // 빈 입력
	var out bytes.Buffer
	result, err := rich.FPrompt(&out, in, "이름", "홍길동")
	testutil.AssertNoError(t, err, "FPrompt 오류")
	testutil.AssertEqualf(t, result, "홍길동", "기본값 반환 기대")
}

func TestFPrompt_UserInput(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("철수\n")
	var out bytes.Buffer
	result, err := rich.FPrompt(&out, in, "이름", "홍길동")
	testutil.AssertNoError(t, err, "FPrompt 오류")
	testutil.AssertEqualf(t, result, "철수", "입력값 반환 기대")
}

func TestFConfirm_Yes(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("y\n")
	var out bytes.Buffer
	result, err := rich.FConfirm(&out, in, "계속하시겠습니까?", false)
	testutil.AssertNoError(t, err, "FConfirm 오류")
	testutil.AssertTrue(t, result, "'y' 입력 시 true 반환 기대")
}

func TestFConfirm_No(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("no\n")
	var out bytes.Buffer
	result, err := rich.FConfirm(&out, in, "계속하시겠습니까?", true)
	testutil.AssertNoError(t, err, "FConfirm 오류")
	testutil.AssertFalse(t, result, "'no' 입력 시 false 반환 기대")
}

func TestFConfirm_Default(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("\n") // 빈 입력
	var out bytes.Buffer
	result, err := rich.FConfirm(&out, in, "계속하시겠습니까?", true)
	testutil.AssertNoError(t, err, "FConfirm 오류")
	testutil.AssertTrue(t, result, "빈 입력 시 defaultVal(true) 반환 기대")
}

func TestFSelect_ValidChoice(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("2\n")
	var out bytes.Buffer
	result, err := rich.FSelect(&out, in, "환경 선택", []string{"dev", "staging", "prod"})
	testutil.AssertNoError(t, err, "FSelect 오류")
	testutil.AssertEqualf(t, result, "staging", "2번 선택 시 'staging' 기대")
}

func TestFSelect_EmptyChoices(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("1\n")
	var out bytes.Buffer
	_, err := rich.FSelect(&out, in, "선택", nil)
	testutil.AssertErrorIs(t, err, rich.ErrNoChoices)
}

func TestFSelect_ExceedRetry(t *testing.T) {
	t.Parallel()
	// 항상 잘못된 번호 입력 (3회 초과)
	in := strings.NewReader("99\n99\n99\n")
	var out bytes.Buffer
	_, err := rich.FSelect(&out, in, "선택", []string{"a", "b"})
	testutil.AssertErrorIs(t, err, rich.ErrInvalidInput)
	// 재시도 루프가 매 시도마다 bufio.Reader를 새로 만들면 두 번째 시도부터
	// 미리 읽혀 버려진 입력 때문에 EOF가 나서 "3회 재시도" 에러가 아니라
	// 엉뚱한(예: EOF) 에러로 조기 종료된다. 정확히 3회 시도 후의 에러인지 확인한다.
	testutil.AssertContains(t, err.Error(), "3 attempts", "3회 재시도 소진 에러를 기대함")
}

func TestFPrompt_ReuseSameReaderAcrossCalls(t *testing.T) {
	t.Parallel()
	// 하나의 io.Reader에 여러 줄이 한 번에 준비되어 있고(파이프/스크립트 입력을
	// 흉내), 이를 여러 번의 별도 FPrompt 호출에 걸쳐 순서대로 소비하는 시나리오.
	// 과거에는 호출마다 새 bufio.Reader를 만들어 미리 읽힌 뒷줄이 유실되었다.
	in := strings.NewReader("first\nsecond\nthird\n")
	var out bytes.Buffer

	a, err := rich.FPrompt(&out, in, "이름1", "")
	testutil.AssertNoError(t, err, "첫 번째 FPrompt 오류")
	testutil.AssertEqualf(t, a, "first", "첫 번째 값 불일치")

	b, err := rich.FPrompt(&out, in, "이름2", "")
	testutil.AssertNoError(t, err, "두 번째 FPrompt 오류")
	testutil.AssertEqualf(t, b, "second", "두 번째 값 불일치")

	c, err := rich.FPrompt(&out, in, "이름3", "")
	testutil.AssertNoError(t, err, "세 번째 FPrompt 오류")
	testutil.AssertEqualf(t, c, "third", "세 번째 값 불일치")
}

func TestFPasswordPrompt(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("mysecret\n")
	var out bytes.Buffer
	result, err := rich.FPasswordPrompt(&out, in, "비밀번호")
	testutil.AssertNoError(t, err, "FPasswordPrompt 오류")
	testutil.AssertEqualf(t, result, "mysecret", "비밀번호 값 불일치")
}

func TestFPasswordPrompt_PreservesSpaces(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "앞뒤 공백 보존",
			input: "  secret  \n",
			want:  "  secret  ",
		},
		{
			name:  "CRLF 줄바꿈만 제거하고 공백 보존",
			input: " secret\r\n",
			want:  " secret",
		},
		{
			name:  "일반 비밀번호",
			input: "secret\n",
			want:  "secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := strings.NewReader(tt.input)
			var out bytes.Buffer
			result, err := rich.FPasswordPrompt(&out, in, "비밀번호")
			testutil.AssertNoError(t, err)
			testutil.AssertEqual(t, result, tt.want)
		})
	}
}

// SetTerminalHooksForTesting으로 패키지 전역 훅을 교체하므로 t.Parallel을 사용하지 않습니다.
func TestFPasswordPrompt_TerminalMode(t *testing.T) {
	cleanup := rich.SetTerminalHooksForTesting(
		func(fd int) bool { return true },
		func() (string, error) { return "mock-masked-secret", nil },
	)
	defer cleanup()

	var out bytes.Buffer
	// os.Stdin을 전달해도 mock 훅이 가로챔
	result, err := rich.FPasswordPrompt(&out, os.Stdin, "비밀번호")
	testutil.AssertNoError(t, err, "FPasswordPrompt 오류")
	testutil.AssertEqualf(t, result, "mock-masked-secret", "터미널 모드 패스워드 반환 기대")
}

// errReader 항상 지정된 오류를 반환하는 io.Reader입니다.
type errReader struct{ err error }

func (r *errReader) Read(p []byte) (int, error) { return 0, r.err }

func TestFConfirm_잘못된입력값(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	got, err := rich.FConfirm(&out, strings.NewReader("maybe\n"), "계속하시겠습니까?", false)
	testutil.AssertFalse(t, got, "잘못된 입력 시 false 반환 기대")
	testutil.AssertErrorIs(t, err, rich.ErrInvalidInput)
}

func TestFPrompt_읽기오류(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("read boom")
	var out bytes.Buffer
	_, err := rich.FPrompt(&out, &errReader{err: errBoom}, "이름", "기본")
	testutil.AssertErrorIs(t, err, errBoom)
}

func TestFConfirm_읽기오류(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("read boom")
	var out bytes.Buffer
	_, err := rich.FConfirm(&out, &errReader{err: errBoom}, "계속하시겠습니까?", true)
	testutil.AssertErrorIs(t, err, errBoom)
}

func TestFSelect_읽기오류(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("read boom")
	var out bytes.Buffer
	_, err := rich.FSelect(&out, &errReader{err: errBoom}, "선택", []string{"a", "b"})
	testutil.AssertErrorIs(t, err, errBoom)
}

func TestFPasswordPrompt_읽기오류(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("read boom")
	var out bytes.Buffer
	_, err := rich.FPasswordPrompt(&out, &errReader{err: errBoom}, "비밀번호")
	testutil.AssertErrorIs(t, err, errBoom)
}
