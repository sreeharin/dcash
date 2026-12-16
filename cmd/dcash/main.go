package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/sreeharin/dcash/internal/cache"
	"github.com/sreeharin/dcash/internal/consistenthash"
	"github.com/sreeharin/dcash/internal/node"
)

const hashRingReplicas = 100

func main() {
	cluster := flag.String("cluster", "", "Comma-separated addresses of all nodes, with this node first")
	flag.Parse()

	var hashRing *consistenthash.HashRing
	localAddress := ""
	clusterConfigured := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "cluster" {
			clusterConfigured = true
		}
	})
	if clusterConfigured {
		nodes, err := parseCluster(*cluster)
		if err != nil {
			log.Fatal(err)
		}

		hashRing = consistenthash.NewHashRing(hashRingReplicas)
		localAddress = nodes[0]
		for _, address := range nodes {
			hashRing.Add(address)
		}
	}

	cache := cache.New()
	node.Start(cache, hashRing, localAddress)
}

func parseCluster(cluster string) ([]string, error) {
	nodes := strings.Split(cluster, ",")
	seen := make(map[string]struct{}, len(nodes))
	for i, address := range nodes {
		address = strings.TrimSpace(address)
		if address == "" {
			return nil, fmt.Errorf("invalid --cluster: node %d has an empty address", i+1)
		}
		if _, exists := seen[address]; exists {
			return nil, fmt.Errorf("invalid --cluster: duplicate node address %q", address)
		}
		seen[address] = struct{}{}
		nodes[i] = address
	}

	return nodes, nil
}
