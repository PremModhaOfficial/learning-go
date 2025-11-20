package main

import (
	"testing"
)

func TestLRUCache(t *testing.T) {
	cache := NewLRUCache(2)

	// Test Put and Get
	cache.Put(1, 1)
	cache.Put(2, 2)
	if cache.Get(1) != 1 {
		t.Errorf("Expected 1, got %d", cache.Get(1))
	}

	// Test eviction
	cache.Put(3, 3) // evicts 2
	if cache.Get(2) != -1 {
		t.Errorf("Expected -1, got %d", cache.Get(2))
	}

	// Test update
	cache.Put(1, 10)
	if cache.Get(1) != 10 {
		t.Errorf("Expected 10, got %d", cache.Get(1))
	}

	// Test further eviction
	cache.Put(4, 4) // evicts 3
	if cache.Get(3) != -1 {
		t.Errorf("Expected -1, got %d", cache.Get(3))
	}
	if cache.Get(4) != 4 {
		t.Errorf("Expected 4, got %d", cache.Get(4))
	}
}

func TestLRUCacheCapacityZero(t *testing.T) {
	cache := NewLRUCache(0)
	cache.Put(1, 1)
	if cache.Get(1) != -1 {
		t.Errorf("Expected -1 for capacity 0, got %d", cache.Get(1))
	}
}

func TestLRUCacheGetNonExistent(t *testing.T) {
	cache := NewLRUCache(2)
	if cache.Get(999) != -1 {
		t.Errorf("Expected -1 for non-existent key, got %d", cache.Get(999))
	}
}
