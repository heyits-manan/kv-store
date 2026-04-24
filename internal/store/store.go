package store

import "sync"

type Logger interface {
	AppendSet(key, value string) error
	AppendDelete(key string) error
}

// Store is a minimal in-memory key-value store for the single-node phase.
type Store struct {
	mu     sync.RWMutex
	data   map[string]string
	logger Logger
}

func New() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func NewWithLogger(logger Logger) *Store {
	return &Store{
		data:   make(map[string]string),
		logger: logger,
	}
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.data[key]
	return value, ok
}

func (s *Store) Set(key, value string) error {
	if s.logger != nil {
		if err := s.logger.AppendSet(key, value); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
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

func (s *Store) RestoreSet(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
}

func (s *Store) RestoreDelete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}
