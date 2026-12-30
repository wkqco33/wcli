package config

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// closeFile file을 닫고, 기존 에러가 없을 때만 Close 에러를 *errp로 승격합니다.
func closeFile(file io.Closer, errp *error) {
	if err := file.Close(); err != nil && *errp == nil {
		*errp = err
	}
}

func saveYAML(path string, data map[string]any) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer closeFile(file, &err)
	return writeYAMLMap(file, data, 0)
}

func writeYAMLMap(file *os.File, data map[string]any, indent int) error {
	spaces := strings.Repeat("  ", indent)
	for k, v := range data {
		if nested, ok := v.(map[string]any); ok {
			if _, err := file.WriteString(spaces + k + ":\n"); err != nil {
				return err
			}
			if err := writeYAMLMap(file, nested, indent+1); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintf(file, "%s%s: %v\n", spaces, k, v); err != nil {
				return err
			}
		}
	}
	return nil
}

func saveTOML(path string, data map[string]any) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer closeFile(file, &err)

	for k, v := range data {
		if _, ok := v.(map[string]any); !ok {
			if _, err := fmt.Fprintf(file, "%s = %v\n", k, v); err != nil {
				return err
			}
		}
	}
	for k, v := range data {
		if section, ok := v.(map[string]any); ok {
			if _, err := fmt.Fprintf(file, "\n[%s]\n", k); err != nil {
				return err
			}
			for sk, sv := range section {
				if _, err := fmt.Fprintf(file, "%s = %v\n", sk, sv); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func saveDotEnv(path string, data map[string]any) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer closeFile(file, &err)

	for k, v := range data {
		if _, err := fmt.Fprintf(file, "%s=%v\n", k, v); err != nil {
			return err
		}
	}
	return nil
}
