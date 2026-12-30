package wcli

import (
	"fmt"
	"strconv"
	"strings"
)

// MarkRequired 플래그를 필수로 표시합니다. 파싱 후 Validate() 호출 시 확인됩니다.
func (f *FlagSet) MarkRequired(name string) error {
	flag, ok := f.flags[name]
	if !ok {
		return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
	}
	flag.required = true
	return nil
}

// SetValidation 플래그에 검증 함수를 등록합니다.
// fn은 파싱된 값의 문자열 표현을 받아 유효하지 않으면 에러를 반환해야 합니다.
func (f *FlagSet) SetValidation(name string, fn func(string) error) error {
	flag, ok := f.flags[name]
	if !ok {
		return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
	}
	flag.validate = fn
	return nil
}

// SetCategory 플래그 도움말 분류 이름을 설정합니다.
func (f *FlagSet) SetCategory(name, category string) error {
	flag, ok := f.flags[name]
	if !ok {
		return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
	}
	flag.Category = category
	return nil
}

// BindEnv 플래그에 환경변수를 바인딩합니다. 플래그가 지정되지 않았을 때 환경변수에서 읽어옵니다.
func (f *FlagSet) BindEnv(name, envName string) error {
	flag, ok := f.flags[name]
	if !ok {
		return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
	}
	flag.envName = envName
	return nil
}

// BindConfig 플래그에 설정 파일 키를 바인딩합니다. 플래그와 환경변수가 지정되지 않았을 때 설정 파일에서 읽어옵니다.
func (f *FlagSet) BindConfig(name, configKey string) error {
	flag, ok := f.flags[name]
	if !ok {
		return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
	}
	flag.configKey = configKey
	return nil
}

// MarkAllowed 플래그에 허용 가능한 값 목록을 설정합니다.
// 파싱된 값이 목록에 없으면 ValidationError를 반환합니다.
func (f *FlagSet) MarkAllowed(name string, allowed ...string) error {
	flag, ok := f.flags[name]
	if !ok {
		return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, a := range allowed {
		allowedSet[a] = struct{}{}
	}
	flag.validate = func(val string) error {
		if _, ok := allowedSet[val]; !ok {
			return fmt.Errorf("value must be one of: %s", strings.Join(allowed, ", "))
		}
		return nil
	}
	return nil
}

// MarkFlagsMutuallyExclusive 플래그 목록을 상호 배제하도록 지정합니다. 지정된 플래그들 중 하나만 설정되어야 합니다.
// 등록되지 않은 플래그 이름이 포함되면 FlagError를 반환합니다.
func (f *FlagSet) MarkFlagsMutuallyExclusive(names ...string) error {
	if err := f.requireFlags(names); err != nil {
		return err
	}
	f.exclusiveGroups = append(f.exclusiveGroups, names)
	return nil
}

// MarkFlagsRequiredTogether 플래그 목록을 동반 지정하도록 지정합니다. 하나라도 지정되면 모두 지정되어야 합니다.
// 등록되지 않은 플래그 이름이 포함되면 FlagError를 반환합니다.
func (f *FlagSet) MarkFlagsRequiredTogether(names ...string) error {
	if err := f.requireFlags(names); err != nil {
		return err
	}
	f.requiredTogether = append(f.requiredTogether, names)
	return nil
}

// requireFlags 주어진 플래그 이름이 모두 등록돼 있는지 확인합니다.
func (f *FlagSet) requireFlags(names []string) error {
	for _, name := range names {
		if _, ok := f.flags[name]; !ok {
			return &FlagError{FlagName: name, Err: fmt.Errorf("flag '%s' not found", name)}
		}
	}
	return nil
}

// Validate required 플래그 누락 및 검증 함수 실행을 확인합니다.
func (f *FlagSet) Validate() error {
	lookup := f.getLookupEnv()
	configGet := f.getConfigGetter()

	// 1. 환경변수 및 설정파일 바인딩 처리 (우선순위 체인)
	// 이름순으로 정렬된 f.allFlags()를 순회해야 동일한 실행에 대해 에러가 항상 같은 플래그로 결정된다.
	for _, flag := range f.allFlags() {
		if flag.wasSet {
			continue
		}

		// (1) 환경변수 바인딩 검사 및 설정
		if flag.envName != "" {
			if val, exists := lookup(flag.envName); exists {
				if err := f.setBoundFlagValue(flag, val, fmt.Sprintf("env %s", flag.envName)); err != nil {
					return err
				}
				continue // 환경변수가 세팅되면 설정파일보다 우선순위가 높음
			}
		}

		// (2) 설정파일 바인딩 검사 및 설정
		if flag.configKey != "" {
			if val := configGet(flag.configKey); val != nil {
				if err := f.setBoundFlagValue(flag, val, fmt.Sprintf("config %s", flag.configKey)); err != nil {
					return err
				}
			}
		}
	}

	// 2. 상호 배제 검증
	for _, group := range f.exclusiveGroups {
		var setNames []string
		for _, name := range group {
			if flag, ok := f.flags[name]; ok && flag.wasSet {
				setNames = append(setNames, fmt.Sprintf("--%s", name))
			}
		}
		if len(setNames) > 1 {
			return &ValidationError{
				FlagName: group[0],
				Err:      fmt.Errorf("flags %s are mutually exclusive", strings.Join(setNames, " and ")),
			}
		}
	}

	// 3. 필수 동반 지정 검증
	for _, group := range f.requiredTogether {
		var anySet bool
		var allSet = true
		var missing []string
		for _, name := range group {
			if flag, ok := f.flags[name]; ok {
				if flag.wasSet {
					anySet = true
				} else {
					allSet = false
					missing = append(missing, fmt.Sprintf("--%s", name))
				}
			}
		}
		if anySet && !allSet {
			return &ValidationError{
				FlagName: group[0],
				Err: fmt.Errorf("if any of %s are set, all must be set (missing: %s)",
					strings.Join(group, ", "), strings.Join(missing, ", ")),
			}
		}
	}

	// 4. 필수 플래그 누락 및 개별 검증 검사
	// f.flags(map) 대신 이름순으로 정렬된 f.allFlags()를 순회해야 한다: 맵 순회
	// 순서는 실행마다 무작위이므로, 필수 플래그가 둘 이상 동시에 누락된 경우
	// map을 그대로 순회하면 완전히 동일한 커맨드 실행에도 매번 다른 플래그가
	// "누락됨"으로 보고되어 에러 메시지가 비결정적이 된다.
	for _, flag := range f.allFlags() {
		if flag.required && !flag.wasSet {
			return &ValidationError{
				FlagName: flag.Name,
				Err:      fmt.Errorf("required flag '--%s' not set", flag.Name),
			}
		}
		if flag.wasSet && flag.validate != nil {
			val := flag.stringVal()
			if err := flag.validate(val); err != nil {
				return &ValidationError{
					FlagName: flag.Name,
					Err:      err,
				}
			}
		}
	}
	return nil
}

// setBoundFlagValue env/config 등 플래그 외부 소스에서 읽은 값을 플래그에 적용합니다.
// 문자열 슬라이스는 기본값을 유지하지 않고 값 전체를 대체합니다 (CLI 누적 동작과 구분).
func (f *FlagSet) setBoundFlagValue(flag *Flag, val any, flagArg string) error {
	if flag.Type != TypeStringSlice {
		return f.setFlagValue(flag, fmt.Sprintf("%v", val), flagArg)
	}

	flag.wasSet = true
	items := configValueToStringSlice(val)
	*flag.valueStringSlice = append((*flag.valueStringSlice)[:0], items...)
	return nil
}

func configValueToStringSlice(val any) []string {
	switch v := val.(type) {
	case nil:
		return nil
	case []string:
		return append([]string(nil), v...)
	case []any:
		items := make([]string, len(v))
		for i, item := range v {
			items[i] = fmt.Sprintf("%v", item)
		}
		return items
	case string:
		parts := strings.Split(v, ",")
		items := make([]string, 0, len(parts))
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				items = append(items, trimmed)
			}
		}
		return items
	default:
		return []string{fmt.Sprintf("%v", val)}
	}
}

// stringVal 플래그의 현재 값을 문자열로 반환합니다 (검증 콜백용).
func (f *Flag) stringVal() string {
	switch f.Type {
	case TypeString:
		return *f.valueStr
	case TypeInt:
		return strconv.Itoa(*f.valueInt)
	case TypeBool:
		return strconv.FormatBool(*f.valueBool)
	case TypeFloat64:
		return strconv.FormatFloat(*f.valueFloat64, 'f', -1, 64)
	case TypeDuration:
		return f.valueDuration.String()
	case TypeStringSlice:
		return "[" + strings.Join(*f.valueStringSlice, ",") + "]"
	}
	return ""
}
