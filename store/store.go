package main

import (
	"errors"
	"sync"
	"time"
)

type Store struct {
	data map[string]Item
	mu   sync.RWMutex
}

type Item struct {
	value     string
	expiresAt time.Time
}

func main() {
}

func (s *Store) Get(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	v, ok := s.data[key]
	if !ok || time.Now().After(v.expiresAt) {
		delete(s.data, key)
		return "", errors.New("key doesn't exist")
	}

	return v.value, nil
}

func (s *Store) Put(key, value string, ttl int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = Item{value, time.Now().Add(time.Duration(ttl) * time.Second)}
}

func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[key]; !exists {
		return errors.New("key doesn't exist")
	}
	delete(s.data, key)
	return nil
}
