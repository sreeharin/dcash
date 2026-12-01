package main

import (
	"context"
	"hash/fnv"
	"log"
	"time"
)

type Cache struct {
	shards []*shard

	// shardCount is the number of shards
	shardCount int
	cancel     context.CancelFunc
}

// NewCache creates a map with 'shardCount' shards
func NewCache() *Cache {
	// TODO: accept user input for shardCount
	shardCount := 64
	shards := make([]*shard, shardCount)

	for i := range shardCount {
		shards[i] = &shard{
			entries: make(map[string]entry),
			ttlKeys: make(map[string]struct{}),
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cache := Cache{shards: shards, shardCount: shardCount, cancel: cancel}
	go cache.cleanupShards(ctx)

	return &cache
}

// getShard is used to find the shard to store the key:value
// it uses the 'key' string to find which shard to store to
func (c *Cache) getShard(key string) *shard {
	hash := fnv.New32()
	_, err := hash.Write([]byte(key))

	if err != nil {
		log.Fatal("Error while writing hash. ", err)
	}

	idx := int(hash.Sum32()) % c.shardCount
	return c.shards[idx]
}

// Close stops cleanupShards goroutine
func (c *Cache) Close() {
	c.cancel()
}

func (c *Cache) Set(key string, value []byte, expiresAt int64) {
	c.getShard(key).set(key, value, expiresAt)
}

func (c *Cache) Get(key string) ([]byte, error) {
	return c.getShard(key).get(key)
}

func (c *Cache) Exists(key string) bool {
	return c.getShard(key).exists(key)
}

func (c *Cache) Delete(key string) error {
	return c.getShard(key).delete(key)
}

// cleanupShards is used to remove the expired keys from a shard at a time
// TODO: make ticker configurable
func (c *Cache) cleanupShards(ctx context.Context) {
	shardIdx := 0
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.shards[shardIdx].cleanup()
			shardIdx = (shardIdx + 1) % c.shardCount
		}
	}
}
