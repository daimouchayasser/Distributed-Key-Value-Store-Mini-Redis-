package main

import (
	"sync"
	"time"
)

// KeyValue represents a key-value pair with optional TTL
type KeyValue struct {
	Value     string
	ExpiresAt *time.Time
}

// Store represents an in-memory key-value store
type Store struct {
	mu   sync.RWMutex
	data map[string]*KeyValue
}

// NewStore creates a new key-value store
func NewStore() *Store {
	return &Store{
		data: make(map[string]*KeyValue),
	}
}

// Set stores a key-value pair with optional TTL
func (s *Store) Set(key, value string, ttl *time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	kv := &KeyValue{Value: value}
	if ttl != nil {
		expiresAt := time.Now().Add(*ttl)
		kv.ExpiresAt = &expiresAt
	}
	s.data[key] = kv
}

// Get retrieves a value by key, returns empty string if not found or expired
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	kv, exists := s.data[key]
	if !exists {
		return "", false
	}

	// Check if expired
	if kv.ExpiresAt != nil && time.Now().After(*kv.ExpiresAt) {
		// Clean up expired key
		go s.deleteExpired(key)
		return "", false
	}

	return kv.Value, true
}

// Delete removes a key from the store
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[key]
	if exists {
		delete(s.data, key)
	}
	return exists
}

// deleteExpired removes an expired key (called asynchronously)
func (s *Store) deleteExpired(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	kv, exists := s.data[key]
	if exists && kv.ExpiresAt != nil && time.Now().After(*kv.ExpiresAt) {
		delete(s.data, key)
	}
}

// GetAllKeys returns all non-expired keys
func (s *Store) GetAllKeys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var keys []string
	now := time.Now()

	for key, kv := range s.data {
		if kv.ExpiresAt == nil || now.Before(*kv.ExpiresAt) {
			keys = append(keys, key)
		}
	}

	return keys
}

// CleanupExpired removes all expired keys
func (s *Store) CleanupExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, kv := range s.data {
		if kv.ExpiresAt != nil && now.After(*kv.ExpiresAt) {
			delete(s.data, key)
		}
	}
}
