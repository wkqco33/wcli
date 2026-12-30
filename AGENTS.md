# AGENTS.md

`wcli` repository-specific rules. Written in English per the global agent-doc rule.

Global rules apply by default (evidence/reporting, irreversible actions, secrets, context hygiene, file size, language, delegation); this file only records what is specific to `wcli` and must not contradict them.

## 1. Core philosophy

- **Data-centric, low-abstraction design**: prefer explicit structs (schemas) and pure-function I/O pipelines over interface/abstraction layers. Keep pure logic separate from I/O.
- **Performance first**: avoid unnecessary allocations (target `0 allocs/op` on hot paths).
- **Zero dependency**: no third-party libraries (testify, cobra, viper, ...). Go standard library only; keep `go.mod` require-free.
- **Strict TDD**: every feature and every bug fix follows Red (failing test) → Green (minimal implementation) → Refactor.
- **Docs language**: `README.md`, `CHANGELOG.md`, `docs/*.md`, example output in Korean.

## 2. Package layout

```
wcli/
├── command.go, command_route.go, command_suggest.go  # command tree, subcommand routing, help detection, suggestions
├── flag.go, flag_parse.go, flag_validate.go          # flag model/registration, parsing, validation & constraints
├── error.go, help.go, help_template.go, completion.go # typed errors, help rendering, shell completion
├── config/                        # config loader (JSON, YAML, TOML, INI, ENV)
│   ├── config.go                  # package-level wrapper & format registry
│   ├── store.go                   # isolated instance-based Store (NewStore, SetLookupEnv)
│   ├── bind.go                    # struct binding entry (Load, With* options, source loading, WriteDefault)
│   ├── bind_struct.go             # reflection binding & default extraction
│   ├── bind_save.go               # YAML/TOML/.env writers
│   ├── parse.go                   # scalar/array, comment & nested-map helpers
│   ├── parse_yaml.go              # YAML parser
│   ├── parse_formats.go           # INI / TOML / .env parsers
│   └── watch.go                   # WatchConfig polling watcher
├── logging/                       # lightweight console logging & markup
├── rich/                          # terminal styling, width, prompt, table, box, spinner, progress
├── internal/testutil/             # TDD harness & assertion helpers
├── cmd/wcli/                      # `wcli` CLI scaffolding tool (init, add, doctor)
├── docs/                          # command / config / rich / tooling guides (Korean)
├── examples/                      # runnable demos (config, features, logging_error, rich_demo)
└── Taskfile.yml                   # build, test, lint, benchmark automation
```

Module: `github.com/wkqco33/wcli` (Go 1.26+, stdlib only).

## 3. TDD conventions

### (1) Assertions

Use `internal/testutil` instead of a third-party assertion library.

- `testutil.ExecuteCommand(cmd, args...)` — run a command and capture `stdout`, `stderr`, `err`
- `testutil.AssertEqual` / `AssertEqualf` / `AssertNotEqual`
- `testutil.AssertContains` / `AssertNotContains`
- `testutil.AssertNoError` / `AssertNoErrorf` / `AssertError` / `AssertErrorf`
- `testutil.AssertErrorIs` / `AssertErrorAs`
- `testutil.AssertTrue` / `AssertTruef` / `AssertFalse`
- `testutil.AssertLen` / `AssertPanics` / `AssertNotPanics`
- `testutil.SetEnv(t, key, val)` — registers cleanup automatically

Test case `name` strings stay Korean (they are literal output strings).

### (2) Isolation instead of globals

Never mutate package-level state (`os.Setenv`, the global `config`) in tests. Injected alternatives:

- `FlagSet.SetLookupEnv`, `FlagSet.SetConfigGetter`
- `config.NewStore()` and `Store.SetLookupEnv`
- `testutil.SetEnv`

### (3) Table-driven tests

```go
func TestFeature_TableDriven(t *testing.T) {
    t.Parallel()

    tests := []struct {
        name       string
        args       []string
        wantStdout string
        wantErr    bool
    }{
        {
            name:       "성공 케이스",
            args:       []string{"--name", "Alice"},
            wantStdout: "Hello, Alice!",
            wantErr:    false,
        },
        {
            name:    "에러 케이스",
            args:    []string{},
            wantErr: true,
        },
    }

    for _, tt := range tests {
        tt := tt
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()

            cmd := newTestCommand()
            stdout, _, err := testutil.ExecuteCommand(cmd, tt.args...)

            if tt.wantErr {
                testutil.AssertError(t, err)
            } else {
                testutil.AssertNoError(t, err)
                testutil.AssertContains(t, stdout, tt.wantStdout)
            }
        })
    }
}
```

### (4) Error types

`error.go` defines `FlagError`, `ValidationError`, `CommandError`, `ConfigError`. Verify with `errors.Is` / `errors.As` (`testutil.AssertErrorIs` / `AssertErrorAs`), and wrap errors with context.

## 4. Repository gates

`Taskfile.yml` is the canonical gate definition:

```bash
task check          # fmt-check + vet + lint (staticcheck/golangci-lint) + test   → required
task test:fast      # go test -count=1 ./...                    (alias: task tf) → fast TDD feedback
task test:parallel  # go test -race -parallel=8 -count=1 ./...  (alias: task tp) → required
task bench          # go test -bench=. -benchmem ./...          (perf-sensitive changes only)
```

`task bench` runs only when the change touches parsing, allocation, or rendering hot paths. When a helper gate tool is used, it must reproduce the same command and flags (e.g. `-race -parallel=8 -count=1`).

## 5. Release conventions

- SemVer `vMAJOR.MINOR.PATCH`; release summary and date go into `CHANGELOG.md` `[Unreleased]` → version section.
- Always an annotated tag (`git tag -a`), never a lightweight tag.

```bash
git commit -am "chore(release): v0.2.0 릴리스"
git tag -a v0.2.0 -m "Release v0.2.0: TDD 개발 체계 개선 및 테스트 하네스 구축"
```

## 6. Completion checklist

- [ ] Failing test written first (Red → Green → Refactor)
- [ ] Assertions use `internal/testutil`; every test calls `t.Parallel()` and touches no global state
- [ ] `task check` and `task test:parallel` pass
- [ ] No new external dependencies in `go.mod`
- [ ] `CHANGELOG.md` `[Unreleased]` updated in Korean
- [ ] New files split by responsibility before ~400–500 lines (global rule)
- [ ] Release uses `git tag -a` and happens only on explicit user request (global rule)
