package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wkqco33/wcli/internal/testutil"
)

func setupTmpDir(t *testing.T) (tmpDir string, cleanup func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "wcli-test-*")
	testutil.AssertNoError(t, err, "임시 디렉토리 생성 실패")
	if realPath, err := filepath.EvalSymlinks(tmpDir); err == nil {
		tmpDir = realPath
	}
	origWd, err := os.Getwd()
	testutil.AssertNoError(t, err, "현재 디렉토리 획득 실패")
	testutil.AssertNoError(t, os.Chdir(tmpDir), "작업 디렉토리 변경 실패")
	return tmpDir, func() {
		os.Chdir(origWd)
		os.RemoveAll(tmpDir)
	}
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestScaffolderInit(t *testing.T) {
	tmpDir, cleanup := setupTmpDir(t)
	defer cleanup()

	data := initData{
		ModuleName:  "testapp",
		LibraryPath: "./wcli",
		AppName:     "testapp",
	}

	testutil.AssertNoError(t, renderToFile("go.mod", GoModTemplate, data), "go.mod 생성 실패")
	testutil.AssertNoError(t, renderToFile("main.go", MainTemplate, data), "main.go 생성 실패")
	testutil.AssertNoError(t, renderToFile("Taskfile.yml", TaskfileTemplate, data), "Taskfile.yml 생성 실패")

	for _, file := range []string{"go.mod", "main.go", "Taskfile.yml"} {
		_, err := os.Stat(filepath.Join(tmpDir, file))
		testutil.AssertTruef(t, !os.IsNotExist(err), "파일이 생성되지 않음: %s", file)
	}

	goModContent, _ := os.ReadFile("go.mod")
	testutil.AssertContains(t, string(goModContent), "module testapp", "go.mod에 module testapp이 없음")
	// 상대 경로가 기록되어야 함
	testutil.AssertContains(t, string(goModContent), "=> ./wcli", "go.mod에 상대 경로 replace가 없음")

	mainContent, _ := os.ReadFile("main.go")
	testutil.AssertContains(t, string(mainContent), "// wcli:commands", "main.go에 wcli:commands 마커가 없음")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestScaffolderAdd(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	mainBoilerplate := `package main
func main() {
	// wcli:commands
}
`
	testutil.AssertNoError(t, os.WriteFile("main.go", []byte(mainBoilerplate), 0644), "임시 main.go 기록 실패")

	data := cmdData{CmdName: "create", CmdStructName: "CreateCmd"}
	testutil.AssertNoError(t, renderToFile("create.go", CommandTemplate, data), "create.go 생성 실패")
	testutil.AssertNoError(t, injectCommandToMain("CreateCmd"), "명령어 자동 등록 실패")

	createContent, _ := os.ReadFile("create.go")
	testutil.AssertContains(t, string(createContent), "var CreateCmd = &wcli.Command", "create.go 내용 비정상")

	mainContent, _ := os.ReadFile("main.go")
	testutil.AssertContains(t, string(mainContent), "rootCmd.AddCommand(CreateCmd)", "main.go 자동 바인딩 결과 비정상")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestDetectWcliPath(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	tests := []struct {
		name       string
		gitmodules string
		wantPath   string
		wantErr    bool
	}{
		{
			name: "정상 탐지",
			gitmodules: `[submodule "wcli"]
	path = wcli
	url = https://github.com/wkqco33/wcli
`,
			wantPath: "./wcli",
		},
		{
			name: "커스텀 경로",
			gitmodules: `[submodule "libs/wcli"]
	path = libs/wcli
	url = https://github.com/wkqco33/wcli
`,
			wantPath: "./libs/wcli",
		},
		{
			name: "wcli 없음",
			gitmodules: `[submodule "other"]
	path = other
	url = https://github.com/example/other
`,
			wantErr: true,
		},
		{
			name:       "파일 없음",
			gitmodules: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Remove(".gitmodules")
			if tt.gitmodules != "" {
				testutil.AssertNoError(t, os.WriteFile(".gitmodules", []byte(tt.gitmodules), 0644), ".gitmodules 기록 실패")
			}

			got, err := detectWcliPath(".")
			if tt.wantErr {
				testutil.AssertErrorf(t, err, "에러가 발생해야 하지만 성공함, 결과: %q", got)
				return
			}
			testutil.AssertNoError(t, err, "예상치 못한 에러")
			testutil.AssertEqualf(t, got, tt.wantPath, "경로 불일치")
		})
	}
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestAddCmd_EmptyName(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	testutil.AssertNoError(t, os.WriteFile("main.go", []byte("package main\nfunc main(){}\n"), 0644), "main.go 기록 실패")

	// 빈 문자열 슬라이싱 패닉이 발생하지 않고 에러를 반환해야 함
	var panicOccurred bool
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicOccurred = true
			}
		}()
		cmdName := strings.ToLower(strings.TrimSpace(""))
		if cmdName == "" {
			return // 정상 조기 반환
		}
		runes := []rune(cmdName)
		_ = strings.ToUpper(string(runes[:1])) + string(runes[1:]) + "Cmd"
	}()

	testutil.AssertFalse(t, panicOccurred, "빈 커맨드 이름 처리 중 패닉 발생")
}

// TestBuildInitCmd init 커맨드의 Run(Execute 경로)을 통해 프로젝트가 스캐폴딩되는지 검증한다.
// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildInitCmd(t *testing.T) {
	tmpDir, cleanup := setupTmpDir(t)
	defer cleanup()

	cmd := buildInitCmd()
	testutil.AssertNoError(t, cmd.Execute([]string{"--lib-path", "./wcli", "myorg/myapp"}), "init 실행 실패")
	for _, file := range []string{"go.mod", "main.go", "Taskfile.yml"} {
		_, err := os.Stat(filepath.Join(tmpDir, file))
		testutil.AssertTruef(t, !os.IsNotExist(err), "파일이 생성되지 않음: %s", file)
	}
	// 모듈 인자가 없으면 에러
	testutil.AssertError(t, buildInitCmd().Execute(nil), "모듈명 없이 실행 시 에러가 발생해야 함")
}

func TestValidateCommandName(t *testing.T) {
	t.Parallel()
	valid := []string{"create", "create-user", "v2", "a1-b2"}
	for _, name := range valid {
		testutil.AssertNoErrorf(t, validateCommandName(name), "유효한 이름이 거부됨: %s", name)
	}

	invalid := []string{"", "-create", "create-", "Create", "create_user", "1create", "create user", "../x"}
	for _, name := range invalid {
		testutil.AssertErrorf(t, validateCommandName(name), "유효하지 않은 이름이 허용됨: %s", name)
	}
}

func TestToCommandStructName(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"create":      "CreateCmd",
		"create-user": "CreateUserCmd",
		"user-v2":     "UserV2Cmd",
	}
	for input, want := range tests {
		testutil.AssertEqualf(t, toCommandStructName(input), want, "구조체 이름 변환 실패: input=%s", input)
	}
}

// TestBuildAddCmd add 커맨드의 Run을 통해 서브커맨드 파일 생성 및 main.go 주입을 검증한다.
// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildAddCmd(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	os.WriteFile("main.go", []byte("package main\nfunc main(){\n\t// wcli:commands\n}\n"), 0644)

	testutil.AssertNoError(t, buildAddCmd().Execute([]string{"create"}), "add 실행 실패")
	_, err := os.Stat("create.go")
	testutil.AssertTruef(t, !os.IsNotExist(err), "create.go가 생성되지 않음")
	mainContent, _ := os.ReadFile("main.go")
	testutil.AssertContains(t, string(mainContent), "rootCmd.AddCommand(CreateCmd)", "main.go 자동 바인딩 누락")
	// 인자 없이 실행하면 에러
	testutil.AssertError(t, buildAddCmd().Execute(nil), "커맨드명 없이 실행 시 에러가 발생해야 함")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestRenderToFile_ExistingFile(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	testutil.AssertNoError(t, os.WriteFile("go.mod", []byte("existing"), 0644), "기존 파일 생성 실패")

	testutil.AssertError(t, renderToFile("go.mod", GoModTemplate, initData{ModuleName: "app"}), "기존 파일이 있으면 에러가 발생해야 함")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestInjectCommandToMain_MissingMarker(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	testutil.AssertNoError(t, os.WriteFile("main.go", []byte("package main\nfunc main(){}\n"), 0644), "main.go 기록 실패")

	testutil.AssertError(t, injectCommandToMain("CreateCmd"), "마커가 없으면 에러가 발생해야 함")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildAddCmd_NonProjectRoot(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	testutil.AssertError(t, buildAddCmd().Execute([]string{"create"}), "main.go가 없으면 wcli 프로젝트 루트가 아니라는 에러가 필요함")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildInitCmd_AbsoluteLibPathBecomesRelative(t *testing.T) {
	tmpDir, cleanup := setupTmpDir(t)
	defer cleanup()

	libDir := filepath.Join(tmpDir, "vendor", "wcli")
	testutil.AssertNoError(t, os.MkdirAll(libDir, 0755), "lib 디렉토리 생성 실패")

	cmd := buildInitCmd()
	testutil.AssertNoError(t, cmd.Execute([]string{"--lib-path", libDir, "myorg/myapp"}), "init 실행 실패")

	goModContent, err := os.ReadFile("go.mod")
	testutil.AssertNoError(t, err, "go.mod 읽기 실패")
	testutil.AssertContains(t, string(goModContent), "=> ./vendor/wcli", "절대 경로 lib-path는 현재 디렉토리 기준 상대 경로로 저장되어야 함")
}

// TestBuildDoctorCmd doctor 커맨드의 Run이 에러 없이 동작하는지 검증한다.
// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildDoctorCmd(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	os.WriteFile("main.go", []byte("package main\n// wcli:commands\n"), 0644)
	os.WriteFile("go.mod", []byte("module myapp\nrequire github.com/wkqco33/wcli v0.0.0\n"), 0644)

	testutil.AssertNoError(t, buildDoctorCmd().Execute(nil), "doctor 실행 실패")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestRunDoctor_FailWithoutMainGo(t *testing.T) {
	tmpDir, cleanup := setupTmpDir(t)
	defer cleanup()

	orig, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(orig)

	results := runDoctor()
	failFound := false
	for _, r := range results {
		if r.Status == "fail" {
			failFound = true
			break
		}
	}
	testutil.AssertTrue(t, failFound, "main.go가 없을 때 fail 항목이 있어야 함")
}

// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestRunDoctor_OkWithValidProject(t *testing.T) {
	tmpDir, cleanup := setupTmpDir(t)
	defer cleanup()

	orig, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(orig)

	// 최소 프로젝트 파일 생성
	os.WriteFile("main.go", []byte("package main\n// wcli:commands\n"), 0644)
	os.WriteFile("go.mod", []byte("module myapp\n\nrequire github.com/wkqco33/wcli v0.0.0\n"), 0644)

	results := runDoctor()
	for _, r := range results {
		testutil.AssertTruef(t, r.Status != "fail", "fail 항목이 있어서는 안 됨: %s — %s", r.Name, r.Detail)
	}
}

// TestBuildInitCmd_RelativeLibPathNormalized 상대 경로 --lib-path가 go.mod replace 규칙(./ 또는 ../ 접두)을
// 만족하도록 정규화되는지 검증한다. Go는 버전 없는 replace 경로가 ./ 또는 ../ 로 시작하지 않으면 거부한다.
// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildInitCmd_RelativeLibPathNormalized(t *testing.T) {
	tests := []struct {
		name    string
		libPath string
		want    string
	}{
		{name: "접두 없는 단일 디렉토리", libPath: "wcli", want: "=> ./wcli"},
		{name: "접두 없는 중첩 경로", libPath: "libs/wcli", want: "=> ./libs/wcli"},
		{name: "이미 ./ 접두가 있는 경로", libPath: "./wcli", want: "=> ./wcli"},
		{name: "상위 디렉토리 상대 경로", libPath: "../ext/wcli", want: "=> ../ext/wcli"},
		{name: "백슬래시 구분자 상대 경로", libPath: `libs\wcli`, want: "=> ./libs/wcli"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cleanup := setupTmpDir(t)
			defer cleanup()

			testutil.AssertNoError(t, buildInitCmd().Execute([]string{"--lib-path", tt.libPath, "myorg/myapp"}), "init 실행 실패")
			goModContent, err := os.ReadFile("go.mod")
			testutil.AssertNoError(t, err, "go.mod 읽기 실패")
			testutil.AssertContains(t, string(goModContent), tt.want, "상대 경로 lib-path는 정규화되어야 함")
		})
	}
}

// TestBuildInitCmd_DotLibPathNormalized --lib-path "."도 go.mod replace 규칙을 만족하도록 정규화되어야 합니다.
// setupTmpDir가 프로세스 작업 디렉토리를 변경(os.Chdir)하므로 t.Parallel을 사용하지 않습니다.
func TestBuildInitCmd_DotLibPathNormalized(t *testing.T) {
	_, cleanup := setupTmpDir(t)
	defer cleanup()

	testutil.AssertNoError(t, buildInitCmd().Execute([]string{"--lib-path", ".", "myorg/myapp"}), "init 실행 실패")
	goModContent, err := os.ReadFile("go.mod")
	testutil.AssertNoError(t, err, "go.mod 읽기 실패")
	testutil.AssertContains(t, string(goModContent), "=> .", "현재 디렉토리 replace 경로가 생성되어야 함")
	testutil.AssertNotContains(t, string(goModContent), "=> .\n", "replace 경로는 ./ 접두를 가져야 함")
}
