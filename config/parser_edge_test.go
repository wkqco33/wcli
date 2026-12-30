package config_test

import (
	"reflect"
	"testing"

	"github.com/wkqco33/wcli/config"
	"github.com/wkqco33/wcli/internal/testutil"
)

// readFromContent 가상 파일 내용으로 Store를 구성합니다 (전역 상태 미사용).
func readFromContent(path, content string, strict bool) *config.Store {
	s := config.NewStore()
	s.SetConfigFile(path)
	s.SetStrictParsing(strict)
	s.SetReadFileFunc(func(string) ([]byte, error) {
		return []byte(content), nil
	})
	return s
}

// TestINISingleQuoteValueDoesNotPanic 값이 단일 따옴표(")뿐일 때 INI 파서가 패닉하지 않아야 합니다.
func TestINISingleQuoteValueDoesNotPanic(t *testing.T) {
	t.Parallel()
	s := readFromContent("config.ini", "name = \"\n", false)

	var err error
	testutil.AssertNotPanics(t, func() {
		err = s.ReadInConfig()
	}, "단일 따옴표 INI 값에서 패닉이 발생하면 안 됨")
	testutil.AssertNoError(t, err)
	testutil.AssertEqual(t, s.GetString("name"), `"`)
}

// TestInlineCommentsAreStripped 지원 포맷의 인라인 주석을 제거하되 따옴표/단어 내부 #은 보존합니다.
func TestInlineCommentsAreStripped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		content string
		want    map[string]any
	}{
		{
			name:    "yaml 키와 값의 주석 제거 및 따옴표 보존",
			path:    "config.yaml",
			content: "port: 8080 # 주석\nurl: \"http://a#b\" # 주석\nlang: C#\n",
			want: map[string]any{
				"port": "8080",
				"url":  "http://a#b",
				"lang": "C#",
			},
		},
		{
			name:    "yaml 리스트 항목 값의 주석 제거",
			path:    "config.yaml",
			content: "servers:\n  - name: alpha # 주석\n    host: localhost\nnames:\n  - foo # 주석\n  - bar\n",
			want: map[string]any{
				"servers": []any{map[string]any{"name": "alpha", "host": "localhost"}},
				"names":   []any{"foo", "bar"},
			},
		},
		{
			name:    "toml 섹션 헤더와 값의 주석 제거",
			path:    "config.toml",
			content: "[db] # 섹션 주석\nport = 8080 # 값 주석\nurl = \"http://a#b\" # 주석\nlang = C#\n",
			want: map[string]any{
				"db.port": "8080",
				"db.url":  "http://a#b",
				"db.lang": "C#",
			},
		},
		{
			name:    "ini 값의 주석 제거 및 따옴표 보존",
			path:    "config.ini",
			content: "port = 8080 ; 값 주석\ntitle = \"a ; b\" ; 주석\nurl = \"http://a#b\"\n",
			want: map[string]any{
				"port":  "8080",
				"title": "a ; b",
				"url":   "http://a#b",
			},
		},
		{
			name:    "env 값의 주석 제거 및 따옴표 보존",
			path:    "config.env",
			content: "PORT=8080 # 값 주석\nURL=\"http://a#b\" # 주석\n",
			want: map[string]any{
				"port": "8080",
				"url":  "http://a#b",
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := readFromContent(tt.path, tt.content, false)
			testutil.AssertNoError(t, s.ReadInConfig())
			for key, want := range tt.want {
				if !reflect.DeepEqual(s.Get(key), want) {
					t.Errorf("%s 값 불일치: got=%v want=%v", key, s.Get(key), want)
				}
			}
		})
	}
}

// TestYAMLListScalarWithColonIsNotMap 콜론 뒤 공백이 없는 리스트 스칼라(`- http://host:3000`)는 맵이 아니어야 합니다.
func TestYAMLListScalarWithColonIsNotMap(t *testing.T) {
	t.Parallel()
	content := "endpoints:\n  - http://localhost:3000\n  - http://localhost:4000\nservers:\n  - name: alpha\n    host: localhost\n"
	s := readFromContent("config.yaml", content, false)
	testutil.AssertNoError(t, s.ReadInConfig())

	endpoints, ok := s.Get("endpoints").([]any)
	testutil.AssertTrue(t, ok, "endpoints는 []any여야 함")
	testutil.AssertEqual(t, len(endpoints), 2)
	testutil.AssertEqual(t, endpoints[0], "http://localhost:3000")
	testutil.AssertEqual(t, endpoints[1], "http://localhost:4000")

	servers, ok := s.Get("servers").([]any)
	testutil.AssertTrue(t, ok, "servers는 []any여야 함")
	first, ok := servers[0].(map[string]any)
	testutil.AssertTrue(t, ok, "servers[0]은 map이어야 함")
	testutil.AssertEqual(t, first["name"], "alpha")
	testutil.AssertEqual(t, first["host"], "localhost")
}

// TestTOMLSectionAndDottedKeys 섹션 내부 공백을 허용하고 점 표기법 키를 중첩 맵으로 저장해야 합니다.
func TestTOMLSectionAndDottedKeys(t *testing.T) {
	t.Parallel()
	content := "database.host = \"primary\"\n[ db ]\nhost = \"localhost\"\n\n[app]\nlog.level = \"debug\"\n"
	s := readFromContent("config.toml", content, false)
	testutil.AssertNoError(t, s.ReadInConfig())

	testutil.AssertEqual(t, s.GetString("database.host"), "primary")
	testutil.AssertEqual(t, s.GetString("db.host"), "localhost")
	testutil.AssertEqual(t, s.GetString("app.log.level"), "debug")
}

// TestTOMLArrayOfTablesRejectedInStrictMode strict 모드에서 [[...]] 배열 테이블을 명확한 에러로 거부해야 합니다.
func TestTOMLArrayOfTablesRejectedInStrictMode(t *testing.T) {
	t.Parallel()
	s := readFromContent("config.toml", "[[products]]\nname = \"x\"\n", true)
	err := s.ReadInConfig()
	testutil.AssertError(t, err)
	testutil.AssertContains(t, err.Error(), "line 1")
	testutil.AssertContains(t, err.Error(), "array of tables")
}

// TestYAMLStrictSkipsDocumentMarkers strict 모드에서도 YAML 문서 시작/종료 표식(---, ...)은 건너뛰어야 합니다.
func TestYAMLStrictSkipsDocumentMarkers(t *testing.T) {
	t.Parallel()
	content := "---\napp:\n  name: demo\n...\n"
	s := readFromContent("config.yaml", content, true)
	testutil.AssertNoError(t, s.ReadInConfig())
	testutil.AssertEqual(t, s.GetString("app.name"), "demo")
}

// TestInlineCommentEdgeCases 값이 주석 문자로 시작하거나 단어 중간에 아포스트로피가 있어도 값이 유실되지 않아야 합니다.
func TestInlineCommentEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		content string
		key     string
		want    string
	}{
		{
			name:    "env 값이 #으로 시작",
			path:    ".env",
			content: "COLOR=#ff0000\n",
			key:     "color",
			want:    "#ff0000",
		},
		{
			name:    "ini 값이 ;으로 시작",
			path:    "config.ini",
			content: "pattern=;foo\n",
			key:     "pattern",
			want:    ";foo",
		},
		{
			name:    "ini 따옴표 안의 ; 보존",
			path:    "config.ini",
			content: "url = \"a ; b\" ; 주석\n",
			key:     "url",
			want:    "a ; b",
		},
		{
			name:    "yaml 단어 중간 아포스트로피 뒤 주석 제거",
			path:    "config.yaml",
			content: "owner: Bob's app # 주석\n",
			key:     "owner",
			want:    "Bob's app",
		},
		{
			name:    "toml 따옴표 안의 # 보존",
			path:    "config.toml",
			content: "url = \"a # b\" # 주석\n",
			key:     "url",
			want:    "a # b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := readFromContent(tt.path, tt.content, false)
			testutil.AssertNoError(t, s.ReadInConfig())
			testutil.AssertEqual(t, s.GetString(tt.key), tt.want)
		})
	}
}

// TestINISectionHeaderInlineComment INI 섹션 헤더 뒤 인라인 주석이 있어도 섹션이 유지되어야 합니다.
func TestINISectionHeaderInlineComment(t *testing.T) {
	t.Parallel()
	s := readFromContent("config.ini", "[ database ] ; 주석\nhost = localhost\n", false)

	testutil.AssertNoError(t, s.ReadInConfig())
	testutil.AssertEqual(t, s.GetString("database.host"), "localhost")
}

// TestInlineArrayQuotedCommentChar 인라인 배열 안의 따옴표 값에 주석 문자가 있어도 보존되어야 합니다.
func TestInlineArrayQuotedCommentChar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		content string
		key     string
	}{
		{name: "yaml 인라인 배열", path: "config.yaml", content: "tags: [1, \"a # b\"]\n", key: "tags"},
		{name: "toml 인라인 배열", path: "config.toml", content: "arr = [1, \"a # b\"]\n", key: "arr"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := readFromContent(tt.path, tt.content, false)
			testutil.AssertNoError(t, s.ReadInConfig())
			got := s.GetStringSlice(tt.key)
			testutil.AssertLen(t, got, 2)
			testutil.AssertEqual(t, got[0], "1")
			testutil.AssertEqual(t, got[1], "a # b")
		})
	}
}
