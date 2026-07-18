package main

import (
	"hash/fnv"
	"sort"
)

func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

type Ring struct {
	keys  []uint32
	nodes map[uint32]*Node
}

func NewRing(nodes []*Node) *Ring {
	r := &Ring{
		nodes: make(map[uint32]*Node),
	}

	for _, n := range nodes {
		h := hash(n.ID)
		r.keys = append(r.keys, h)
		r.nodes[h] = n
	}

	sort.Slice(r.keys, func(i, j int) bool {
		return r.keys[i] < r.keys[j]
	})

	return r
}

func (r *Ring) Owners(key string, replicationFactor int) []*Node {
	if replicationFactor <= 0 || len(r.keys) == 0 {
		return nil
	}

	if replicationFactor > len(r.keys) {
		replicationFactor = len(r.keys)
	}

	h := hash(key)

	idx := sort.Search(len(r.keys), func(i int) bool {
		return r.keys[i] >= h
	})

	if idx == len(r.keys) {
		idx = 0
	}

	owners := make([]*Node, 0, replicationFactor)
	seen := make(map[*Node]bool)

	for i := 0; i < len(r.keys) && len(owners) < replicationFactor; i++ {
		node := r.nodes[r.keys[(idx+i)%len(r.keys)]]

		if !seen[node] {
			owners = append(owners, node)
			seen[node] = true
		}
	}

	return owners
}
