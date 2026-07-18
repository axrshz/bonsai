package main

import (
	"fmt"
)

type Cluster struct {
	ring *Ring
}

func NewCluster() *Cluster {
	nodes := []*Node{
		NewNode("Node1"),
		NewNode("Node2"),
		NewNode("Node3"),
		NewNode("Node4"),
		NewNode("Node5"),
	}
	return &Cluster{
		ring: NewRing(nodes),
	}
}

const (
	replicationFactor = 3
	writeQuorum       = 2
	readQuorum        = 2
)

func (c *Cluster) Set(key, value string) error {
	owners := c.ring.Owners(key, replicationFactor)
	successes := 0
	var firstErr error

	for _, node := range owners {
		fmt.Printf("PUT %-8s -> %s\n", key, node.ID)
		if err := node.Set(key, value); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		successes++
	}

	if successes < writeQuorum {
		if firstErr != nil {
			return fmt.Errorf("write quorum not reached: got %d successful writes, need %d: %w", successes, writeQuorum, firstErr)
		}
		return fmt.Errorf("write quorum not reached: got %d successful writes, need %d", successes, writeQuorum)
	}

	return nil
}

func (c *Cluster) Get(key string) (string, bool, error) {
	owners := c.ring.Owners(key, replicationFactor)
	type result struct {
		value string
		found bool
	}
	counts := make(map[result]int)

	for _, node := range owners {
		fmt.Printf("GET %-8s -> %s\n", key, node.ID)

		value, found, err := node.Get(key)
		if err != nil {
			continue
		}

		response := result{value: value, found: found}
		counts[response]++

		if counts[response] >= readQuorum {
			return value, found, nil
		}
	}

	return "", false, fmt.Errorf("read quorum not reached: need %d matching responses", readQuorum)
}

func (c *Cluster) Delete(key string) error {
	owners := c.ring.Owners(key, replicationFactor)
	successes := 0
	var firstErr error

	for _, node := range owners {
		if err := node.Delete(key); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		successes++
	}

	if successes < writeQuorum {
		if firstErr != nil {
			return fmt.Errorf("delete quorum not reached: got %d successful deletes, need %d: %w", successes, writeQuorum, firstErr)
		}
		return fmt.Errorf("delete quorum not reached: got %d successful deletes, need %d", successes, writeQuorum)
	}

	return nil
}
