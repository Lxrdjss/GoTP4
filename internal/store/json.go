package store

import (
	"encoding/json"
	"errors"
	"os"
	"sort"

	"github.com/Lxrdjss/GoTP4/internal/contact"
)

type jsonStore struct {
	path string
	data map[uint]contact.Contact
	seq  uint
}

func NewJSONStore(path string) (*jsonStore, error) {
	js := &jsonStore{path: path, data: map[uint]contact.Contact{}}
	_ = js.load()
	return js, nil
}

func (s *jsonStore) load() error {
	f, err := os.Open(s.path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var list []contact.Contact
	if err := json.NewDecoder(f).Decode(&list); err != nil {
		return err
	}
	var max uint
	for _, c := range list {
		s.data[c.ID] = c
		if c.ID > max {
			max = c.ID
		}
	}
	s.seq = max
	return nil
}

func (s *jsonStore) persist() error {
	list := make([]contact.Contact, 0, len(s.data))
	for _, v := range s.data {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	f, err := os.Create(s.path)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(list)
}

func (s *jsonStore) Add(c contact.Contact) (contact.Contact, error) {
	s.seq++
	c.ID = s.seq
	s.data[c.ID] = c
	return c, s.persist()
}
func (s *jsonStore) List() ([]contact.Contact, error) {
	list := make([]contact.Contact, 0, len(s.data))
	for _, v := range s.data {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}
func (s *jsonStore) Update(c contact.Contact) (contact.Contact, error) {
	if _, ok := s.data[c.ID]; !ok {
		return contact.Contact{}, errors.New("introuvable")
	}
	s.data[c.ID] = c
	return c, s.persist()
}
func (s *jsonStore) Delete(id uint) error {
	delete(s.data, id)
	return s.persist()
}
func (s *jsonStore) GetByID(id uint) (contact.Contact, error) {
	v, ok := s.data[id]
	if !ok {
		return contact.Contact{}, errors.New("introuvable")
	}
	return v, nil
}
func (s *jsonStore) Close() error { return nil }