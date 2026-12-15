package service

import (
	"hash/fnv"
)

type HashRing struct {
	virtualNodes int
	ring         map[uint64]string
	sortedKeys   []uint64
}

var nodes = []string{
	"localhost:8001",
	"localhost:8002",
	"localhost:8003",
}

func hashKey(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))
	return h.Sum64()
}
func NewHashRing(virtualNodes int) *HashRing {
	return &HashRing{
		virtualNodes: virtualNodes,
		ring:         make(map[uint64]string),
		sortedKeys:   make([]uint64, 0),
	}
}
