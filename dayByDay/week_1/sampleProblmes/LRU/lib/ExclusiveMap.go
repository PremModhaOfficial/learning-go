package lib

import (
	"container/list"
	"sync"
)

type addr uint

type ExclusiveMap struct {
	mu          *sync.Mutex
	internalMap map[addr]list.Element
}

func (e *ExclusiveMap) put(k addr, v list.Element) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.internalMap[k] = v
}

func NewExcusiveMap(capacity int) ExclusiveMap {
	return ExclusiveMap{
		internalMap: make(map[addr]list.Element, capacity),
		mu:          new(sync.Mutex),
	}
}

func (e *ExclusiveMap) get(k addr) *list.Element {
	e.mu.Lock()
	defer e.mu.Unlock()

	if l, exist := e.internalMap[k]; exist {
		return &l
	}

	return nil
}
