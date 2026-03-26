package store

import "sync"

type PackStore struct {
	mu    sync.RWMutex
	sizes []int
}

func New(defaultSizes []int) *PackStore {
	s := &PackStore{}
	s.sizes = make([]int, len(defaultSizes))
	copy(s.sizes, defaultSizes)
	return s
}

func (s *PackStore) GetSizes() []int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]int, len(s.sizes))
	copy(result, s.sizes)
	return result
}

func (s *PackStore) SetSizes(sizes []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sizes = make([]int, len(sizes))
	copy(s.sizes, sizes)
}
