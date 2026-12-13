package stringsrunes

import (
	"errors"
	"strconv"
	"strings"
)

func ParseKeyValue(line string) (key, value string, err error) {
	k, v, found := strings.Cut(line, "=")
	if !found {
		return "", "", errors.New("'=' bulunamadı")
	}

	key = strings.TrimSpace(k)
	if key == "" {
		return "", "", errors.New("key boş olamaz")
	}

	return key, strings.TrimSpace(v), nil
}

func ParseQuantity(s string) (int, error) {
	return strconv.Atoi(strings.TrimSpace(s))
}

func ParsePrice(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}

func ParseFlag(s string) (bool, error) {
	return strconv.ParseBool(strings.TrimSpace(s))
}
