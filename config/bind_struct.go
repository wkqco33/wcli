package config

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// durationType time.Duration 타입 비교를 위한 전역 캐시 (setFieldValue에서 반복 생성 방지)
var durationType = reflect.TypeOf(time.Duration(0))

func bindStruct(structVal reflect.Value, data map[string]any, rootData map[string]any, tagName, prefix string, envEnabled bool) error {
	typ := structVal.Type()

	for i := 0; i < structVal.NumField(); i++ {
		field := structVal.Field(i)
		fieldType := typ.Field(i)

		if !field.CanSet() {
			continue
		}

		tag := fieldType.Tag.Get(tagName)
		if tag == "" {
			tag = fieldType.Name
		}

		fullKey := tag
		if prefix != "" {
			fullKey = prefix + "_" + tag
		}

		var rawValue any
		var exists bool

		// 우선순위 체인 (낮음 → 높음):
		//   default 태그  →  rootData 평탄화  →  파일 소스 데이터  →  시스템 환경변수
		// 뒤에 오는 소스가 앞의 값을 덮어씁니다.

		// 1. 파일 소스 데이터에서 조회 (yaml/toml/dotenv 등)
		rawValue, exists = data[strings.ToLower(tag)]

		// 2. 환경변수 소스(WithEnv)가 활성화된 경우에만 시스템 환경변수를 최우선 적용 (파일 데이터를 덮어씀)
		if envEnabled {
			if envVal, envExists := lookupEnvBind(strings.ToUpper(fullKey)); envExists {
				rawValue = envVal
				exists = true
			}
		}

		// 3. 위 두 소스 모두 없을 때 rootData 평탄화 조회
		if !exists {
			rawValue, exists = rootData[strings.ToLower(fullKey)]
		}

		// 4. 여전히 없을 때 언더스코어(_)로 연결된 키를 기반으로 중첩 조회 시도
		if !exists && strings.Contains(fullKey, "_") {
			rawValue, exists = getNestedValByUnderscore(rootData, fullKey)
		}

		// 5. 모든 소스에 없을 때 default 태그 폴백
		if !exists {
			if defaultVal := fieldType.Tag.Get("default"); defaultVal != "" {
				rawValue = defaultVal
				exists = true
			}
		}

		if field.Kind() == reflect.Slice && field.Type().Elem().Kind() == reflect.Struct {
			// 리스트-오브-맵을 구조체 슬라이스로 바인딩
			if !exists {
				field.Set(reflect.MakeSlice(field.Type(), 0, 0))
				continue
			}
			rawMaps, ok := rawValue.([]any)
			if !ok {
				return fmt.Errorf("field %s: expected list of maps, got %T", fieldType.Name, rawValue)
			}
			sliceVal := reflect.MakeSlice(field.Type(), len(rawMaps), len(rawMaps))
			for i, raw := range rawMaps {
				rawMap, ok := raw.(map[string]any)
				if !ok {
					return fmt.Errorf("field %s: slice element %d: expected map, got %T", fieldType.Name, i, raw)
				}
				elem := reflect.New(field.Type().Elem()).Elem()
				if err := bindStruct(elem, rawMap, rootData, tagName, fullKey, envEnabled); err != nil {
					return fmt.Errorf("field %s: slice element %d: %w", fieldType.Name, i, err)
				}
				sliceVal.Index(i).Set(elem)
			}
			field.Set(sliceVal)
			continue
		}

		if field.Kind() == reflect.Struct {
			nestedData, ok := rawValue.(map[string]any)
			if !ok {
				nestedData = make(map[string]any)
			}
			if err := bindStruct(field, nestedData, rootData, tagName, fullKey, envEnabled); err != nil {
				return err
			}
			continue
		}

		if exists {
			if err := setFieldValue(field, rawValue); err != nil {
				return fmt.Errorf("field %s: %w", fieldType.Name, err)
			}
		}
	}

	return nil
}

func getNestedValByUnderscore(data map[string]any, key string) (any, bool) {
	parts := strings.Split(strings.ToLower(key), "_")
	var current any = data
	for _, part := range parts {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		val, exists := m[part]
		if !exists {
			return nil, false
		}
		current = val
	}
	return current, true
}

func setFieldValue(field reflect.Value, value any) error {
	if field.Kind() == reflect.Ptr {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		return setFieldValue(field.Elem(), value)
	}

	valStr := fmt.Sprintf("%v", value)

	switch field.Kind() {
	case reflect.String:
		field.SetString(valStr)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type() == durationType {
			d, err := time.ParseDuration(valStr)
			if err == nil {
				field.SetInt(int64(d))
				return nil
			}
		}
		v, err := strconv.ParseInt(valStr, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(v)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v, err := strconv.ParseUint(valStr, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(v)
	case reflect.Float32, reflect.Float64:
		v, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			return err
		}
		field.SetFloat(v)
	case reflect.Bool:
		v, err := strconv.ParseBool(valStr)
		if err != nil {
			return err
		}
		field.SetBool(v)
	case reflect.Slice:
		var rawItems []string
		switch v := value.(type) {
		case []any:
			for _, item := range v {
				rawItems = append(rawItems, fmt.Sprintf("%v", item))
			}
		case []string:
			rawItems = v
		default:
			parts := strings.Split(valStr, ",")
			for _, part := range parts {
				trimmed := strings.TrimSpace(part)
				if trimmed != "" {
					rawItems = append(rawItems, trimmed)
				}
			}
		}

		sliceVal := reflect.MakeSlice(field.Type(), len(rawItems), len(rawItems))
		for i, item := range rawItems {
			elem := sliceVal.Index(i)
			if err := setFieldValue(elem, item); err != nil {
				return fmt.Errorf("slice element %d: %w", i, err)
			}
		}
		field.Set(sliceVal)
	default:
		return fmt.Errorf("unsupported field type: %v", field.Kind())
	}

	return nil
}

func extractDefaults(target any, tagName string) (map[string]any, error) {
	val := reflect.ValueOf(target)
	for val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return nil, fmt.Errorf("target must be a struct or pointer to a struct")
	}
	return extractStructDefaults(val, tagName), nil
}

func extractStructDefaults(structVal reflect.Value, tagName string) map[string]any {
	data := make(map[string]any)
	typ := structVal.Type()

	for i := 0; i < structVal.NumField(); i++ {
		field := structVal.Field(i)
		fieldType := typ.Field(i)

		tag := fieldType.Tag.Get(tagName)
		if tag == "" {
			tag = fieldType.Name
		}

		if field.Kind() == reflect.Struct {
			data[tag] = extractStructDefaults(field, tagName)
			continue
		}

		if defaultVal := fieldType.Tag.Get("default"); defaultVal != "" {
			data[tag] = defaultVal
		}
	}
	return data
}
