package storage

import "sync"

// Store represents an in-memory storage for URL mappings
type InMemoryStore struct {
	urls map[string]string // Key : Short URL, Value: Long URL
	mu   sync.RWMutex      // Mutex for concurrent access: 1 writer and multiple readers
}

// NewStore creates a new in-memory store
func NewStore() *InMemoryStore {
	return &InMemoryStore{
		urls: make(map[string]string),
	}
}

// Save adds a new URL mapping to the store
func (s *InMemoryStore) Save(shortURL, longURL string) error {
	s.mu.Lock()                // Lock for writing
	defer s.mu.Unlock()        // Unlock after writing
	s.urls[shortURL] = longURL // Save the mapping

	return nil
}

// Get Retreives a long URL for a given short URL
func (s *InMemoryStore) Get(shortURL string) (string, bool) {
	s.mu.RLock()         // Lock for reading
	defer s.mu.RUnlock() // Unlock after reading
	longURL, exists := s.urls[shortURL]

	return longURL, exists // Return the long URL and existence status
}
