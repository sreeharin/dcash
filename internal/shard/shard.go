package shard

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// number of keys to be sampled per cleanup
const sampleSize = 64

var ErrKeyDoesntExists = errors.New("KEY doesn't exists.")

type Entry struct {
	value []byte

	// 0 means no expiry
	expiriesAt int64
}

func (e Entry) IsExpired(now int64) bool {
	return e.expiriesAt > 0 && now >= e.expiriesAt
}

type Shard struct {
	mu      sync.RWMutex
	Entries map[string]Entry

	// TTLKeys keeps count of the keys which has expiry set
	TTLKeys map[string]struct{}
}

// Set adds key:value to entires
// if it has an expiry, key is added to TTLKeys
func (s *Shard) Set(key string, value []byte, expiresAt int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Entries[key] = Entry{value: value, expiriesAt: expiresAt}

	if expiresAt > 0 {
		s.TTLKeys[key] = struct{}{}
	}
}

// Get fetches the value associated with the key
// if the key has expired, it's deleted from entires, and TTLKeys
func (s *Shard) Get(key string) ([]byte, error) {
	s.mu.RLock()

	entry, exists := s.Entries[key]
	if !exists {
		return nil, ErrKeyDoesntExists
	}

	if entry.IsExpired(time.Now().UnixNano()) {
		s.mu.RUnlock()

		s.mu.Lock()
		delete(s.Entries, key)
		delete(s.TTLKeys, key)
		s.mu.Unlock()

		return nil, ErrKeyDoesntExists
	}

	s.mu.RUnlock()
	return slices.Clone(entry.value), nil
}

// Exists checks if key exists
// if the key has been expired, it's deleted
func (s *Shard) Exists(key string) bool {
	s.mu.RLock()

	entry, exists := s.Entries[key]

	// delete key if it has been expired
	if entry.IsExpired(time.Now().UnixNano()) {
		s.mu.RUnlock()

		s.mu.Lock()
		delete(s.Entries, key)
		delete(s.TTLKeys, key)
		s.mu.Unlock()

		return false
	}

	s.mu.RUnlock()

	return exists
}

// Delete deletes the key
func (s *Shard) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, exists := s.Entries[key]; exists {
		delete(s.Entries, key)

		if entry.expiriesAt > 0 {
			delete(s.TTLKeys, key)
		}

		return nil
	}

	return ErrKeyDoesntExists
}

// Cleanup uses probablistic sampling to delete expired keys
// the function randomly selects a fixed number of keys
// deletes the keys which has been expired
func (s *Shard) Cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	timeStamp := time.Now().UnixNano()

	for key := range s.TTLKeys {
		// break if sample reached sampleSize
		if count >= sampleSize {
			break
		}
		count++

		// check if key exists in Entries
		// delete from TTLKeys if it doesn't
		entry, exists := s.Entries[key]

		if !exists {
			delete(s.TTLKeys, key)
		} else {
			// if exists
			// check if key expired
			// delete from Entries, TTLKeys if expired

			if entry.IsExpired(timeStamp) {
				delete(s.Entries, key)
				delete(s.TTLKeys, key)
			}
		}
	}

}
