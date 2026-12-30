package config

import "testing"

// internal/testutil은 루트 wcli를 import해 import cycle이 생기므로 raw t.Errorf/t.Fatalf를 유지합니다.

func FuzzLightweightParsers(f *testing.F) {
	f.Add("a: 1\nb:\n  - x\n")
	f.Add("port = 8080\n[db]\nname = \"app\"\n")
	f.Add("key=value\n[sec]\na=1\n")

	f.Fuzz(func(t *testing.T, input string) {
		_, _ = parseYAMLContent(input, false)
		_, _ = parseTOMLContent(input, false)
		_, _ = parseINIContent(input, false)
	})
}
