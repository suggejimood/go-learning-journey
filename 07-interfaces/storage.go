package iface

import (
	"errors"
	"slices"
)

var ErrNotFound = errors.New("kayıt bulunamadı")

type Saver interface {
	Save(key string, data []byte) error
}

type Loader interface {
	Load(key string) ([]byte, error)
}

type Storage interface {
	Saver
	Loader
}

type MemoryStorage struct {
	data map[string][]byte
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{data: make(map[string][]byte)}
}

func (m *MemoryStorage) Save(key string, data []byte) error {
	if key == "" {
		return errors.New("key boş olamaz")
	}
	m.data[key] = slices.Clone(data)
	return nil
}

func (m *MemoryStorage) Load(key string) ([]byte, error) {
	data, ok := m.data[key]
	if !ok {
		return nil, ErrNotFound
	}
	return slices.Clone(data), nil
}

var _ Storage = (*MemoryStorage)(nil)
