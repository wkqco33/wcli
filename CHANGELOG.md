# Changelog

모든 주요 변경 사항은 이 파일에 기록됩니다.
이 프로젝트는 [Semantic Versioning](https://semver.org/spec/v2.0.0.html) 및 [Keep a Changelog](https://keepachangelog.com/ko/1.0.0/) 형식을 준수합니다.

## [Unreleased]

## [v0.4.0] - 2026-12-30

### 추가 (Added)

- **설정 로드 typed error (`config`)**
  - `config.Error{Op, Path, Type, Err}` (Unwrap 지원)와 `ErrParse`/`ErrUnsupportedType` 센티널 추가
  - `ReadInConfig`/`ReloadConfig`/`AutoDiscoverConfig`/`Load` 실패에 맥락·원인 래핑
- **프롬프트 에러 센티널 (`rich`)**
  - `ErrInvalidInput`, `ErrNoChoices` 추가 후 `%w`로 래핑 (`errors.Is` 분기 가능)
- **설정 감시 API 확장 (`config`)**
  - `(*Store).WatchConfig`/`(*Store).StopWatching` 추가(패키지 함수는 전역 Store 위임)
- **로거 레벨 동시성 안전 설정 (`logging`)**
  - `DefaultLogger.SetMinLevel(LogLevel)` 추가, 스캐폴딩 템플릿과 예제 갱신

### 변경 (Changed)

- **`OnConfigChange` 시그니처 변경 (`config`)**: `func()` → `func(err error)` (리로드 실패 전달)
- **`FlagSet.All()`이 플래그 복사본 반환 (`flag`)**: 내부 맵과의 불일치 방지
- **진행률 출력 스트림 (`rich`)**: `ProgressBar.Print`가 stdout → stderr로 출력
- **`wcli` 종료 코드 (`cmd/wcli`)**: 플래그/검증 오류는 2, 그 외 오류는 1
- **CI 게이트 정렬**: `lint` 잡(staticcheck) 추가, 테스트 단계 플래그를 `-race -parallel=8 -count=1`로 통일
- **`DefaultLogger.MinLevel` 필드 의미 명확화 (`logging`)**: 생성 시 초기화용으로 문서화하고 실행 중 변경은 `SetMinLevel` 사용 안내
- **테스트 규약 정리**: 루트/config/rich/logging/cmd 테스트를 `internal/testutil` 단언과 `t.Parallel()`로 전환(전역 상태를 쓰는 테스트는 사유와 함께 예외)

### 수정 (Fixed)

- **`Spinner.Stop` 동시성 수정 (`rich`)**: `animate` goroutine 종료를 기다린 뒤 출력해 data race·프레임 뒤늦은 출력·goroutine 누수 제거
- **터미널 에코 복원 오류 처리 (`rich`)**: 복원 실패를 에러로 반환하고 `defer`로 복원
- **설정 리로드 실패 무시 수정 (`config`)**: 파일 손상/파싱 실패를 콜백으로 전달
- **설정 저장 close 오류 무시 수정 (`config`)**: `WriteDefault`가 flush 실패를 성공으로 보고하지 않도록 수정
- **`ErrCommandNotFound` 계약 정합 (`command`)**: 실제로 래핑 반환해 `errors.Is` 동작, 제안 문구는 경계 출력으로 분리
- **도움말 템플릿 오류 처리 (`help`)**: 렌더 오류를 `Execute`가 반환하고 중복 보고 제거
- **플래그 변환 실패 처리 (`flag`)**: `wasSet`을 변환 성공 후에만 설정, `%w`로 원인 보존
- **`Store` hook getter 레이스 수정 (`config`)**: 함수 포인터를 RLock 아래 스냅샷
- **도움말 템플릿 캐시 상한 (`help`)**: 무제한 `sync.Map` → 최대 1024 상한
- **명령 argv 로그 제거 (`command`)**: 시크릿 유출 방지를 위해 명령 이름과 인자 개수만 기록
- **무효 hex 마크업 태그 정합 (`rich`)**: `Markup`과 `stripMarkup` 결과 일치
- **`wcli doctor` I/O 주입 및 에러 처리 (`cmd/wcli`)**: 주입된 read/stat 사용, 권한 오류와 파일 부재 구분, 읽기 오류 래핑
- **exported 심볼 문서 주석 보완**: `config.Store` 메서드 및 에러 타입 `Error`/`Unwrap` 문서화

## [v0.3.0] - 2026-12-30

### 추가 (Added)

- **YAML 리스트-오브-맵 파싱 지원 (`config`)**
  - `servers:\n  - name: foo\n    host: localhost` 형태의 리스트-오브-맵을 `[]map[string]any`로 파싱
  - 스칼라 리스트와 리스트-오브-맵 혼재 파싱 지원
  - 키와 **같은 들여쓰기**에 오는 리스트(`server:\n- name: foo`)도 파싱 지원
- **구조체 슬라이스 바인딩 지원 (`config`)**
  - 리스트-오브-맵을 `[]Struct` 필드로 바인딩 (`wcli` 태그 기반)

### 변경 (Changed)

- **서브커맨드 앞 플래그 라우팅 지원 (`command`)**
  - `root --config X sub` 처럼 서브커맨드 앞에 플래그가 온 경우에도 라우팅 수행
  - 플래그 값을 건너뛰며 서브커맨드 위치를 탐색하는 `findSubcommandIndex` 도입
  - `--version`/`--help`/`-h`가 서브커맨드보다 앞에 오면 현재 커맨드가 처리하도록 보장
- **CI Windows Format check 실패 수정**
  - `.gitattributes` 추가로 모든 텍스트 파일을 LF 줄바꿈으로 강제
  - Windows 러너에서 CRLF 체크아웃으로 인해 `gofmt -l`이 모든 파일을 위반으로 판단하던 문제 해결
- **`wcli init` Windows 경로 구분자 수정 (`cmd/wcli`)**
  - 절대 lib-path를 상대 경로로 변환할 때 `filepath.ToSlash` 적용
  - Windows에서 go.mod replace 경로가 백슬래시(`./vendor\wcli`)로 생성되던 문제 해결
- **`TestLoadPointer` Windows 환경변수 충돌 수정 (`config`)**
  - `TEMP` 태그가 Windows에서 항상 설정되는 환경변수와 충돌해 YAML 값을 덮어쓰던 문제를 `RATIO` 태그로 변경해 해결
- **`WithFiles` 파일 형식 확장 및 검증 (`config`)**
  - `.ini`/`.cfg`/`.conf`와 `.env` 파일을 소스로 지원
  - 지원하지 않는 확장자는 조용히 무시하지 않고 경로를 포함한 에러로 실패
- **환경변수 바인딩 동작 정리 (`config`, `flag`)**
  - `Load`의 시스템 환경변수 덮어쓰기는 `WithEnv()`를 지정한 경우에만 적용
  - 환경변수에서 온 `[]string` 플래그는 콤마로 분리해 기본값을 대체(CLI 입력은 기존처럼 기본값에 추가)
- **플래그 그룹 제약 API 변경 (`flag`)**
  - `MarkFlagsMutuallyExclusive`/`MarkFlagsRequiredTogether`가 미등록 플래그 이름에 대해 `*FlagError`를 반환
- **대용량 파일 책임 단위 분할 (동작 변경 없음)**
  - 루트 패키지: `flag.go` → `flag.go`/`flag_parse.go`/`flag_validate.go`, `command.go` → `command.go`/`command_route.go`/`command_suggest.go`
  - `config`: `config.go` → `config.go`/`watch.go`/`parse.go`/`parse_yaml.go`/`parse_formats.go`, `bind.go` → `bind.go`/`bind_struct.go`/`bind_save.go`
  - 테스트 파일도 책임별로 분할(`command_route_test.go`, `flag_validate_test.go`, `flag_constraints_test.go`, `config_store_test.go`)

### 수정 (Fixed)

- **INI 파서 패닉 수정 (`config`)**
  - 값이 따옴표 한 글자(`name = "`)일 때 슬라이스 범위를 벗어나 프로세스가 패닉하던 문제 수정
- **인라인 주석 처리 (`config`)**
  - YAML/TOML/.env는 공백 뒤 `#`, INI는 공백 뒤 `;` 인라인 주석을 제거(따옴표 내부와 단어 내부 `#`은 보존)
  - TOML `[db] # 주석` 처럼 섹션 헤더에 붙은 주석도 처리
- **YAML 리스트 스칼라 오파싱 수정 (`config`)**
  - `- http://localhost:3000` 처럼 콜론을 포함한 스칼라가 맵 아이템으로 파싱되던 문제 수정
- **TOML 파서 수정 (`config`)**
  - `[ db ]` 섹션 이름의 내부 공백 제거, 점 표기 키(`a.b = x`)를 중첩 맵으로 저장, strict 모드에서 `[[...]]` 거부
- **YAML 문서 표식 허용 (`config`)**
  - strict 모드에서 `---`/`...` 줄을 파싱 오류로 처리하지 않고 건너뜀
- **`WatchConfig` 중복 감시자 수정 (`config`)**
  - 재호출 시 이전 감시 goroutine이 종료되지 않고 콜백이 중복 실행되던 문제 수정
- **`FlagSet` 병합 시 주입 getter 유실 수정 (`flag`)**
  - `SetLookupEnv`/`SetConfigGetter`로 주입한 함수가 서브커맨드 병합 과정에서 기본값으로 덮이던 문제 수정
- **서브커맨드 라우팅 오탐 수정 (`command`)**
  - 알 수 없는 비-플래그 인자 뒤에 오는 서브커맨드로 라우팅되던 문제 수정
- **근접 positional 오탐 수정 (`command`)**
  - `Run`이 정의된 커맨드에서 서브커맨드와 유사한 인자가 unknown command로 거부되던 문제 수정
- **비결정적 제안/오류 순서 수정 (`command`, `flag`)**
  - `Did you mean?` 제안과 환경변수/설정 검증 오류 선택을 이름순으로 정렬해 재현 가능하게 변경
- **결합 단축 플래그 도움말 처리 (`command`, `flag`)**
  - `-vh` 처럼 `h`가 포함된 결합 단축 플래그가 `unknown flag: -h`로 실패하던 문제 수정
- **빈 도움말 섹션 수정 (`help`)**
  - 모든 서브커맨드가 그룹에 속할 때 빈 `Available Commands:` 헤더가 출력되던 문제 수정
- **미종료 마크업 텍스트 유실 수정 (`rich`)**
  - 짝 없는 `[` 이후의 텍스트가 출력에서 사라지던 문제 수정(리터럴로 복원)
- **`Spinner.Stop` 패닉 및 goroutine 누수 수정 (`rich`)**
  - 터미널/`NoColor` 상태가 Start와 Stop 사이에 달라질 때 nil 채널 close 패닉 또는 goroutine 누수가 발생하던 문제 수정
- **테이블 잘림 정렬 수정 (`rich`)**
  - 말줄임표 실제 표시 폭을 사용하고 마크업 셀은 태그를 제거한 뒤 잘라 테두리와 행 폭이 어긋나지 않도록 수정
- **기호 표시 폭 수정 (`rich`)**
  - `✓`, `★` 등 U+2600–U+27BF 기호를 1칸으로 계산해 박스/테이블 테두리 어긋남 수정
- **비밀번호 프롬프트 수정 (`rich`)**
  - Windows 콘솔에서 에코를 끄고 원래 모드로 복원하도록 구현, 앞뒤 공백이 있는 비밀번호가 보존되도록 줄바꿈만 제거
- **비 linux/darwin 빌드 지원 (`rich`)**
  - freebsd/openbsd 등에서 컴파일되지 않던 터미널 판별/비밀번호 읽기 폴백 추가
- **`wcli init` 상대 lib-path 정규화 (`cmd/wcli`)**
  - `--lib-path wcli` 같은 상대 경로가 `./` 접두 없이 `go.mod` replace에 들어가 생성된 프로젝트가 빌드 실패하던 문제 수정

## [v0.2.0] - 2026-08-18

### 추가 (Added)

- **TDD 경량 테스트 하네스 (`internal/testutil`)**
  - 표준 출력/에러 버퍼 자동 캡처 실행 헬퍼 (`ExecuteCommand`)
  - Go 표준 `t.Helper()` 기반 제로 디펜던시 단언 헬퍼 (`AssertEqual`, `AssertContains`, `AssertErrorIs`, `AssertErrorAs`, `AssertTrue`, `AssertLen` 등)
- **인스턴스 기반 의존성 주입(DI) 및 병렬 테스트(`t.Parallel()`) 지원**
  - `FlagSet` 환경변수 조회(`SetLookupEnv`) 및 설정 조회(`SetConfigGetter`) 주입 지원
  - `config.Store` 환경변수/파일 읽기/스탯 함수 주입 지원
  - `rich` 패키지 테스트용 터미널/비밀번호 판독 훅 지원
- **에러 스키마 확장**
  - 설정 로드/파싱 오류 표현을 위한 `ConfigError` 구조체 추가
- **TDD 워크플로우 및 가이드**
  - `Taskfile.yml`에 TDD 태스크 (`test:fast`, `test:parallel`, `test:watch`) 추가
  - `AGENTS.md` 작성 (개발 철학, TDD 표준 작성법, 검증 태스크, 릴리스 규칙 단일화)

### 변경 (Changed)

- `config` 패키지의 패키지 레벨 함수들을 `Store` 인스턴스 위임으로 일원화하여 코드 중복 제거 및 유지보수성 향상

## [v0.1.0] - 2026-08-15

### 추가 (Added)

- **Cobra 스타일의 커맨드 및 플래그 라우팅 엔진**
  - `Command` 구조체 기반 계층적 CLI 트리 구성
  - Persistent 플래그/훅 (`PersistentPreRun`, `PersistentPostRun`) 지원
  - 플래그 상호 배제(`MarkFlagsMutuallyExclusive`) 및 필수 동반 지정(`MarkFlagsRequiredTogether`) 제약 지원
  - 플래그 자동 환경변수 매핑(`BindEnv`) 및 커스텀 유효성 검사(`SetValidation`) 지원
- **터미널 Rich 마크업 및 UI 컴포넌트**
  - 마크업 기반 터미널 컬러/스타일링 (`[bold]`, `[cyan]`, `[green]` 등 ANSI 변환)
  - 6종의 스피너 스타일 프리셋 (`SpinnerDots`, `SpinnerLine`, `SpinnerCircle`, `SpinnerArrow`, `SpinnerBouncing`, `SpinnerDefault`)
  - 6종의 프로그레스바 테마 프리셋 (`ThemeLine`, `ThemeDoubleLine`, `ThemeBullet`, `ThemeArrow`, `ThemeStar`, 기본 블록) 및 ETA 예측
  - 전각 문자(한글/한자/이모지 등) 폭 계산 유틸(`DisplayWidth`)을 통한 정밀 정렬 `Box`, `Table`
  - 대화형 프롬프트 (`Prompt`, `PasswordPrompt`, `Confirm`, `Select`)
- **설정 관리 및 바인딩 (`config`)**
  - JSON, YAML, TOML, ENV 포맷 자동 감지 및 로드
  - 구조체 태그(`config:"..."`) 기반 자동 매핑
  - 단일 키-값 저장소 (`Store`)
- **경량 로깅 서브패키지 (`logging`)**
  - 런타임 오버헤드가 적은 레벨별 로깅 (DEBUG, INFO, WARN, ERROR, FATAL)
  - Rich 마크업 포맷팅 지원
- **CLI 스캐폴딩 도구 (`cmd/wcli`)**
  - 새 프로젝트 초기화 (`wcli init <module>`)
  - 서브커맨드 코드 템플릿 생성 (`wcli add <command>`)
  - 프로젝트 구성 점검 (`wcli doctor`)
- **개발 워크플로우 도구**
  - `Taskfile.yml`을 통한 빌드, 테스트, 커버리지, 포맷, 린트, 벤치마크 일괄 관리

### 수정 (Fixed)

- **커스텀 도움말 템플릿 플래그 필드 누락 해결**
  - 커스텀 템플릿에서 `{{.Name}}`, `{{.Shorthand}}`, `{{.TypeStr}}`, `{{.Required}}`를 직접 참조할 수 있도록 `flagHelpData` 필드 확장
- **Box/Table 전각 문자 정렬 오류 수정**
  - 전각 문자(한글, 이모지) 포함 시 오른쪽 테두리가 틀어지던 현상을 `DisplayWidth` 적용으로 교정
