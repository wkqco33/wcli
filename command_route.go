package wcli

import "strings"

// findSubcommandIndex args에서 서브커맨드(이름 또는 별칭)의 위치를 찾아 반환합니다.
// 비-bool 플래그의 값으로 소비되는 토큰은 건너뜁니다. 서브커맨드가 없으면 -1을 반환합니다.
// `--` 종결자 이후의 인자는 서브커맨드로 해석하지 않습니다.
func (c *Command) findSubcommandIndex(combined *FlagSet, args []string) int {
	skipNext := false
	for i, arg := range args {
		if skipNext {
			skipNext = false
			continue
		}
		if arg == "--" {
			return -1
		}
		// --version/--help/-h(결합 단축 포함)는 이 커맨드가 처리해야 하는 특수 플래그이므로,
		// 서브커맨드보다 앞에 있으면 라우팅하지 않고 현재 커맨드가 처리하도록 한다.
		if arg == "--version" || isHelpToken(combined, arg) {
			return -1
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			// 플래그는 서브커맨드 앞에 올 수 있다. 인라인 값(--x=y, -o=y)은 다음 토큰을 소비하지 않는다.
			if strings.Contains(arg, "=") {
				continue
			}
			if strings.HasPrefix(arg, "--") {
				name := arg[2:]
				if combined != nil {
					if flag, ok := combined.flags[name]; ok && flag.Type != TypeBool {
						skipNext = true
					}
				}
				continue
			}
			// 다중 문자 단축키/결합 단축 플래그 마지막이 비-bool 이면 다음 토큰이 값
			skipNext = shortArgConsumesNext(combined, arg)
			continue
		}
		if _, ok := c.commandMap[arg]; ok {
			return i
		}
		// 서브커맨드는 플래그 뒤에만 올 수 있다: 첫 비-플래그 positional에서 탐색을 중단
		return -1
	}
	return -1
}

// buildCombinedFlagSet 조상의 persistent 플래그 + 자신의 persistent 플래그 + 로컬 플래그를
// 하나의 FlagSet으로 병합하여 반환합니다. 플래그가 없으면 nil 반환.
func (c *Command) buildCombinedFlagSet() *FlagSet {
	combined := NewFlagSet()
	hasAny := false

	// 조상의 persistent 플래그 (루트 → 부모 순서로 병합)
	for _, anc := range c.ancestors() {
		if anc.persistentFlags != nil {
			combined.merge(anc.persistentFlags)
			hasAny = true
		}
	}
	// 자신의 persistent 플래그
	if c.persistentFlags != nil {
		combined.merge(c.persistentFlags)
		hasAny = true
	}
	// 자신의 로컬 플래그
	if c.flags != nil {
		combined.merge(c.flags)
		hasAny = true
	}

	if !hasAny {
		return nil
	}
	return combined
}

// isVersionRequested args에서 --version 플래그를 감지합니다.
// 비-bool 플래그의 값으로 사용된 경우는 무시합니다.
func (c *Command) isVersionRequested(combined *FlagSet, args []string) bool {
	return c.scanForFlag(combined, args, func(arg string) bool {
		return arg == "--version"
	})
}

// isHelpRequested args에서 -h/--help 플래그를 감지합니다.
// 비-bool 플래그의 값으로 사용된 경우는 무시합니다.
func (c *Command) isHelpRequested(combined *FlagSet, args []string) bool {
	return c.scanForFlag(combined, args, func(arg string) bool {
		return isHelpToken(combined, arg)
	})
}

// isHelpToken arg가 도움말 요청(-h, --help, 또는 h를 포함한 결합 단축 플래그 -vh)인지 확인합니다.
// 다중 문자 단축키로 등록된 토큰이나 비-bool 플래그 뒤에 붙은 값은 도움말로 보지 않습니다.
func isHelpToken(combined *FlagSet, arg string) bool {
	if arg == "-h" || arg == "--help" {
		return true
	}
	if !strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "--") || len(arg) < 3 {
		return false
	}
	cluster := arg[1:]
	if combined != nil {
		if _, ok := combined.shorts[cluster]; ok {
			return false
		}
	}
	for k := 0; k < len(cluster); k++ {
		ch := cluster[k : k+1]
		if combined != nil {
			if flag, ok := combined.shorts[ch]; ok && flag.Type != TypeBool {
				return false // 남은 문자는 이 플래그의 값 (h가 단축키로 등록된 경우 포함)
			}
		}
		if ch == "h" {
			return true
		}
	}
	return false
}

// scanForFlag args를 순회하며 match가 true를 반환하는 인자가 있는지 확인합니다.
// `--` 종결자 이후는 무시하고, 비-bool 플래그의 값으로 소비되는 토큰도 건너뜁니다.
func (c *Command) scanForFlag(combined *FlagSet, args []string, match func(arg string) bool) bool {
	skipNext := false
	for _, arg := range args {
		if skipNext {
			skipNext = false
			continue
		}
		if arg == "--" {
			return false
		}
		if match(arg) {
			return true
		}
		if strings.HasPrefix(arg, "--") && !strings.Contains(arg, "=") {
			name := arg[2:]
			if combined != nil {
				if flag, ok := combined.flags[name]; ok && flag.Type != TypeBool {
					skipNext = true
				}
			}
		} else if strings.HasPrefix(arg, "-") && len(arg) > 1 && !strings.Contains(arg, "=") {
			skipNext = shortArgConsumesNext(combined, arg)
		}
	}
	return false
}

// shortArgConsumesNext `-abc` 형태 단축 인자가 다음 토큰을 값으로 소비하는지 판별합니다.
// 다중 문자 단축키가 정확히 일치하면 그 플래그의 타입을 따르고, 결합 단축 플래그는
// 비-bool 플래그 뒤에 남은 문자가 있을 때만(인라인 값) 다음 토큰을 소비하지 않습니다.
func shortArgConsumesNext(combined *FlagSet, arg string) bool {
	if combined == nil || len(arg) < 2 || arg[0] != '-' || arg[1] == '-' {
		return false
	}
	rest := arg[1:]
	if flag, ok := combined.shorts[rest]; ok {
		return flag.Type != TypeBool
	}
	for k := 0; k < len(rest); k++ {
		flag, ok := combined.shorts[rest[k:k+1]]
		if !ok {
			return false
		}
		if flag.Type != TypeBool {
			return k == len(rest)-1
		}
	}
	return false
}

// inheritedPersistentFlags 조상들의 persistent 플래그 목록을 반환합니다 (help 출력용).
func (c *Command) inheritedPersistentFlags() []*Flag {
	combined := NewFlagSet()
	for _, anc := range c.ancestors() {
		if anc.persistentFlags != nil {
			combined.merge(anc.persistentFlags)
		}
	}
	return combined.All()
}
