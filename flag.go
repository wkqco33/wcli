package wcli

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wkqco33/wcli/config"
)

// FlagType 플래그 값의 타입을 정의
type FlagType int

const (
	TypeString FlagType = iota
	TypeInt
	TypeBool
	TypeFloat64
	TypeDuration
	TypeStringSlice
)

// Flag CLI 명령어의 플래그 정보를 담는 구조체
type Flag struct {
	Name       string
	Shorthand  string
	Category   string
	Usage      string
	Type       FlagType
	DefaultVal string // 기본값 (도움말 출력용)

	// 값 바인딩용 포인터
	valueStr         *string
	valueInt         *int
	valueBool        *bool
	valueFloat64     *float64
	valueDuration    *time.Duration
	valueStringSlice *[]string

	// 기본값 저장 (Reset용)
	defaultStr         string
	defaultInt         int
	defaultBool        bool
	defaultFloat64     float64
	defaultDuration    time.Duration
	defaultStringSlice []string

	required  bool               // MarkRequired로 설정
	validate  func(string) error // SetValidation으로 설정
	wasSet    bool               // Parse 후 실제로 값이 설정됐는지 여부
	envName   string             // BindEnv로 바인딩된 환경변수명
	configKey string             // BindConfig로 바인딩된 구성파일 키
}

// FlagSet 플래그들의 모음과 파싱 로직을 담당
type FlagSet struct {
	flags            map[string]*Flag // Name을 키로
	shorts           map[string]*Flag // Shorthand를 키로
	sorted           []*Flag          // allFlags() 정렬 캐시 (addFlag/merge 호출 시 무효화)
	exclusiveGroups  [][]string       // 상호 배제 플래그 그룹 목록
	requiredTogether [][]string       // 필수 동반 지정 플래그 그룹 목록
	lookupEnv        func(string) (string, bool)
	configGetter     func(string) any
}

// NewFlagSet 새로운 FlagSet을 생성
func NewFlagSet() *FlagSet {
	return &FlagSet{
		flags:  make(map[string]*Flag),
		shorts: make(map[string]*Flag),
	}
}

// SetLookupEnv 환경변수 조회 함수를 주입합니다 (테스트 격리 및 모킹 지원).
// 주입한 함수만 merge()를 통해 전파되며, nil이면 기본값(os.LookupEnv)으로 되돌립니다.
func (f *FlagSet) SetLookupEnv(fn func(string) (string, bool)) {
	f.lookupEnv = fn
}

// SetConfigGetter 설정 값 조회 함수를 주입합니다 (테스트 격리 및 모킹 지원).
// 주입한 함수만 merge()를 통해 전파되며, nil이면 기본값(config.Get)으로 되돌립니다.
func (f *FlagSet) SetConfigGetter(fn func(string) any) {
	f.configGetter = fn
}

func (f *FlagSet) getLookupEnv() func(string) (string, bool) {
	if f.lookupEnv != nil {
		return f.lookupEnv
	}
	return os.LookupEnv
}

func (f *FlagSet) getConfigGetter() func(string) any {
	if f.configGetter != nil {
		return f.configGetter
	}
	return config.Get
}

// addFlag 플래그를 세트에 등록. 같은 이름/단축키가 이미 등록돼 있으면 panic합니다(개발 단계 실수 방지).
func (f *FlagSet) addFlag(flag *Flag) {
	if _, exists := f.flags[flag.Name]; exists {
		panic(fmt.Sprintf("wcli: flag --%s redefined", flag.Name))
	}
	if flag.Shorthand != "" {
		if existing, exists := f.shorts[flag.Shorthand]; exists {
			panic(fmt.Sprintf("wcli: shorthand -%s redefined (flags --%s and --%s)", flag.Shorthand, existing.Name, flag.Name))
		}
	}
	f.flags[flag.Name] = flag
	if flag.Shorthand != "" {
		f.shorts[flag.Shorthand] = flag
	}
	f.sorted = nil // 정렬 캐시 무효화
}

// merge 다른 FlagSet의 모든 플래그를 이 FlagSet에 병합합니다 (충돌 시 other 우선).
func (f *FlagSet) merge(other *FlagSet) {
	if other == nil {
		return
	}
	for _, flag := range other.flags {
		f.flags[flag.Name] = flag
		if flag.Shorthand != "" {
			f.shorts[flag.Shorthand] = flag
		}
	}
	// 그룹 제약(상호 배제/필수 동반)도 함께 병합해야 combined FlagSet의 Validate()에서 검증됨
	f.exclusiveGroups = append(f.exclusiveGroups, other.exclusiveGroups...)
	f.requiredTogether = append(f.requiredTogether, other.requiredTogether...)
	if other.lookupEnv != nil {
		f.lookupEnv = other.lookupEnv
	}
	if other.configGetter != nil {
		f.configGetter = other.configGetter
	}
	f.sorted = nil // 정렬 캐시 무효화
}

// StringVar 문자열 플래그 등록
func (f *FlagSet) StringVar(p *string, name, shorthand, value, usage string) {
	*p = value
	f.addFlag(&Flag{
		Name:       name,
		Shorthand:  shorthand,
		Usage:      usage,
		Type:       TypeString,
		DefaultVal: value,
		defaultStr: value,
		valueStr:   p,
	})
}

// IntVar 정수 플래그 등록
func (f *FlagSet) IntVar(p *int, name, shorthand string, value int, usage string) {
	*p = value
	f.addFlag(&Flag{
		Name:       name,
		Shorthand:  shorthand,
		Usage:      usage,
		Type:       TypeInt,
		DefaultVal: strconv.Itoa(value),
		defaultInt: value,
		valueInt:   p,
	})
}

// BoolVar 불리언 플래그 등록
func (f *FlagSet) BoolVar(p *bool, name, shorthand string, value bool, usage string) {
	*p = value
	f.addFlag(&Flag{
		Name:        name,
		Shorthand:   shorthand,
		Usage:       usage,
		Type:        TypeBool,
		defaultBool: value,
		valueBool:   p,
	})
}

// Float64Var float64 플래그 등록
func (f *FlagSet) Float64Var(p *float64, name, shorthand string, value float64, usage string) {
	*p = value
	f.addFlag(&Flag{
		Name:           name,
		Shorthand:      shorthand,
		Usage:          usage,
		Type:           TypeFloat64,
		DefaultVal:     strconv.FormatFloat(value, 'f', -1, 64),
		defaultFloat64: value,
		valueFloat64:   p,
	})
}

// DurationVar time.Duration 플래그 등록 (예: "30s", "1h30m")
func (f *FlagSet) DurationVar(p *time.Duration, name, shorthand string, value time.Duration, usage string) {
	*p = value
	f.addFlag(&Flag{
		Name:            name,
		Shorthand:       shorthand,
		Usage:           usage,
		Type:            TypeDuration,
		DefaultVal:      value.String(),
		defaultDuration: value,
		valueDuration:   p,
	})
}

// StringSliceVar 문자열 슬라이스 플래그 등록 (--flag val1 --flag val2 형식으로 누적)
func (f *FlagSet) StringSliceVar(p *[]string, name, shorthand string, value []string, usage string) {
	*p = append([]string(nil), value...)
	defaultVal := ""
	if len(value) > 0 {
		defaultVal = "[" + strings.Join(value, ",") + "]"
	}
	f.addFlag(&Flag{
		Name:               name,
		Shorthand:          shorthand,
		Usage:              usage,
		Type:               TypeStringSlice,
		DefaultVal:         defaultVal,
		defaultStringSlice: append([]string(nil), value...),
		valueStringSlice:   p,
	})
}

// reset 플래그의 상태를 초기 등록 당시의 기본값으로 복원합니다.
func (f *Flag) reset() {
	f.wasSet = false
	switch f.Type {
	case TypeString:
		if f.valueStr != nil {
			*f.valueStr = f.defaultStr
		}
	case TypeInt:
		if f.valueInt != nil {
			*f.valueInt = f.defaultInt
		}
	case TypeBool:
		if f.valueBool != nil {
			*f.valueBool = f.defaultBool
		}
	case TypeFloat64:
		if f.valueFloat64 != nil {
			*f.valueFloat64 = f.defaultFloat64
		}
	case TypeDuration:
		if f.valueDuration != nil {
			*f.valueDuration = f.defaultDuration
		}
	case TypeStringSlice:
		if f.valueStringSlice != nil {
			*f.valueStringSlice = append([]string(nil), f.defaultStringSlice...)
		}
	}
}

// Reset 등록된 모든 플래그의 wasSet 상태를 false로 초기화하고 바인딩된 변수 값을 초기 기본값으로 복원합니다.
func (f *FlagSet) Reset() {
	if f == nil {
		return
	}
	for _, flag := range f.flags {
		flag.reset()
	}
}

// allFlags 등록된 모든 플래그의 내부 포인터를 이름 순서로 반환합니다 (내부 상태 변경용).
// 결과는 캐시되며 플래그가 추가될 때만 재정렬됩니다.
func (f *FlagSet) allFlags() []*Flag {
	if f.sorted != nil {
		return f.sorted
	}
	result := make([]*Flag, 0, len(f.flags))
	for _, flag := range f.flags {
		result = append(result, flag)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	f.sorted = result
	return result
}

// All 등록된 모든 플래그를 이름 순서로 반환합니다.
// 호출자가 내부 FlagSet 상태를 변경하지 못하도록 각 플래그의 복사본을 반환합니다.
func (f *FlagSet) All() []*Flag {
	source := f.allFlags()
	result := make([]*Flag, len(source))
	for i, flag := range source {
		cp := *flag
		result[i] = &cp
	}
	return result
}

// Changed 해당 이름의 플래그가 CLI 인자, 환경변수 또는 설정파일 등을 통해 명시적으로 설정되었는지 여부를 반환합니다.
func (f *FlagSet) Changed(name string) bool {
	if flag, ok := f.flags[name]; ok {
		return flag.wasSet
	}
	return false
}
