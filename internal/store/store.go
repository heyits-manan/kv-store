package store

import (
	"sync"
	"time"
)

type Logger interface {
	AppendSet(key, value string, expiresAt *time.Time) error
	AppendDelete(key string) error
}

type entry struct {
	Value     string
	ExpiresAt *time.Time
}

// Store is a minimal in-memory key-value store for the single-node phase.
type Store struct {
	mu     sync.RWMutex
	data   map[string]entry
	logger Logger
}

func New() *Store {
	return &Store{
		data: make(map[string]entry),
	}
}

func NewWithLogger(logger Logger) *Store {
	return &Store{
		data:   make(map[string]entry),
		logger: logger,
	}
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.data[key]
	if !ok || isExpired(item.ExpiresAt) {
		return "", false
	}

	return item.Value, true
}

func (s *Store) Set(key, value string, ttl time.Duration) error {
	var expiresAt *time.Time
	if ttl > 0 {
		expiry := time.Now().Add(ttl)
		expiresAt = &expiry
	}

	if s.logger != nil {
		if err := s.logger.AppendSet(key, value, expiresAt); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = entry{
		Value:     value,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (s *Store) Delete(key string) error {
	if s.logger != nil {
		if err := s.logger.AppendDelete(key); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
	return nil
}

func (s *Store) RestoreSet(key, value string, expiresAt *time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = entry{
		Value:     value,
		ExpiresAt: expiresAt,
	}
}

func (s *Store) RestoreDelete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, item := range s.data {
		if !isExpired(item.ExpiresAt) {
			count++
		}
	}

	return count
}

func isExpired(expiresAt *time.Time) bool {
	return expiresAt != nil && time.Now().After(*expiresAt)
}
