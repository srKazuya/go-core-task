package main

import (
	"fmt"
	"hash/fnv"
)

type HashTable interface {
	Add(key string, value int)
	Remove(key string)
	Copy() map[string]int
	Exists(key string) bool
	Get(key string) (int, bool)
}

type pair struct {
	key   string
	value int
}

type StringIntMap struct {
	buckets [][]pair
	size    int
	hash    uint64
}

func NewStringIntMap(size int) *StringIntMap {
	return &StringIntMap{
		buckets: make([][]pair, size),
		size:    size,
	}
}

func (m *StringIntMap) Hash(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))

	return h.Sum64()
}

func (m *StringIntMap) Add(key string, value int) {
	h := m.Hash(key)
	count := h % uint64(m.size)
	bucket := m.buckets[count]

	for i := range bucket {
		if bucket[i].key == key {
			bucket[i].value = value
			return
		}
	}

	m.buckets[count] = append(bucket, pair{
		key:   key,
		value: value,
	})
}

func (m *StringIntMap) Remove(key string) {
	h := m.Hash(key)
	numberOfBucket := h % uint64(m.size)
	bucket := m.buckets[numberOfBucket]

	for i := range bucket {
		if bucket[i].key == key {
			copy(bucket[i:], bucket[i+1:])
			m.buckets[numberOfBucket] = bucket[:len(bucket)-1]
			return
		}
	}
}

func (m *StringIntMap) Copy() map[string]int {
	out := make(map[string]int)
	for _, bucket := range m.buckets {
		for _, v := range bucket {
			out[v.key] = v.value
		}
	}
	return out
}

func (m *StringIntMap) Exists(key string) bool {
	h := m.Hash(key)
	numberOfBucket := h % uint64(m.size)
	bucket := m.buckets[numberOfBucket]
	for i := range bucket {
		if bucket[i].key == key {
			return true
		}
	}
	return false
}

func (m *StringIntMap) Get(key string) (int, bool) {
	h := m.Hash(key)
	numberOfBucket := h % uint64(m.size)
	bucket := m.buckets[numberOfBucket]
	for i := range bucket {
		if bucket[i].key == key {
			return bucket[i].value, true
		}
	}
	return 0, false
}

func main() {
	b := NewStringIntMap(2)

	b.Add("Apple", 1)
	b.Add("plum", 3)
	b.Add("orange", 4)
	b.Add("New-York city", 48)
	fmt.Printf("%+v\n", b)
	b.Remove("plum")
	fmt.Printf("%+v\n", b)
	a := b.Copy()
	fmt.Println(a)
	d := b.Exists("Apple")
	fmt.Println(d)
	e, Exists := b.Get("orange")
	fmt.Println(e, Exists)
}
