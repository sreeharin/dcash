package consistenthash

import "testing"

func TestAddAddsVirtualNodesForEachPeer(t *testing.T) {
	const replicas = 3
	peers := []string{"192.168.50.10", "192.168.50.11"}
	ring := NewHashRing(replicas)

	for _, peer := range peers {
		ring.Add(peer)
	}

	if got, want := len(ring.nodes), replicas*len(peers); got != want {
		t.Fatalf("unexpected virtual node count: got %d, want %d", got, want)
	}
	if got, want := len(ring.sortedKeys), replicas*len(peers); got != want {
		t.Fatalf("unexpected sorted key count: got %d, want %d", got, want)
	}

	counts := make(map[string]int, len(peers))
	for _, peer := range ring.nodes {
		counts[peer]++
	}
	for _, peer := range peers {
		if got, want := counts[peer], replicas; got != want {
			t.Errorf("unexpected virtual node count for %q: got %d, want %d", peer, got, want)
		}
	}
}

func TestGetReturnsFirstNodeClockwise(t *testing.T) {
	key := "lookup-key"
	hash := hashKey(key)
	ring := &HashRing{
		nodes: map[uint32]string{
			hash - 1: "previous",
			hash + 1: "next",
		},
		sortedKeys: []uint32{hash - 1, hash + 1},
	}

	if got, want := ring.Get(key), "next"; got != want {
		t.Fatalf("unexpected owner: got %q, want %q", got, want)
	}

	ring.nodes[hash] = "matching"
	ring.sortedKeys = []uint32{hash - 1, hash, hash + 1}
	if got, want := ring.Get(key), "matching"; got != want {
		t.Fatalf("unexpected exact-match owner: got %q, want %q", got, want)
	}
}

func TestGetWrapsToFirstNode(t *testing.T) {
	key := "wraparound-key"
	hash := hashKey(key)
	if hash < 2 {
		t.Fatal("test key hash is too small to construct wraparound ring")
	}
	ring := &HashRing{
		nodes: map[uint32]string{
			hash - 2: "first",
			hash - 1: "last",
		},
		sortedKeys: []uint32{hash - 2, hash - 1},
	}

	if got, want := ring.Get(key), "first"; got != want {
		t.Fatalf("unexpected wraparound owner: got %q, want %q", got, want)
	}
}

func TestGetReturnsEmptyForEmptyRing(t *testing.T) {
	ring := NewHashRing(3)

	if got := ring.Get("key"); got != "" {
		t.Fatalf("unexpected owner for empty ring: got %q, want empty", got)
	}
}
