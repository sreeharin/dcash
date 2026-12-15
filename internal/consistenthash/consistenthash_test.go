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
