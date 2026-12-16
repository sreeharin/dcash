package consistenthash

import (
	"fmt"
	"hash/fnv"
	"slices"
	"sync"
)

type HashRing struct {
	mu       sync.RWMutex
	replicas int

	// TODO: value string for now
	// will later change to peer
	nodes      map[uint32]string
	sortedKeys []uint32
}

func hashKey(key string) uint32 {
	hash := fnv.New32()
	hash.Write([]byte(key))

	return hash.Sum32()
}

// Add adds node to the hashring
func (h *HashRing) Add(peer string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for idx := range h.replicas {
		vKey := fmt.Sprintf("%s#%d", peer, idx)
		hash := hashKey(vKey)
		h.nodes[hash] = peer
		h.sortedKeys = append(h.sortedKeys, hash)
	}

	slices.Sort(h.sortedKeys)
}

// Get finds the node for storing or retrieving the value based on key.
func (h *HashRing) Get(key string) string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.sortedKeys) == 0 {
		return ""
	}

	hash := hashKey(key)
	idx, _ := slices.BinarySearch(h.sortedKeys, hash)
	if idx == len(h.sortedKeys) {
		idx = 0
	}
	return h.nodes[h.sortedKeys[idx]]
}

func (h *HashRing) Delete(peer string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for idx := range h.replicas {
		vKey := fmt.Sprintf("%s#%d", peer, idx)
		hash := hashKey(vKey)

		delete(h.nodes, hash)

		if idx, found := slices.BinarySearch(h.sortedKeys, hash); found {
			h.sortedKeys = slices.Delete(h.sortedKeys, idx, idx+1)
		}
	}
}

func NewHashRing(replicas int) *HashRing {
	return &HashRing{
		replicas: replicas,
		nodes:    make(map[uint32]string),
	}
}
