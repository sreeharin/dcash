package main

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// number of keys to be sampled per cleanup
const sampleSize = 64

var ErrKeyDoesntExists = errors.New("KEY doesn't exists.")

type entry struct {
	value []byte

	// 0 means no expiry
	expiriesAt int64
}

func (e entry) isExpired(now int64) bool {
	return e.expiriesAt > 0 && now >= e.expiriesAt
}

type shard struct {
	mu      sync.RWMutex
	entries map[string]entry

	// ttlKeys keeps count of the keys which has expiry set
	ttlKeys map[string]struct{}
}

// set adds key:value to entires
// if it has an expiry, key is added to ttlKeys
func (s *shard) set(key string, value []byte, expiresAt int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries[key] = entry{value: value, expiriesAt: expiresAt}

	if expiresAt > 0 {
		s.ttlKeys[key] = struct{}{}
	}
}

// get fetches the value associated with the key
// if the key has expired, it's deleted from entires, and ttlKeys
func (s *shard) get(key string) ([]byte, error) {
	s.mu.RLock()

	entry, exists := s.entries[key]
	if !exists {
		return nil, ErrKeyDoesntExists
	}

	if entry.isExpired(time.Now().UnixNano()) {
		s.mu.RUnlock()

		s.mu.Lock()
		delete(s.entries, key)
		delete(s.ttlKeys, key)
		s.mu.Unlock()

		return nil, ErrKeyDoesntExists
	}

	s.mu.RUnlock()
	return slices.Clone(entry.value), nil
}

// exists checks if key exists
// if the key has been expired, it's deleted
func (s *shard) exists(key string) bool {
	s.mu.RLock()

	entry, exists := s.entries[key]

	// delete key if it has been expired
	if entry.isExpired(time.Now().UnixNano()) {
		s.mu.RUnlock()

		s.mu.Lock()
		delete(s.entries, key)
		delete(s.ttlKeys, key)
		s.mu.Unlock()

		return false
	}

	s.mu.RUnlock()

	return exists
}

// delete deletes the key
func (s *shard) delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, exists := s.entries[key]; exists {
		delete(s.entries, key)

		if entry.expiriesAt > 0 {
			delete(s.ttlKeys, key)
		}

		return nil
	}

	return ErrKeyDoesntExists
}

// cleanup uses probablistic sampling to delete expired keys
// the function randomly selects a fixed number of keys
// deletes the keys which has been expired
func (s *shard) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	timeStamp := time.Now().UnixNano()

	for key := range s.ttlKeys {
		// break if sample reached sampleSize
		if count >= sampleSize {
			break
		}
		count++

		// check if key exists in entries
		// delete from ttlKeys if it doesn't
		entry, exists := s.entries[key]

		if !exists {
			delete(s.ttlKeys, key)
		} else {
			// if exists
			// check if key expired
			// delete from entries, ttlKeys if expired

			if entry.isExpired(timeStamp) {
				delete(s.entries, key)
				delete(s.ttlKeys, key)
			}
		}
	}

}
