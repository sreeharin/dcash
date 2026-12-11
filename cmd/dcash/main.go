package main

import (
	"github.com/sreeharin/dcash/internal/cache"
	"github.com/sreeharin/dcash/internal/node"
)

func main() {
	cache := cache.New()
	node.Start(cache)
}
