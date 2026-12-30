package rich_test

import (
	"io"
	"os"
	"testing"

	"github.com/wkqco33/wcli/internal/testutil"
	"github.com/wkqco33/wcli/rich"
)

// captureStd target이 가리키는 표준 스트림을 파이프로 교체해 fn 실행 중 출력을 수집합니다.
// 프로세스 전역 os.Stdout/os.Stderr를 교체하므로 t.Parallel() 테스트에서는 사용하지 않습니다.
func captureStd(t *testing.T, target **os.File, fn func()) string {
	t.Helper()
	old := *target
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("파이프 생성 실패: %v", err)
	}
	*target = w
	defer func() {
		*target = old
		r.Close()
	}()

	fn()

	*target = old
	if err := w.Close(); err != nil {
		t.Fatalf("파이프 닫기 실패: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("출력 읽기 실패: %v", err)
	}
	return string(out)
}

// captureStd가 프로세스 전역 os.Stdout/os.Stderr를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestProgressBar_Print_표준에러출력(t *testing.T) {
	pb := rich.NewProgressBar(10)
	pb.FillColor = ""
	pb.EmptyColor = ""

	var stderrOut string
	stdoutOut := captureStd(t, &os.Stdout, func() {
		stderrOut = captureStd(t, &os.Stderr, func() {
			pb.Print(5)
		})
	})

	testutil.AssertEqual(t, stdoutOut, "")
	testutil.AssertContains(t, stderrOut, " 50%")
}

func TestPrint와Println_표준출력(t *testing.T) {
	out := captureStd(t, &os.Stdout, func() {
		rich.Print("[green]안녕[/green] %s", "세상")
		rich.Println(" [red]오류[/red]")
	})

	// 파이프는 터미널이 아니므로 마크업은 제거된 텍스트로 출력된다.
	testutil.AssertEqual(t, out, "안녕 세상 오류\n")
}

func TestSprint_포맷인자(t *testing.T) {
	t.Parallel()

	got := rich.Sprint("[bold]%s[/bold] %d", "값", 7)
	want := rich.Markup("[bold]값[/bold] 7")
	testutil.AssertEqual(t, got, want)
	testutil.AssertContains(t, got, "값")
	testutil.AssertContains(t, got, "7")
	testutil.AssertNotContains(t, got, "%s")
}

// captureStd가 프로세스 전역 os.Stdout/os.Stderr를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestTable과Box_Print_표준출력(t *testing.T) {
	tbl := rich.NewTable("항목", "값").AddRow("나이", "30")
	box := rich.NewBox("내용입니다").WithTitle("제목")

	out := captureStd(t, &os.Stdout, func() {
		tbl.Print()
		box.Print()
	})

	testutil.AssertContains(t, out, "항목")
	testutil.AssertContains(t, out, "나이")
	testutil.AssertContains(t, out, "30")
	testutil.AssertContains(t, out, "제목")
	testutil.AssertContains(t, out, "내용입니다")
	testutil.AssertContains(t, out, "┌")
}

// runWithStdin os.Stdin을 지정한 내용의 임시 파일로 교체하고 fn 실행 중 os.Stderr 출력을 반환합니다.
func runWithStdin(t *testing.T, content string, fn func()) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stdin-*")
	if err != nil {
		t.Fatalf("임시 stdin 파일 생성 실패: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("임시 stdin 파일 기록 실패: %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("임시 stdin 파일 탐색 실패: %v", err)
	}

	oldStdin := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = oldStdin }()

	return captureStd(t, &os.Stderr, fn)
}

// captureStd가 프로세스 전역 os.Stdout/os.Stderr를 교체하므로 t.Parallel()을 호출하지 않습니다.
func TestPrompt래퍼들_표준입출력(t *testing.T) {
	t.Run("Prompt 입력값", func(t *testing.T) {
		var got string
		var err error
		stderr := runWithStdin(t, "입력값\n", func() {
			got, err = rich.Prompt("이름", "기본값")
		})
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, got, "입력값")
		testutil.AssertContains(t, stderr, "이름 [기본값]: ")
	})

	t.Run("Prompt 기본값", func(t *testing.T) {
		var got string
		var err error
		runWithStdin(t, "\n", func() {
			got, err = rich.Prompt("이름", "기본값")
		})
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, got, "기본값")
	})

	t.Run("PasswordPrompt", func(t *testing.T) {
		var got string
		var err error
		stderr := runWithStdin(t, "secret\n", func() {
			got, err = rich.PasswordPrompt("비밀번호")
		})
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, got, "secret")
		testutil.AssertContains(t, stderr, "비밀번호: ")
	})

	t.Run("Confirm", func(t *testing.T) {
		var got bool
		var err error
		stderr := runWithStdin(t, "y\n", func() {
			got, err = rich.Confirm("계속하시겠습니까?", false)
		})
		testutil.AssertNoError(t, err)
		testutil.AssertTrue(t, got)
		testutil.AssertContains(t, stderr, "[y/N]")
	})

	t.Run("Select", func(t *testing.T) {
		var got string
		var err error
		stderr := runWithStdin(t, "2\n", func() {
			got, err = rich.Select("환경 선택", []string{"dev", "prod"})
		})
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, got, "prod")
		testutil.AssertContains(t, stderr, "환경 선택")
		testutil.AssertContains(t, stderr, "번호 선택 (1-2): ")
	})
}
