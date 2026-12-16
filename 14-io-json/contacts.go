package iojson

import (
	"errors"
	"fmt"
	"io/fs"
)

func SaveContacts(path string, contacts map[string]string) error {
	return SaveJSON(path, contacts)
}

func LoadContacts(path string) (map[string]string, error) {
	contacts := make(map[string]string)

	err := LoadJSON(path, &contacts)
	if errors.Is(err, fs.ErrNotExist) {
		return make(map[string]string), nil
	}
	if err != nil {
		return nil, fmt.Errorf("kişi dosyası okunamadı: %w", err)
	}

	return contacts, nil
}
