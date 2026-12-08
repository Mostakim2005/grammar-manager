package config

import "sync"

// Store provides thread-safe, persisted live access to Config shared across tray, pipeline, and HTTP server.
type Store struct {
	mu          sync.RWMutex
	path        string
	cfg         Config
	subscribers []func(Config)
}

// NewStore creates a Store backed by path and initialized with initial.
func NewStore(path string, initial Config) *Store {
	return &Store{
		path: path,
		cfg:  initial.Clone(),
	}
}

// Get returns a snapshot copy of the active Config.
func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.Clone()
}

// Replace atomically persists next and notifies all subscribers.
func (s *Store) Replace(next Config) error {
	snapshot := next.Normalize()
	s.mu.Lock()
	if s.path != "" {
		if err := Save(s.path, snapshot); err != nil {
			s.mu.Unlock()
			return err
		}
	}
	s.cfg = snapshot
	subs := append([]func(Config){}, s.subscribers...)
	s.mu.Unlock()

	for _, fn := range subs {
		fn(snapshot.Clone())
	}
	return nil
}

// Update mutates a copy of the active Config, persists it atomically, and notifies subscribers.
func (s *Store) Update(mutate func(*Config)) (Config, error) {
	s.mu.Lock()
	next := s.cfg.Clone()
	mutate(&next)
	next = next.Normalize()
	if s.path != "" {
		if err := Save(s.path, next); err != nil {
			s.mu.Unlock()
			return Config{}, err
		}
	}
	s.cfg = next
	subs := append([]func(Config){}, s.subscribers...)
	s.mu.Unlock()

	for _, fn := range subs {
		fn(next.Clone())
	}
	return next.Clone(), nil
}

// Subscribe registers a callback invoked whenever the configuration changes.
func (s *Store) Subscribe(fn func(Config)) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers = append(s.subscribers, fn)
}
