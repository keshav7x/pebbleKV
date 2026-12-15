package service

import (
	"fmt"
	"hash/fnv"
	"sort"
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
func (r *HashRing) AddNode(nodeID string) {
	for i := 0; i < r.virtualNodes; i++ {
		vNodeID := fmt.Sprintf("%s_%d", nodeID, i)
		hash := hashKey(vNodeID)
		r.ring[hash] = nodeID
		r.sortedKeys = append(r.sortedKeys, hash)
	}
	sort.Slice(r.sortedKeys, func(i, j int) bool {
		return r.sortedKeys[i] < r.sortedKeys[j]
	})
}
