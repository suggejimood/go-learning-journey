package nethttp

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var ErrNotFound = errors.New("kişi bulunamadı")

type Contact struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type ContactInput struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

func (in ContactInput) Validate() error {
	var errs []error
	if strings.TrimSpace(in.Name) == "" {
		errs = append(errs, errors.New("name boş olamaz"))
	}
	if strings.TrimSpace(in.Phone) == "" {
		errs = append(errs, errors.New("phone boş olamaz"))
	}
	return errors.Join(errs...)
}

type ContactStore interface {
	List() []Contact
	Get(id int) (Contact, error)
	Create(in ContactInput) Contact
	Update(id int, in ContactInput) (Contact, error)
	Delete(id int) error
}

type MemoryStore struct {
	mu       sync.RWMutex
	nextID   int
	contacts map[int]Contact
}

var _ ContactStore = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1, contacts: make(map[int]Contact)}
}

func (s *MemoryStore) List() []Contact {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Contact, 0, len(s.contacts))
	for _, c := range s.contacts {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Contact) int { return a.ID - b.ID })
	return out
}

func (s *MemoryStore) Get(id int) (Contact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.contacts[id]
	if !ok {
		return Contact{}, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) Create(in ContactInput) Contact {
	s.mu.Lock()
	defer s.mu.Unlock()

	c := Contact{ID: s.nextID, Name: in.Name, Phone: in.Phone}
	s.contacts[c.ID] = c
	s.nextID++
	return c
}

func (s *MemoryStore) Update(id int, in ContactInput) (Contact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contacts[id]; !ok {
		return Contact{}, ErrNotFound
	}
	c := Contact{ID: id, Name: in.Name, Phone: in.Phone}
	s.contacts[id] = c
	return c, nil
}

func (s *MemoryStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contacts[id]; !ok {
		return ErrNotFound
	}
	delete(s.contacts, id)
	return nil
}
