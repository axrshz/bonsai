package main

import (
	"sync"
)

// KeyValueStore represents the key-value store.
type Node struct {
	ID   string
	data map[string]string
	mu   sync.RWMutex
}

// NewKeyValueStore creates a new instance of KeyValueStore.
func NewNode(id string) *Node {
	return &Node{
		ID:   id,
		data: make(map[string]string),
	}
}

// Set adds or updates a key-value pair in the store.
func (kv *Node) Set(key, value string) error {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	kv.data[key] = value
	return nil
}

// Get retrieves the value associated with a key from the store.
func (kv *Node) Get(key string) (string, bool, error) {
	kv.mu.RLock()
	defer kv.mu.RUnlock()
	val, ok := kv.data[key]
	return val, ok, nil
}

func (kv *Node) Delete(key string) error {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	delete(kv.data, key)
	return nil
}
