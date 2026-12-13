package stringsrunes

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseEnv(content string) (map[string]string, error) {
	result := make(map[string]string)

	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, err := ParseKeyValue(line)
		if err != nil {
			return nil, fmt.Errorf("satır %d: %w", i+1, err)
		}

		value, err = cleanValue(value)
		if err != nil {
			return nil, fmt.Errorf("satır %d: %w", i+1, err)
		}

		result[key] = value
	}

	return result, nil
}

func cleanValue(v string) (string, error) {
	if v == "" {
		return "", nil
	}

	if q := v[0]; q == '"' || q == '\'' {
		end := strings.IndexByte(v[1:], q)
		if end == -1 {
			return "", fmt.Errorf("kapanmamış tırnak: %s", v)
		}
		return v[1 : end+1], nil
	}

	if before, _, found := strings.Cut(v, " #"); found {
		v = before
	}

	return strings.TrimSpace(v), nil
}

func GetString(env map[string]string, key, def string) string {
	if v, ok := env[key]; ok {
		return v
	}
	return def
}

func GetInt(env map[string]string, key string, def int) int {
	n, err := strconv.Atoi(env[key])
	if err != nil {
		return def
	}
	return n
}

func GetBool(env map[string]string, key string, def bool) bool {
	b, err := strconv.ParseBool(env[key])
	if err != nil {
		return def
	}
	return b
}
