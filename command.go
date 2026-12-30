// Package wcli provides a lightweight, zero-dependency, high-performance CLI command library with rich terminal formatting.
package wcli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/wkqco33/wcli/logging"
	"github.com/wkqco33/wcli/rich"
)

var (
	// ErrCommandNotFound 하위 명령어를 찾을 수 없을 때 반환하는 에러
	ErrCommandNotFound = errors.New("command not found")
	// ErrHelp 도움말 요청 시 반환하는 에러
	ErrHelp = errors.New("help requested")
)

// unknownCommandError 유사 커맨드 제안이 있는 알 수 없는 서브커맨드 입력을 나타냅니다.
// ErrCommandNotFound를 감싸 errors.Is 판별을 지원하며, 제안 문구는 최상위 경계에서 출력합니다.
type unknownCommandError struct {
	input       string
	suggestions []string
}

// Error 유사 커맨드 제안이 있는 명령 미발견 에러 메시지를 반환합니다.
func (e *unknownCommandError) Error() string {
	return fmt.Sprintf("unknown command %q: %v", e.input, ErrCommandNotFound)
}

// Unwrap errors.Is 판별을 위해 ErrCommandNotFound를 반환합니다.
func (e *unknownCommandError) Unwrap() error {
	return ErrCommandNotFound
}

// Context 명령어 실행 시 전달되는 컨텍스트
type Context struct {
	context.Context
	Args   []string
	Logger logging.Logger
}

// Command CLI 명령어를 정의하는 구조체
type Command struct {
	Use          string
	Short        string
	Long         string
	Aliases      []string // 커맨드 이름의 별칭 목록
	Version      string   // 설정 시 --version 플래그 자동 등록
	HelpTemplate string   // 설정 시 기본 도움말 대신 템플릿으로 출력
	GroupName    string   // 부모 도움말에서 이 커맨드를 분류할 그룹 이름

	// Logger 명령어 실행 시 사용할 로거
	Logger logging.Logger

	// 실행 훅: PreRun → Run → PostRun 순서로 호출됨
	PreRun  func(ctx *Context) error
	Run     func(ctx *Context) error
	PostRun func(ctx *Context) error

	// PersistentPreRun/PersistentPostRun은 이 커맨드와 모든 하위 커맨드에서 실행됩니다.
	// 실행 순서: (루트→현재) PersistentPreRun → PreRun → Run → PostRun → (현재→루트) PersistentPostRun
	PersistentPreRun  func(ctx *Context) error
	PersistentPostRun func(ctx *Context) error

	// SilenceErrors true이면 Execute()에서 에러를 자동으로 출력하지 않음
	SilenceErrors bool

	// HelpFunc 커스텀 도움말 함수. 설정 시 기본 도움말 대신 호출됩니다.
	HelpFunc func(cmd *Command, w io.Writer)

	// OutWriter 표준 출력 대상 (nil이면 os.Stdout 사용)
	OutWriter io.Writer
	// ErrWriter 에러 출력 대상 (nil이면 os.Stderr 사용)
	ErrWriter io.Writer

	// 로컬 플래그 (이 커맨드에서만 유효)
	flags *FlagSet
	// Persistent 플래그 (이 커맨드 및 모든 하위 커맨드에서 유효)
	persistentFlags *FlagSet

	commands   []*Command
	commandMap map[string]*Command // 이름/별칭 → 커맨드 (O(1) 라우팅)
	parent     *Command
}

func (c *Command) getLogger() logging.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	if c.parent != nil {
		return c.parent.getLogger()
	}
	return logging.GetLogger()
}

// outWriter OutWriter가 설정되어 있으면 반환, 없으면 부모 체인을 거슬러 탐색, 최종 기본값은 os.Stdout.
// 자식 커맨드 구조체를 변경하지 않고 실행 시점에 효과적인 Writer를 결정합니다.
func (c *Command) outWriter() io.Writer {
	if c.OutWriter != nil {
		return c.OutWriter
	}
	if c.parent != nil {
		return c.parent.outWriter()
	}
	return os.Stdout
}

// errWriter ErrWriter가 설정되어 있으면 반환, 없으면 부모 체인을 거슬러 탐색, 최종 기본값은 os.Stderr.
func (c *Command) errWriter() io.Writer {
	if c.ErrWriter != nil {
		return c.ErrWriter
	}
	if c.parent != nil {
		return c.parent.errWriter()
	}
	return os.Stderr
}

// Name 커맨드 이름을 반환 (Use의 첫 번째 공백 이전 토큰)
func (c *Command) Name() string {
	name := c.Use
	if i := strings.IndexByte(name, ' '); i >= 0 {
		name = name[:i]
	}
	return name
}

// Flags 로컬 플래그 셋을 반환 (초기화 보장)
func (c *Command) Flags() *FlagSet {
	if c.flags == nil {
		c.flags = NewFlagSet()
	}
	return c.flags
}

// PersistentFlags Persistent 플래그 셋을 반환 (초기화 보장).
// 여기에 등록된 플래그는 이 커맨드 및 모든 하위 커맨드에서도 사용할 수 있습니다.
func (c *Command) PersistentFlags() *FlagSet {
	if c.persistentFlags == nil {
		c.persistentFlags = NewFlagSet()
	}
	return c.persistentFlags
}

// FlagsChanged 로컬 플래그 또는 Persistent 플래그 중 해당 이름의 플래그가 설정되었는지 여부를 반환합니다.
func (c *Command) FlagsChanged(name string) bool {
	if c.flags != nil && c.flags.Changed(name) {
		return true
	}
	if c.persistentFlags != nil && c.persistentFlags.Changed(name) {
		return true
	}
	return false
}

// ResetFlags 이 커맨드 및 모든 하위 커맨드의 플래그 상태를 등록 당시의 기본값으로 재설정합니다.
func (c *Command) ResetFlags() {
	if c.flags != nil {
		c.flags.Reset()
	}
	if c.persistentFlags != nil {
		c.persistentFlags.Reset()
	}
	for _, sub := range c.commands {
		sub.ResetFlags()
	}
}

// AddCommand 하위 명령어를 추가
func (c *Command) AddCommand(cmds ...*Command) {
	if c.commandMap == nil {
		c.commandMap = make(map[string]*Command)
	}
	for _, sub := range cmds {
		if sub == c {
			panic("Command can't be a child of itself")
		}
		sub.parent = c
		c.commands = append(c.commands, sub)
		c.commandMap[sub.Name()] = sub
		for _, alias := range sub.Aliases {
			c.commandMap[alias] = sub
		}
	}
}

// Execute 인자를 받아 플래그를 파싱하고 명령어를 실행 (context.Background() 사용)
func (c *Command) Execute(args []string) error {
	return c.ExecuteContext(context.Background(), args)
}

// ExecuteContext 외부 context.Context를 주입하여 명령어를 실행합니다.
// 주입된 컨텍스트는 Context.Context로 전달되어 Run/훅에서 취소·타임아웃·값 전파에 사용할 수 있습니다.
func (c *Command) ExecuteContext(parent context.Context, args []string) error {
	if parent == nil {
		parent = context.Background()
	}
	logger := c.getLogger()
	ctx := &Context{
		Context: parent,
		Args:    args,
		Logger:  logger,
	}
	logger.Log(logging.LevelDebug, "Executing command %q with %d args", c.Name(), len(args))

	err := c.execute(ctx)
	if err != nil {
		if errors.Is(err, ErrHelp) {
			logger.Log(logging.LevelDebug, "Command %q execution interrupted: help requested", c.Name())
			return nil // 도움말 출력 후 정상 종료
		}
		if !c.SilenceErrors {
			c.reportError(err)
		}
	} else {
		logger.Log(logging.LevelDebug, "Command %q executed successfully", c.Name())
	}
	return err
}

// reportError 에러를 ErrWriter에 한 번만 출력합니다.
// 유사 커맨드 제안이 있는 오류라면 제안 문구를 함께 표시합니다.
func (c *Command) reportError(err error) {
	rich.Fprintln(c.errWriter(), "[red][bold]Error:[/bold] %s[/red]", rich.EscapeMarkup(err.Error()))
	var unknownErr *unknownCommandError
	if errors.As(err, &unknownErr) && len(unknownErr.suggestions) > 0 {
		rich.Fprintln(c.errWriter(), "\nDid you mean?\n  %s", rich.EscapeMarkup(strings.Join(unknownErr.suggestions, "\n  ")))
	}
}

func (c *Command) execute(ctx *Context) error {
	logger := ctx.Logger
	// 1. 하위 명령어가 있는지 확인 (O(1) 맵 조회)
	if len(ctx.Args) > 0 {
		if routed, err := c.tryRoute(ctx); routed {
			return err
		}

		// 1-1. commandMap miss + 서브커맨드가 있을 때 퍼지 매칭 제안
		// Run이 정의돼 있으면 토큰을 positional로 실행할 수 있으므로 제안 에러로 막지 않는다.
		input := ctx.Args[0]
		if c.Run == nil && len(c.commands) > 0 && len(input) > 0 && input[0] != '-' {
			if suggestions := suggestCommands(input, c.commandMap); len(suggestions) > 0 {
				return &CommandError{
					CommandName: c.Name(),
					Err: &unknownCommandError{
						input:       input,
						suggestions: suggestions,
					},
				}
			}
		}
	}

	// 2. 플래그 셋을 1회만 빌드하여 버전/도움말 검사 및 파싱에 재사용
	combined := c.buildCombinedFlagSet()

	// 2-1. 서브커맨드 앞에 플래그가 온 경우, 플래그 값을 건너뛰며 서브커맨드 위치를 탐색한다.
	// (예: `root --config X sub` ) 서브커맨드 토큰만 제거하고 앞의 플래그는 유지하여
	// 서브커맨드가 persistent 플래그를 직접 파싱하도록 한다.
	if len(c.commands) > 0 {
		if idx := c.findSubcommandIndex(combined, ctx.Args); idx >= 0 {
			sub := c.commandMap[ctx.Args[idx]]
			logger.Log(logging.LevelDebug, "Routing command from %q to sub-command %q (flags before subcommand)", c.Name(), sub.Name())
			ctx.Args = append(append([]string{}, ctx.Args[:idx]...), ctx.Args[idx+1:]...)
			return sub.execute(ctx)
		}
	}

	// 3. --version 플래그 확인
	if c.Version != "" && c.isVersionRequested(combined, ctx.Args) {
		logger.Log(logging.LevelDebug, "Version flag detected on command %q", c.Name())
		fmt.Fprintln(c.outWriter(), c.Version)
		return ErrHelp
	}

	// 4. -h, --help 플래그 확인 (플래그 값 오탐 방지)
	if c.isHelpRequested(combined, ctx.Args) {
		logger.Log(logging.LevelDebug, "Help flag detected on command %q", c.Name())
		if err := c.help(c.outWriter()); err != nil {
			return err
		}
		return ErrHelp
	}

	// 5. 플래그 파싱 (조상의 persistent + 자신의 persistent + 로컬)
	if combined != nil {
		logger.Log(logging.LevelDebug, "Parsing flags for command %q", c.Name())
		remainingArgs, err := combined.Parse(ctx.Args)
		if err != nil {
			if flagErr, ok := err.(*FlagError); ok {
				flagErr.CommandName = c.Name()
			}
			return err
		}
		if err := combined.Validate(); err != nil {
			if valErr, ok := err.(*ValidationError); ok {
				valErr.CommandName = c.Name()
			}
			return err
		}
		ctx.Args = remainingArgs
	}

	// 6. PersistentPreRun 훅 실행 (루트 → 현재 순서)
	for _, hook := range c.collectPersistentPreRuns() {
		logger.Log(logging.LevelDebug, "Running PersistentPreRun for command %q", c.Name())
		if err := hook(ctx); err != nil {
			return err
		}
	}

	// 7. PreRun 훅 실행
	if c.PreRun != nil {
		logger.Log(logging.LevelDebug, "Running PreRun for command %q", c.Name())
		if err := c.PreRun(ctx); err != nil {
			return err
		}
	}

	// 8. 명령어 실행
	if c.Run != nil {
		logger.Log(logging.LevelDebug, "Running main function for command %q", c.Name())
		if err := c.Run(ctx); err != nil {
			return err
		}
	} else if len(c.commands) > 0 {
		// Run이 없고 하위 명령어가 있는 경우 도움말 출력
		logger.Log(logging.LevelDebug, "No Run defined, showing help for command %q", c.Name())
		if err := c.help(c.outWriter()); err != nil {
			return err
		}
		return ErrHelp
	} else {
		return &CommandError{CommandName: c.Name(), Err: fmt.Errorf("no Run function defined for command: %s", c.Use)}
	}

	// 9. PostRun 훅 실행
	if c.PostRun != nil {
		logger.Log(logging.LevelDebug, "Running PostRun for command %q", c.Name())
		if err := c.PostRun(ctx); err != nil {
			return err
		}
	}

	// 10. PersistentPostRun 훅 실행 (현재 → 루트 순서)
	for _, hook := range c.collectPersistentPostRuns() {
		logger.Log(logging.LevelDebug, "Running PersistentPostRun for command %q", c.Name())
		if err := hook(ctx); err != nil {
			return err
		}
	}

	return nil
}

// tryRoute 첫 번째 인자가 서브커맨드(이름 또는 별칭)면 해당 커맨드로 라우팅하고 true를 반환합니다.
// 라우팅 대상이 없으면 false를 반환합니다. 라우팅 시 ctx.Args에서 서브커맨드 토큰을 제거합니다.
func (c *Command) tryRoute(ctx *Context) (bool, error) {
	if len(ctx.Args) == 0 {
		return false, nil
	}
	if sub, ok := c.commandMap[ctx.Args[0]]; ok {
		ctx.Logger.Log(logging.LevelDebug, "Routing command from %q to sub-command %q", c.Name(), sub.Name())
		// Writer는 자식 구조체를 변경하지 않고 outWriter()/errWriter()의 부모 체인 탐색으로 상속됨
		ctx.Args = ctx.Args[1:]
		return true, sub.execute(ctx)
	}
	return false, nil
}

// ancestors 루트부터 부모까지의 조상 커맨드를 순서대로 반환합니다.
func (c *Command) ancestors() []*Command {
	// 역순으로 수집 후 제자리 뒤집기: O(n) (prepend 방식의 O(n²) 개선)
	var reversed []*Command
	for p := c.parent; p != nil; p = p.parent {
		reversed = append(reversed, p)
	}
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	return reversed
}

// collectPersistentPreRuns 루트 → 현재 순서로 PersistentPreRun 훅을 수집합니다.
func (c *Command) collectPersistentPreRuns() []func(*Context) error {
	var hooks []func(*Context) error
	for _, anc := range c.ancestors() {
		if anc.PersistentPreRun != nil {
			hooks = append(hooks, anc.PersistentPreRun)
		}
	}
	if c.PersistentPreRun != nil {
		hooks = append(hooks, c.PersistentPreRun)
	}
	return hooks
}

// collectPersistentPostRuns 현재 → 루트 순서로 PersistentPostRun 훅을 수집합니다.
func (c *Command) collectPersistentPostRuns() []func(*Context) error {
	var hooks []func(*Context) error
	if c.PersistentPostRun != nil {
		hooks = append(hooks, c.PersistentPostRun)
	}
	ancs := c.ancestors()
	for i := len(ancs) - 1; i >= 0; i-- {
		if ancs[i].PersistentPostRun != nil {
			hooks = append(hooks, ancs[i].PersistentPostRun)
		}
	}
	return hooks
}

// Help 도움말을 os.Stdout(또는 OutWriter)에 출력합니다.
func (c *Command) Help() {
	if err := c.help(c.outWriter()); err != nil {
		c.reportError(err)
	}
}
