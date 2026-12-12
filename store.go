package main

import (
	"sync"
)

// Store is an in-memory key/value store that is safe for concurrent use.
// All access goes through its methods, which hold mu.
type Store struct {
	data map[string]string
	mu   sync.RWMutex
}

// NewStore returns an empty, ready-to-use Store.
func NewStore() *Store {
	return &Store{data: map[string]string{}}
}

// Set stores value under key. It takes the exclusive (write) lock.
func (s *Store) Set(key string, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

// Get returns the value for key and whether it exists.
// It takes the shared (read) lock, so many Gets can run at once.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}
