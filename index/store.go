package index

import (
	"sync"
	"example.com/go62/row"
)

type Store struct {
	mu sync.RWMutex
	items map[string]row.PageRow
}

func New() *Store { return &Store{items: make(map[string]row.PageRow)} }

func (s *Store) Save(e row.PageRow) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (row.PageRow, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
