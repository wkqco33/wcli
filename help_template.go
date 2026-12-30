package wcli

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"text/template"

	"github.com/wkqco33/wcli/rich"
)

// DefaultHelpTemplate wcli의 기본 도움말을 구성하는 텍스트 템플릿
const DefaultHelpTemplate = `{{if .Long}}{{.Long}}{{else}}{{.Short}}{{end}}

{{if .Version}}[bold]Version:[/bold] {{.Version}}
{{end}}
[bold][yellow]Usage:[/yellow][/bold]
  {{.UsageLine}}

{{if .Aliases}}[bold][yellow]Aliases:[/yellow][/bold]
  {{.Name}}, {{join .Aliases ", "}}
{{end}}
{{if .SubCommands}}[bold][yellow]Available Commands:[/yellow][/bold]
{{range .SubCommands}}  [cyan]{{.Name | pad .MaxNameLen}}[/cyan]   {{.Short}}{{if .Aliases}} ({{join .Aliases ", "}}){{end}}
{{end}}
{{end}}
{{if .HasGroupedCmds}}{{range .GroupedCmds}}[bold][yellow]{{.GroupName}}:[/yellow][/bold]
{{range .Commands}}  [cyan]{{.Name | pad .MaxNameLen}}[/cyan]   {{.Short}}{{if .Aliases}} ({{join .Aliases ", "}}){{end}}
{{end}}
{{end}}{{end}}
{{if .HasLocalFlags}}[bold][yellow]Flags:[/yellow][/bold]
{{range .LocalFlags}}  {{.ShortPart}}{{.FlagPart}}{{.RequiredMark}}   {{.Usage}}{{.DefaultPart}}
{{end}}{{range .LocalFlagGroups}}  [bold]{{.GroupName}}:[/bold]
{{range .Flags}}    {{.ShortPart}}{{.FlagPart}}{{.RequiredMark}}   {{.Usage}}{{.DefaultPart}}
{{end}}{{end}}  [green]-h[/green], [green]--help[/green]          print help
{{if .Version}}      [green]--version[/green]       print version
{{end}}
{{if .HasFlagGroupNote}}[bold][yellow]Flag Constraints:[/yellow][/bold]
{{range .FlagGroupNotes}}  [dim]{{.}}[/dim]
{{end}}
{{end}}
{{end}}
{{if .HasGlobalFlags}}[bold][yellow]Global Flags:[/yellow][/bold]
{{range .GlobalFlags}}  {{.ShortPart}}{{.FlagPart}}{{.RequiredMark}}   {{.Usage}}{{.DefaultPart}}
{{end}}{{range .GlobalFlagGroups}}  [bold]{{.GroupName}}:[/bold]
{{range .Flags}}    {{.ShortPart}}{{.FlagPart}}{{.RequiredMark}}   {{.Usage}}{{.DefaultPart}}
{{end}}
{{end}}
{{end}}
{{if .HasSubCommands}}Use "[cyan]{{.CommandPath}} [command] --help[/cyan]" for more information about a command.
{{end}}`

const maxTemplateCacheSize = 1024

// templateCacheStore는 컴파일된 도움말 템플릿을 상한(maxTemplateCacheSize)까지 캐싱합니다.
type templateCacheStore struct {
	mu      sync.RWMutex
	entries map[string]*template.Template
}

var templateCache = &templateCacheStore{
	entries: make(map[string]*template.Template),
}

func (c *templateCacheStore) load(key string) (*template.Template, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	tmpl, ok := c.entries[key]
	return tmpl, ok
}

func (c *templateCacheStore) store(key string, tmpl *template.Template) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= maxTemplateCacheSize {
		// 상한 도달 시 맵 재할당하여 메모리 해제
		c.entries = make(map[string]*template.Template)
	}
	c.entries[key] = tmpl
}

type helpData struct {
	Use              string
	Name             string
	CommandPath      string
	Short            string
	Long             string
	Version          string
	UsageLine        string
	Aliases          []string
	HasSubCommands   bool
	SubCommands      []subCommandHelpData
	HasGroupedCmds   bool
	GroupedCmds      []commandGroupData
	HasLocalFlags    bool
	LocalFlags       []flagHelpData
	LocalFlagGroups  []flagGroupData
	HasGlobalFlags   bool
	GlobalFlags      []flagHelpData
	GlobalFlagGroups []flagGroupData
	HasFlagGroupNote bool
	FlagGroupNotes   []string // ["mutually exclusive: --json, --yaml"]
}

type subCommandHelpData struct {
	Name       string
	Short      string
	Aliases    []string
	MaxNameLen int
}

type commandGroupData struct {
	GroupName  string
	Commands   []subCommandHelpData
	MaxNameLen int
}

type flagHelpData struct {
	Name         string
	Shorthand    string
	TypeStr      string
	Required     bool
	ShortPart    string
	FlagPart     string
	RequiredMark string
	Usage        string
	DefaultPart  string
}

type flagGroupData struct {
	GroupName string
	Flags     []flagHelpData
}

// renderHelpTemplate 주어진 템플릿과 커맨드 데이터를 사용해 도움말을 렌더링하여 w에 씁니다.
func renderHelpTemplate(w io.Writer, tmplStr string, cmd *Command) error {
	tmpl, err := getOrCompileTemplate(tmplStr)
	if err != nil {
		return err
	}

	data := buildHelpData(cmd)
	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}

	// 템플릿 렌더링 결과에 rich 마크업 적용하여 출력
	rich.Fprint(w, "%s", buf.String())
	return nil
}

func getOrCompileTemplate(tmplStr string) (*template.Template, error) {
	if cached, ok := templateCache.load(tmplStr); ok {
		return cached, nil
	}

	funcMap := template.FuncMap{
		"join": func(a []string, sep string) string {
			return strings.Join(a, sep)
		},
		"pad": func(width int, s string) string {
			w := rich.DisplayWidth(s)
			if w >= width {
				return s
			}
			return s + strings.Repeat(" ", width-w)
		},
		"cleanUse": func(use string) string {
			// use 문자열의 첫 공백 이전 토큰만 추출
			if i := strings.IndexByte(use, ' '); i >= 0 {
				return use[:i]
			}
			return use
		},
	}

	tmpl, err := template.New("help").Funcs(funcMap).Parse(tmplStr)
	if err != nil {
		return nil, fmt.Errorf("help template compile error: %w", err)
	}

	templateCache.store(tmplStr, tmpl)
	return tmpl, nil
}

func escapeMarkupBrackets(s string) string {
	// '[' 만 이스케이프: Markup 파서는 inTag=true 상태에서만 ']'를 태그 종료로 인식하므로,
	// '[' 를 이스케이프하면 ']' 는 그냥 텍스트로 출력됨
	return strings.ReplaceAll(s, "[", "\\[")
}

func buildHelpData(cmd *Command) helpData {
	data := helpData{
		Use:            escapeMarkupBrackets(cmd.Use),
		Name:           cmd.Name(),
		CommandPath:    escapeMarkupBrackets(cmd.CommandPath()),
		Short:          cmd.Short,
		Long:           cmd.Long,
		Version:        cmd.Version,
		UsageLine:      escapeMarkupBrackets(cmd.UsageLine()),
		Aliases:        cmd.Aliases,
		HasSubCommands: len(cmd.commands) > 0,
	}

	if data.HasSubCommands {
		// 전체 maxLen 계산 (그룹/비그룹 공통)
		maxLen := 0
		for _, sub := range cmd.commands {
			if n := len(sub.Name()); n > maxLen {
				maxLen = n
			}
		}

		// GroupName 기준으로 분리
		groupOrder := []string{} // 삽입 순서 유지
		groupMap := map[string][]subCommandHelpData{}

		for _, sub := range cmd.commands {
			entry := subCommandHelpData{
				Name:       sub.Name(),
				Short:      sub.Short,
				Aliases:    sub.Aliases,
				MaxNameLen: maxLen,
			}
			if sub.GroupName == "" {
				data.SubCommands = append(data.SubCommands, entry)
			} else {
				if _, exists := groupMap[sub.GroupName]; !exists {
					groupOrder = append(groupOrder, sub.GroupName)
				}
				groupMap[sub.GroupName] = append(groupMap[sub.GroupName], entry)
			}
		}

		if len(groupOrder) > 0 {
			data.HasGroupedCmds = true
			data.GroupedCmds = make([]commandGroupData, len(groupOrder))
			for i, name := range groupOrder {
				data.GroupedCmds[i] = commandGroupData{
					GroupName:  name,
					Commands:   groupMap[name],
					MaxNameLen: maxLen,
				}
			}
		}
	}

	localFlags := cmd.ownFlags()
	data.LocalFlags, data.LocalFlagGroups = buildGroupedFlagHelpData(localFlags)
	data.HasLocalFlags = len(data.LocalFlags) > 0 || len(data.LocalFlagGroups) > 0

	inheritedFlags := cmd.inheritedPersistentFlags()
	data.GlobalFlags, data.GlobalFlagGroups = buildGroupedFlagHelpData(inheritedFlags)
	data.HasGlobalFlags = len(data.GlobalFlags) > 0 || len(data.GlobalFlagGroups) > 0

	// flag group 주석 수집 — 로컬 + persistent 플래그셋의 그룹 목록을 직접 읽음
	// (buildCombinedFlagSet의 merge()는 group 목록을 복사하지 않으므로 직접 접근)
	for _, fs := range []*FlagSet{cmd.flags, cmd.persistentFlags} {
		if fs == nil {
			continue
		}
		for _, group := range fs.exclusiveGroups {
			data.FlagGroupNotes = append(data.FlagGroupNotes,
				"mutually exclusive: --"+strings.Join(group, ", --"))
		}
		for _, group := range fs.requiredTogether {
			data.FlagGroupNotes = append(data.FlagGroupNotes,
				"required together: --"+strings.Join(group, ", --"))
		}
	}
	data.HasFlagGroupNote = len(data.FlagGroupNotes) > 0

	return data
}

func buildGroupedFlagHelpData(flags []*Flag) ([]flagHelpData, []flagGroupData) {
	if len(flags) == 0 {
		return nil, nil
	}

	ungrouped := make([]flagHelpData, 0, len(flags))
	groupOrder := []string{}
	groupMap := map[string][]flagHelpData{}

	for _, f := range flags {
		entry := buildFlagHelpData(f)
		if f.Category == "" {
			ungrouped = append(ungrouped, entry)
			continue
		}
		if _, exists := groupMap[f.Category]; !exists {
			groupOrder = append(groupOrder, f.Category)
		}
		groupMap[f.Category] = append(groupMap[f.Category], entry)
	}

	groups := make([]flagGroupData, 0, len(groupOrder))
	for _, name := range groupOrder {
		groups = append(groups, flagGroupData{
			GroupName: name,
			Flags:     groupMap[name],
		})
	}

	return ungrouped, groups
}

func buildFlagHelpData(f *Flag) flagHelpData {
	typeStr := ""
	switch f.Type {
	case TypeString:
		typeStr = "string"
	case TypeInt:
		typeStr = "int"
	case TypeBool:
		typeStr = ""
	case TypeFloat64:
		typeStr = "float64"
	case TypeDuration:
		typeStr = "duration"
	case TypeStringSlice:
		typeStr = "stringSlice"
	default:
		typeStr = "unknown"
	}

	shortPart := "    "
	if f.Shorthand != "" {
		shortPart = fmt.Sprintf("[green]-%s[/green], ", f.Shorthand)
	}

	flagPart := fmt.Sprintf("[green]--%s[/green]", f.Name)
	if typeStr != "" {
		flagPart += " " + typeStr
	}

	requiredMark := ""
	if f.required {
		requiredMark = " [red]*[/red]"
	}

	defaultPart := ""
	if f.DefaultVal != "" {
		defaultPart = fmt.Sprintf(" (default: %s)", f.DefaultVal)
	}

	return flagHelpData{
		Name:         f.Name,
		Shorthand:    f.Shorthand,
		TypeStr:      typeStr,
		Required:     f.required,
		ShortPart:    shortPart,
		FlagPart:     flagPart,
		RequiredMark: requiredMark,
		Usage:        f.Usage,
		DefaultPart:  defaultPart,
	}
}
