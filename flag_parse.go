package wcli

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Parse 인자를 파싱하여 플래그 값을 바인딩하고 남은 인자를 반환
func (f *FlagSet) Parse(args []string) ([]string, error) {
	var remainingArgs []string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		// -- 종결자: 이후 모든 인자는 positional로 처리
		if arg == "--" {
			remainingArgs = append(remainingArgs, args[i+1:]...)
			break
		}

		if strings.HasPrefix(arg, "--") {
			name := arg[2:]
			var inlineVal string
			hasInline := false
			if eqIdx := strings.IndexByte(name, '='); eqIdx >= 0 {
				inlineVal = name[eqIdx+1:]
				name = name[:eqIdx]
				hasInline = true
			}
			flag, ok := f.flags[name]
			if !ok {
				return nil, &FlagError{FlagName: name, Err: fmt.Errorf("unknown flag: --%s", name)}
			}
			var err error
			if hasInline {
				err = f.setFlagValue(flag, inlineVal, arg)
			} else {
				i, err = f.parseValue(i, args, flag)
			}
			if err != nil {
				return nil, err
			}
		} else if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			short := arg[1:]
			// -o=value 형태의 인라인 값
			if eqIdx := strings.IndexByte(short, '='); eqIdx >= 0 {
				name := short[:eqIdx]
				flag, ok := f.shorts[name]
				if !ok {
					return nil, &FlagError{FlagName: name, Err: fmt.Errorf("unknown flag: -%s", name)}
				}
				if err := f.setFlagValue(flag, short[eqIdx+1:], arg); err != nil {
					return nil, err
				}
				continue
			}
			// 등록된 단축키면 단일 처리(다중 문자 단축키 호환), 아니면 결합 단축 플래그(-vh)로 파싱
			var err error
			if flag, ok := f.shorts[short]; ok {
				i, err = f.parseValue(i, args, flag)
			} else {
				i, err = f.parseShortCluster(i, args, short)
			}
			if err != nil {
				return nil, err
			}
		} else {
			remainingArgs = append(remainingArgs, arg)
		}
	}
	return remainingArgs, nil
}

func (f *FlagSet) parseValue(idx int, args []string, flag *Flag) (int, error) {
	if flag.Type == TypeBool {
		*flag.valueBool = true
		flag.wasSet = true
		return idx, nil // 현재 인덱스에서 끝 (값 없음)
	}

	if idx+1 >= len(args) {
		return idx, &FlagError{FlagName: flag.Name, Err: fmt.Errorf("flag '%s' requires a value", args[idx])}
	}

	val := args[idx+1]
	if err := f.setFlagValue(flag, val, args[idx]); err != nil {
		return idx, err
	}
	return idx + 1, nil
}

// parseShortCluster 결합 단축 플래그(-vh, -vofile 등)를 파싱합니다.
// 각 문자를 bool 플래그로 처리하다가 비-bool 플래그를 만나면 나머지 문자열(또는 다음 인자)을 값으로 사용하고 종료합니다.
func (f *FlagSet) parseShortCluster(idx int, args []string, cluster string) (int, error) {
	for k := 0; k < len(cluster); k++ {
		ch := cluster[k : k+1]
		flag, ok := f.shorts[ch]
		if !ok {
			return idx, &FlagError{FlagName: ch, Err: fmt.Errorf("unknown flag: -%s", ch)}
		}
		if flag.Type == TypeBool {
			*flag.valueBool = true
			flag.wasSet = true
			continue
		}
		// 비-bool 플래그: 뒤에 남은 문자가 있으면 값으로(-ofile), 없으면 다음 인자를 값으로(-o file)
		if rest := cluster[k+1:]; rest != "" {
			return idx, f.setFlagValue(flag, rest, "-"+ch)
		}
		if idx+1 >= len(args) {
			return idx, &FlagError{FlagName: flag.Name, Err: fmt.Errorf("flag '-%s' requires a value", ch)}
		}
		return idx + 1, f.setFlagValue(flag, args[idx+1], "-"+ch)
	}
	return idx, nil
}

func (f *FlagSet) setFlagValue(flag *Flag, val string, flagArg string) error {
	switch flag.Type {
	case TypeBool:
		switch strings.ToLower(val) {
		case "true", "1", "yes":
			*flag.valueBool = true
		case "false", "0", "no":
			*flag.valueBool = false
		default:
			return &FlagError{FlagName: flag.Name, Err: fmt.Errorf("invalid boolean value for flag '%s': %s", flagArg, val)}
		}
	case TypeString:
		*flag.valueStr = val
	case TypeInt:
		parsedInt, err := strconv.Atoi(val)
		if err != nil {
			return &FlagError{FlagName: flag.Name, Err: fmt.Errorf("invalid integer value for flag '%s': %s: %w", flagArg, val, err)}
		}
		*flag.valueInt = parsedInt
	case TypeFloat64:
		parsedFloat, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return &FlagError{FlagName: flag.Name, Err: fmt.Errorf("invalid float64 value for flag '%s': %s: %w", flagArg, val, err)}
		}
		*flag.valueFloat64 = parsedFloat
	case TypeDuration:
		parsedDur, err := time.ParseDuration(val)
		if err != nil {
			return &FlagError{FlagName: flag.Name, Err: fmt.Errorf("invalid duration value for flag '%s': %s (example: 30s, 1h30m): %w", flagArg, val, err)}
		}
		*flag.valueDuration = parsedDur
	case TypeStringSlice:
		*flag.valueStringSlice = append(*flag.valueStringSlice, val)
	}
	flag.wasSet = true
	return nil
}
