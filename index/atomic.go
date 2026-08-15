package index

import (
	"errors"
	"example.com/go62/row"
)

var ErrNotFound = errors.New("pagecursor item not found")

func (s *Store) Update(id string, fn func(*row.PageRow) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { s.items[id] = work.Clone(); return err }
	s.items[id] = work.Clone()
	return nil
}
