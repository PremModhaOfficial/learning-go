package main

import (
	"fmt"
)

// Node represents a doubly-linked list node
type Node struct {
	key, value int
	prev, next *Node
}

// LRUCache represents the LRU cache
type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node // Most recently used
	tail     *Node // Least recently used
}

// NewLRUCache creates a new LRU cache with given capacity
func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     nil,
		tail:     nil,
	}
}

// Get retrieves the value for the key, returns -1 if not found
func (c *LRUCache) Get(key int) int {
	if node, exists := c.cache[key]; exists {
		c.moveToHead(node)
		return node.value
	}
	return -1
}

// Put inserts or updates the key-value pair
func (c *LRUCache) Put(key int, value int) {
	if node, exists := c.cache[key]; exists {
		node.value = value
		c.moveToHead(node)
		return
	}

	newNode := &Node{key: key, value: value}
	c.cache[key] = newNode
	c.addToHead(newNode)

	if len(c.cache) > c.capacity {
		c.removeTail()
	}
}

// moveToHead moves the node to the head (most recently used)
func (c *LRUCache) moveToHead(node *Node) {
	if node == c.head {
		return
	}
	c.removeNode(node)
	c.addToHead(node)
}

// addToHead adds a node to the head
func (c *LRUCache) addToHead(node *Node) {
	node.prev = nil
	node.next = c.head
	if c.head != nil {
		c.head.prev = node
	}
	c.head = node
	if c.tail == nil {
		c.tail = node
	}
}

// removeNode removes a node from the list
func (c *LRUCache) removeNode(node *Node) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		c.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		c.tail = node.prev
	}
}

// removeTail removes the tail node (least recently used)
func (c *LRUCache) removeTail() {
	if c.tail == nil {
		return
	}
	delete(c.cache, c.tail.key)
	c.removeNode(c.tail)
}

func main() {
	cache := NewLRUCache(2)
	cache.Put(1, 1)
	cache.Put(2, 2)
	fmt.Println(cache.Get(1)) // 1
	cache.Put(3, 3)           // evicts 2
	fmt.Println(cache.Get(2)) // -1
	cache.Put(4, 4)           // evicts 1
	fmt.Println(cache.Get(1)) // -1
	fmt.Println(cache.Get(3)) // 3
	fmt.Println(cache.Get(4)) // 4
}
