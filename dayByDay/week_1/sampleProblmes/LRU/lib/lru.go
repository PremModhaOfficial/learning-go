// Package lib
package lib

import (
	"container/list"
)

type LRU struct {
	capacity int
	length   int
	order    *list.List
	store    ExclusiveMap
}

func NewLRUCache(capacity int) LRU {
	return LRU{
		length:   0,
		capacity: capacity,
		order:    new(list.List),
		store:    NewExcusiveMap(capacity),
	}
}

func (l *LRU) Add(k addr, v any) {
	if l.length == l.capacity {
		// remove the last entry of the lru
		l.order.Remove(l.order.Back())
		l.length--
	}
	l.length++
	l.order.InsertBefore(k, l.order.Front())
	l.store.put(k, *l.order.Front())
}

func (l *LRU) Get(k addr) any {
	elemnt := l.store.get(k)
	l.order.MoveToFront(k)

	return elemnt.Value
}
