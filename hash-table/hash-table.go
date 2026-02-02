package hash_table

import (
	"errors"
	"hash/fnv"
	"math"
	"sync"
)

type Entry struct {
	key     string
	value   any
	deleted bool
}

type HashTable struct {
	buckets  []*Entry
	size     int
	capacity int
	sync.RWMutex
}

func New() *HashTable {
	return &HashTable{
		buckets:  make([]*Entry, 60),
		size:     0,
		capacity: 60,
	}
}

func (h *HashTable) Get(key string) (any, error) {
	h.RLock()
	defer h.RUnlock()
	idx, _ := h.findNextMatchingKey(h.hash(key), key)

	if idx == -1 {
		return nil, errors.New("key doesn't exist")
	}

	return h.buckets[idx].value, nil
}

func (h *HashTable) Set(key string, value any) error {
	h.Lock()
	defer h.Unlock()
	hashedKey := h.hash(key)
	idx, nextIdx := h.findNextMatchingKey(hashedKey, key)

	if idx != -1 {
		h.buckets[idx].value = value
		return nil
	}

	if nextIdx == -1 {
		return errors.New("table is full")
	}

	h.buckets[nextIdx] = &Entry{key: key, value: value}
	h.size++

	return nil
}

func (h *HashTable) Del(key string) {
	h.Lock()
	defer h.Unlock()
	hashedKey := h.hash(key)

	idx, _ := h.findNextMatchingKey(hashedKey, key)

	if idx == -1 {
		return
	}

	h.buckets[idx].deleted = true
	h.size--
}

func (h *HashTable) hash(key string) int {
	var sum uint64
	for _, k := range key {
		sum = sum*31 + uint64(k)
	}

	return int(math.Abs(float64(sum % uint64(h.capacity))))
}

func (h *HashTable) hashWithSize(key string, size uint) int {
	hasher := fnv.New64a()
	hasher.Write([]byte(key))
	return int(hasher.Sum64() % uint64(size))
}

// findNextMatchingKey returns two values,
// index of the key if it exists or -1
// index of the next empty slot
func (h *HashTable) findNextMatchingKey(idx int, key string) (int, int) {
	tombstoneIndex := -1

	for i := 0; i < h.capacity; i++ {
		index := (idx + i) % h.capacity
		entry := h.buckets[index]
		if entry == nil {
			if tombstoneIndex != -1 {
				return -1, tombstoneIndex
			}
			return -1, index
		}

		if entry.deleted == true {
			if tombstoneIndex == -1 {
				tombstoneIndex = index
			}
			continue
		}

		if entry.key == key {
			return index, -1
		}
	}
	return -1, tombstoneIndex
}
