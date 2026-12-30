# 설정 및 고급 플래그 가이드

[← README로 돌아가기](../README.md)

환경 변수, 설정 파일, 플래그 제약 조건과 같은 고급 설정 기능을 정리한 문서입니다.

## 플래그 확장 조건 및 검증

플래그 관계 제약 조건 및 환경 변수 자동 주입 기능을 내장하고 있습니다.

### 환경 변수 자동 매핑 (BindEnv)

특정 플래그가 지정되지 않은 경우, 대체해서 값을 읽어올 환경 변수를 지정합니다.

```go
cmd.Flags().StringVar(&token, "token", "t", "", "인증 토큰")
_ = cmd.Flags().BindEnv("token", "API_TOKEN")
```

### 상호 배제 조건 지정 (Mutually Exclusive)

지정된 옵션 그룹 중 하나만 전달되어야 하는 조건을 검증합니다.

```go
cmd.Flags().BoolVar(&jsonOut, "json", "j", false, "JSON 출력")
cmd.Flags().BoolVar(&yamlOut, "yaml", "y", false, "YAML 출력")
cmd.Flags().MarkFlagsMutuallyExclusive("json", "yaml")
```

도움말에 제약 조건이 자동으로 표시됩니다:

```
Flag Constraints:
  mutually exclusive: --json, --yaml
```

### 필수 동반 조건 지정 (Required Together)

하나라도 설정되면 그룹 내 모든 플래그가 함께 설정되어야 하는 조건입니다.

```go
cmd.Flags().StringVar(&user, "user", "u", "", "계정")
cmd.Flags().StringVar(&pass, "password", "p", "", "비밀번호")
cmd.Flags().MarkFlagsRequiredTogether("user", "password")
```

### 설정 파일 매핑 (BindConfig)

외부 구성 파일의 값을 플래그에 매핑합니다. 우선순위:
`입력된 플래그 > 바인딩된 환경변수 > 설정 파일 매핑값 > 기본값`

외부 의존성 없이 표준 라이브러리만으로 JSON, INI, YAML, TOML, .env를 파싱합니다.

**지원 포맷:** `json`, `ini`, `yaml`/`yml`, `toml`, `env`

> **파서 한계 (의도된 단순화):** YAML/TOML/INI 파서는 표준 라이브러리만으로 구현된 경량 파서입니다.
> 복잡한 문법은 지원하지 않으니 단순한 키-값 + 중첩 구조 위주로 사용하세요. JSON은 표준 `encoding/json`을 사용하므로 제약이 없습니다.
>
> - **지원:** JSON 배열, YAML 리스트(`- item`) / 리스트-오브-맵(`- key: value`) / 인라인 배열(`[a, b]`), TOML 배열
> - **주석:** YAML/TOML/.env는 공백 뒤 `#`, INI는 공백 뒤 `;`로 시작하는 인라인 주석을 제거합니다(따옴표 안이나 단어 내부의 `#`은 보존). YAML 문서 표식(`---`, `...`)은 strict 모드에서도 건너뜁니다.
> - **구조체 슬라이스 바인딩:** YAML 리스트-오브-맵은 `[]Struct` 필드로 바인딩할 수 있습니다.
> - **INI/.env 배열형 입력:** 네이티브 배열 문법은 없지만 `a,b,c` 같은 comma-separated 문자열은 `GetStringSlice` / 슬라이스 바인딩에서 사용할 수 있습니다.
> - **미지원:** 멀티라인 값, YAML 앵커/별칭, TOML 인라인 테이블, 값 안의 구분자(예: 따옴표로 감싼 `:`나 `=`), 리스트-오브-맵 아이템 내부의 중첩 맵
> - YAML 들여쓰기는 **공백만** 지원하며 탭은 인식하지 않습니다.
> - 모든 스칼라 값은 **문자열**로 로드됩니다(타입 변환은 플래그 바인딩 시점에 수행).
>
> 엄격한 검증이 필요하면 strict 모드를 활성화해 지원하지 않는 구문을 즉시 에러(줄 번호 포함)로 처리할 수 있습니다.

```go
import "github.com/wkqco33/wcli/config"

config.SetConfigFile("config.yaml")
config.SetStrictParsing(true) // YAML/TOML/INI 구문 엄격 검증
if err := config.ReadInConfig(); err != nil {
    os.Exit(1)
}

var dbHost string
cmd.Flags().StringVar(&dbHost, "host", "H", "localhost", "데이터베이스 호스트")
_ = cmd.Flags().BindEnv("host", "DB_HOST")
_ = cmd.Flags().BindConfig("host", "database.host")  // 점 표기법으로 중첩 키 접근
```

또는 직접 값 조회 (타입 안전한 Get 헬퍼 포함):

```go
config.SetConfigFile("config.json")
_ = config.ReadInConfig()

// 1. 일반 점 표기법 조회
host := config.Get("database.host")

// 2. 타입 안전한 헬퍼 (자동 타입 캐스팅 지원)
port := config.GetInt("database.port")
debug := config.GetBool("app.debug")
ips := config.GetStringSlice("database.allowed_ips")
timeout := config.GetDuration("app.timeout") // time.Duration 반환

config.Set("app.debug", true)        // 런타임에 값 설정
config.SetDefault("app.port", 8080)  // 키가 없을 때만 설정
```

### 설정 파일 자동 탐색 (AutoDiscoverConfig)

앱 이름 기반으로 표준 경로를 순서대로 탐색해 첫 번째로 발견된 설정 파일을 로드합니다.

탐색 순서:

1. `extraPaths` (직접 지정 경로)
2. `./config.{yaml,yml,toml,ini,json,env}`
3. `~/.{appName}.{yaml,...}`
4. `/etc/{appName}/config.{yaml,...}`

```go
// 설정 파일을 자동 탐색하여 로드
if err := config.AutoDiscoverConfig("myapp"); err != nil {
    // 파일이 없으면 에러
}

// 추가 탐색 경로 지정
if err := config.AutoDiscoverConfig("myapp", "/opt/myapp/config.yaml"); err != nil {
    os.Exit(1)
}
```

### 환경변수 글로벌 연동 및 리로드 (Env & Reload)

- **환경변수 글로벌 연동 (`AutomaticEnv`)**: 활성화 시 `config.Get`을 통한 설정 조회 시 환경변수(예: `DATABASE_PORT`)가 존재하면 파일 내 설정 값보다 환경변수 값을 최우선으로 연동하여 반환합니다. 대소문자는 구분하지 않습니다.
- **설정 리로드 (`ReloadConfig`)**: 서버나 장기 실행 CLI 프로세스 등에서 설정 파일이 동적으로 변경되었을 때 메모리에 이미 로드된 설정을 디스크에서 다시 로드합니다.

```go
// 글로벌 환경변수 최우선 연동 활성화
config.AutomaticEnv()
config.SetEnvPrefix("APP") // 환경변수 접두사 설정 (APP_DATABASE_PORT 형태 연동)

// 디스크에서 설정 실시간 리로드
if err := config.ReloadConfig(); err != nil {
    log.Printf("설정 리로드 실패: %v", err)
}
```

#### 설정 파일 변경 감시 (`WatchConfig`)

`WatchConfig`는 설정 파일의 modtime을 폴링으로 감시하고, 변경이 감지되면 리로드 결과를 `OnConfigChange func(err error)` 콜백으로 전달합니다.
파일이 쓰기 중이거나 문법 오류로 리로드에 실패하면 콜백이 비-nil 에러를 받고 기존 설정은 그대로 유지됩니다.
콜백에서 에러를 확인하지 않으면 실패가 조용히 묻히므로 반드시 처리하세요.

```go
if err := config.WatchConfig(2*time.Second, func(err error) {
    if err != nil {
        log.Printf("설정 리로드 실패(기존 설정 유지): %v", err)
        return
    }
    log.Println("설정이 리로드되었습니다")
}); err != nil {
    os.Exit(1)
}
defer config.StopWatching()
```

### 구조체 바인딩 (Load)

설정 파일, `.env`, 환경변수 값을 구조체에 직접 바인딩합니다.

```go
import "github.com/wkqco33/wcli/config"

type AppConfig struct {
    Host    string   `wcli:"HOST" default:"localhost"`
    Port    int      `wcli:"PORT" default:"8080"`
    Debug   bool     `wcli:"DEBUG"`
    IPs     []string `wcli:"IPS"` // 슬라이스 바인딩 지원 ([]string, []int 등)
    DB struct {
        User string `wcli:"USER"`
        Pass string `wcli:"PASS"`
    } `wcli:"DATABASE"`
}

var cfg AppConfig
err := config.Load(&cfg,
    config.WithDotEnv(".env"),          // .env 파일
    config.WithFiles("config.json", "config.yaml"), // JSON/YAML/TOML/INI(.cfg/.conf)/.env 파일 (확장자로 형식 판별, 지원하지 않는 확장자는 에러)
    config.WithStrictParsing(true),     // YAML/TOML/INI 구문 엄격 검증
    config.WithEnv(),                   // 시스템 환경변수 (최우선)
    config.WithPrefix("APP"),           // 환경변수 접두사
)
```

소스 순서대로 병합되며, 뒤에 오는 소스가 앞의 값을 덮어씁니다.

기본값을 파일로 내보낼 수 있습니다:

```go
config.WriteDefault(&cfg, "config.yaml")   // YAML로 저장
config.WriteDefault(&cfg, "config.toml")   // TOML로 저장
config.WriteDefault(&cfg, ".env")          // .env로 저장
```

### 인스턴스 기반 Store (전역 상태 분리)

전역 `config` 상태 대신 독립 인스턴스를 사용하려면 `config.NewStore()`를 사용하세요.
감시자 상태도 Store별로 관리되므로 `store.WatchConfig` / `store.StopWatching`을 사용하면 여러 Store를 독립적으로 감시할 수 있습니다.

```go
store := config.NewStore()
store.SetConfigFile("config.yaml")
store.SetStrictParsing(true)
_ = store.ReadInConfig()

host := store.GetString("app.host")

_ = store.WatchConfig(2*time.Second, func(err error) {
    if err != nil {
        log.Printf("설정 리로드 실패: %v", err)
    }
})
defer store.StopWatching()
```

### 설정 에러 처리

설정 로드 실패는 작업(`Op`), 파일 경로(`Path`), 형식(`Type`) 컨텍스트를 가진 `*config.Error`로 래핑됩니다.
`errors.Is`로 `config.ErrParse`(파싱 실패)와 `config.ErrUnsupportedType`(지원하지 않는 형식/확장자)을 구분할 수 있고, `errors.As`로 상세 컨텍스트를 꺼낼 수 있습니다.

```go
if err := store.ReadInConfig(); err != nil {
    switch {
    case errors.Is(err, config.ErrParse):
        log.Printf("설정 파싱 실패: %v", err)
    case errors.Is(err, config.ErrUnsupportedType):
        log.Printf("지원하지 않는 설정 형식: %v", err)
    default:
        log.Printf("설정 로드 실패: %v", err)
    }
}
```
