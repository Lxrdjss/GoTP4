package store

import (
	"errors"

	"github.com/Lxrdjss/GoTP4/internal/contact"
)

type memoryStore struct {
	items map[uint]contact.Contact
	seq   uint
}

func NewMemoryStore() *memoryStore {
	return &memoryStore{items: make(map[uint]contact.Contact)}
}

func (s *memoryStore) Add(c contact.Contact) (contact.Contact, error) {
	s.seq++
	c.ID = s.seq
	s.items[c.ID] = c
	return c, nil
}

func (s *memoryStore) List() ([]contact.Contact, error) {
	out := make([]contact.Contact, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, v)
	}
	return out, nil
}

func (s *memoryStore) Update(c contact.Contact) (contact.Contact, error) {
	if _, ok := s.items[c.ID]; !ok {
		return contact.Contact{}, errors.New("introuvable")
	}
	s.items[c.ID] = c
	return c, nil
}

func (s *memoryStore) Delete(id uint) error {
	delete(s.items, id)
	return nil
}

func (s *memoryStore) GetByID(id uint) (contact.Contact, error) {
	v, ok := s.items[id]
	if !ok {
		return contact.Contact{}, errors.New("introuvable")
	}
	return v, nil
}

func (s *memoryStore) Close() error { return nil }