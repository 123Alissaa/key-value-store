package store

import (
	"context"
	"sync"
	"time"
)

// entry holds a value and an optional expiry time.
// If expiry.IsZero() it means "never expires".
type entry struct {
	value  string
	expiry time.Time
}

// Store is a thread-safe in-memory key-value store.
// sync.RWMutex lets many goroutines READ at the same time,
// but only ONE goroutine can WRITE at a time.
type Store struct {
	mu   sync.RWMutex
	data map[string]entry
}

// New creates an empty Store ready to use.
func New() *Store {
	return &Store{
		data: make(map[string]entry),
	}
}

// Set stores a key with a value. No expiry.
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = entry{value: value}
}

// SetEx stores a key with a value that expires after `ttl` duration.
// Example: SetEx("session", "abc123", 30*time.Second)
func (s *Store) SetEx(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = entry{
		value:  value,
		expiry: time.Now().Add(ttl),
	}
}

// Get retrieves a value. Returns ("", false) if missing or expired.
// This is "lazy expiration" — we only check expiry when the key is READ.
// (We'll add active expiration in Step 02.)
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, ok := s.data[key]
	if !ok {
		return "", false
	}

	// If the key has an expiry and it's in the past, treat it as gone.
	if !e.expiry.IsZero() && time.Now().After(e.expiry) {
		return "", false
	}

	return e.value, true
}

// Del deletes one or more keys. Returns how many actually existed.
func (s *Store) Del(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for _, key := range keys {
		if _, ok := s.data[key]; ok {
			delete(s.data, key)
			count++
		}
	}
	return count
}

// Expire sets a TTL on an existing key.
// Returns true if the key existed, false if not.
func (s *Store) Expire(key string, ttl time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.data[key]
	if !ok {
		return false
	}

	e.expiry = time.Now().Add(ttl)
	s.data[key] = e
	return true
}

// StartActiveExpiry launches a background goroutine that sweeps for
// expired keys every `interval`. Call this once on startup.
// The goroutine stops when the context is cancelled.
func (s *Store) StartActiveExpiry(ctx context.Context, interval time.Duration) {
    go func() {
        // time.NewTicker fires every `interval` — like a repeating alarm
        ticker := time.NewTicker(interval)
        defer ticker.Stop()

        for {
            select {
            case <-ticker.C:
                // Alarm fired — do a sweep
                s.deleteExpired()
            case <-ctx.Done():
                // Context cancelled (server shutting down) — exit goroutine
                return
            }
        }
    }()
}

// deleteExpired scans every key and removes expired ones.
func (s *Store) deleteExpired() {
    s.mu.Lock()
    defer s.mu.Unlock()

    now := time.Now()
    for key, e := range s.data {
        if !e.expiry.IsZero() && now.After(e.expiry) {
            delete(s.data, key)
        }
    }
}