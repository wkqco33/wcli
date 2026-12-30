package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

var (
	environFunc   = os.Environ
	openFileFunc  = os.Open
	lookupEnvBind = os.LookupEnv
)

// SourceType 설정 소스 유형
type SourceType int

const (
	sourceEnv SourceType = iota
	sourceDotEnv
	sourceJSON
	sourceYAML
	sourceTOML
	sourceINI
	sourceUnsupported
)

type configSource struct {
	stype SourceType
	path  string
}

type configBindLoader struct {
	sources    []configSource
	tagName    string
	prefix     string
	strict     bool
	envEnabled bool
}

// BindOption Load() 함수에 전달하는 옵션 타입
type BindOption func(*configBindLoader)

// WithEnv 시스템 환경변수를 소스로 추가합니다.
func WithEnv() BindOption {
	return func(l *configBindLoader) {
		l.envEnabled = true
		l.sources = append(l.sources, configSource{stype: sourceEnv})
	}
}

// WithDotEnv .env 파일을 소스로 추가합니다.
func WithDotEnv(path string) BindOption {
	return func(l *configBindLoader) {
		l.sources = append(l.sources, configSource{stype: sourceDotEnv, path: path})
	}
}

// WithFiles JSON, YAML, TOML, INI, .env 파일들을 소스로 추가합니다.
// 지원하지 않는 확장자는 Load 시점에 에러로 반환됩니다.
func WithFiles(paths ...string) BindOption {
	return func(l *configBindLoader) {
		for _, path := range paths {
			ext := strings.ToLower(filepath.Ext(path))
			switch ext {
			case ".json":
				l.sources = append(l.sources, configSource{stype: sourceJSON, path: path})
			case ".yaml", ".yml":
				l.sources = append(l.sources, configSource{stype: sourceYAML, path: path})
			case ".toml":
				l.sources = append(l.sources, configSource{stype: sourceTOML, path: path})
			case ".ini", ".cfg", ".conf":
				l.sources = append(l.sources, configSource{stype: sourceINI, path: path})
			case ".env":
				l.sources = append(l.sources, configSource{stype: sourceDotEnv, path: path})
			default:
				l.sources = append(l.sources, configSource{stype: sourceUnsupported, path: path})
			}
		}
	}
}

// WithTag 구조체 태그 이름을 커스텀 지정합니다 (기본값: "wcli").
func WithTag(tag string) BindOption {
	return func(l *configBindLoader) {
		l.tagName = tag
	}
}

// WithPrefix 환경변수 조회 시 사용할 접두사를 설정합니다.
func WithPrefix(prefix string) BindOption {
	return func(l *configBindLoader) {
		l.prefix = prefix
	}
}

// WithStrictParsing YAML/TOML/INI 파서의 엄격 모드를 설정합니다.
func WithStrictParsing(strict bool) BindOption {
	return func(l *configBindLoader) {
		l.strict = strict
	}
}

// Load 설정 소스들로부터 데이터를 로드해 target 구조체에 바인딩합니다.
// 소스는 옵션 순서대로 병합되며, 뒤에 오는 소스가 앞의 값을 덮어씁니다.
//
// 예시:
//
//	var cfg AppConfig
//	err := config.Load(&cfg,
//	    config.WithDotEnv(".env"),
//	    config.WithFiles("config.yaml"),
//	    config.WithEnv(),
//	    config.WithPrefix("APP"),
//	)
func Load(target any, options ...BindOption) error {
	if target == nil {
		return fmt.Errorf("Load: target is nil")
	}
	rv := reflect.ValueOf(target)
	if rv.Kind() != reflect.Ptr {
		return fmt.Errorf("Load: target must be a pointer (got %T)", target)
	}
	if rv.IsNil() {
		return fmt.Errorf("Load: target pointer is nil")
	}
	if rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("Load: target must be a pointer to a struct (got %T)", target)
	}

	loader := &configBindLoader{tagName: "wcli"}
	for _, opt := range options {
		opt(loader)
	}

	merged := make(map[string]any)
	for _, src := range loader.sources {
		data, err := loadBindSource(src, loader.strict)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("failed to load source: %w", err)
		}
		mergeConfigMap(merged, data)
	}

	return bindStruct(rv.Elem(), merged, merged, loader.tagName, loader.prefix, loader.envEnabled)
}

// WriteDefault target 구조체의 `default` 태그 값을 파일로 저장합니다.
// 파일 확장자(.env, .yaml, .toml)로 포맷을 결정합니다.
func WriteDefault(target any, path string) error {
	data, err := extractDefaults(target, "wcli")
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		return saveYAML(path, data)
	case ".toml":
		return saveTOML(path, data)
	case ".env":
		return saveDotEnv(path, data)
	default:
		return fmt.Errorf("unsupported file extension: %s", ext)
	}
}

// --- 내부 로직 ---

func loadBindSource(src configSource, strict bool) (map[string]any, error) {
	var raw map[string]any
	var err error
	switch src.stype {
	case sourceEnv:
		raw, err = loadSystemEnv()
	case sourceDotEnv:
		raw, err = loadDotEnvFile(src.path)
	case sourceJSON:
		content, readErr := os.ReadFile(src.path)
		if readErr != nil {
			return nil, readErr
		}
		if err := json.Unmarshal(content, &raw); err != nil {
			return nil, fmt.Errorf("parse json config error: %w", err)
		}
	case sourceYAML:
		content, readErr := os.ReadFile(src.path)
		if readErr != nil {
			return nil, readErr
		}
		raw, err = parseYAMLContent(string(content), strict)
	case sourceTOML:
		content, readErr := os.ReadFile(src.path)
		if readErr != nil {
			return nil, readErr
		}
		raw, err = parseTOMLContent(string(content), strict)
	case sourceINI:
		content, readErr := os.ReadFile(src.path)
		if readErr != nil {
			return nil, readErr
		}
		raw, err = parseINIContent(string(content), strict)
	case sourceUnsupported:
		return nil, fmt.Errorf("unsupported config file extension %q: %s", filepath.Ext(src.path), src.path)
	default:
		return nil, fmt.Errorf("unsupported source type: %v", src.stype)
	}

	if err != nil {
		return nil, err
	}
	return NormalizeKeys(raw).(map[string]any), nil
}

func loadSystemEnv() (map[string]any, error) {
	data := make(map[string]any)
	for _, env := range environFunc() {
		pair := strings.SplitN(env, "=", 2)
		if len(pair) == 2 {
			data[pair[0]] = pair[1]
		}
	}
	return data, nil
}

func loadDotEnvFile(path string) (map[string]any, error) {
	file, err := openFileFunc(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data := make(map[string]any)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(stripInlineComment(parts[1], '#'))
			val = strings.Trim(val, `"'`)
			data[key] = val
		}
	}
	return data, scanner.Err()
}

func mergeConfigMap(dst, src map[string]any) {
	for k, v := range src {
		if srcMap, ok := v.(map[string]any); ok {
			if dstMap, ok := dst[k].(map[string]any); ok {
				mergeConfigMap(dstMap, srcMap)
				continue
			}
		}
		dst[k] = v
	}
}
