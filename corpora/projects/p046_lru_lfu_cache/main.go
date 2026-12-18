package main

import (
	"container/list"
	"fmt"
)

// Generic O(1) LRU cache with logical-clock TTL eviction.
type lruEntry[K comparable, V any] struct {
	key       K
	val       V
	expiresAt int64
}

type lruCache[K comparable, V any] struct {
	cap    int
	clock  *int64
	items  map[K]*list.Element
	order  *list.List
	hits   int
	misses int
}

func newLRUCache[K comparable, V any](cap int, clock *int64) *lruCache[K, V] {
	return &lruCache[K, V]{
		cap:   cap,
		clock: clock,
		items: make(map[K]*list.Element, cap),
		order: list.New(),
	}
}

func (c *lruCache[K, V]) Put(key K, val V, ttl int64) {
	exp := int64(0)
	if ttl > 0 {
		exp = *c.clock + ttl
	}
	if el, ok := c.items[key]; ok {
		ent := el.Value.(*lruEntry[K, V])
		ent.val = val
		ent.expiresAt = exp
		c.order.MoveToFront(el)
		return
	}
	if len(c.items) >= c.cap {
		back := c.order.Back()
		if back != nil {
			ent := back.Value.(*lruEntry[K, V])
			delete(c.items, ent.key)
			c.order.Remove(back)
		}
	}
	el := c.order.PushFront(&lruEntry[K, V]{key: key, val: val, expiresAt: exp})
	c.items[key] = el
}

func (c *lruCache[K, V]) Get(key K) (V, bool) {
	var zero V
	el, ok := c.items[key]
	if !ok {
		c.misses++
		return zero, false
	}
	ent := el.Value.(*lruEntry[K, V])
	if ent.expiresAt > 0 && *c.clock >= ent.expiresAt {
		delete(c.items, key)
		c.order.Remove(el)
		c.misses++
		return zero, false
	}
	c.order.MoveToFront(el)
	c.hits++
	return ent.val, true
}

// Generic O(1) LFU cache with frequency buckets and LRU tie-breaking.
type lfuEntry[K comparable, V any] struct {
	key  K
	val  V
	freq int
}

type lfuCache[K comparable, V any] struct {
	cap     int
	minFreq int
	items   map[K]*list.Element
	freqs   map[int]*list.List
	hits    int
	misses  int
}

func newLFUCache[K comparable, V any](cap int) *lfuCache[K, V] {
	return &lfuCache[K, V]{
		cap:   cap,
		items: make(map[K]*list.Element, cap),
		freqs: make(map[int]*list.List),
	}
}

func (c *lfuCache[K, V]) touch(el *list.Element) {
	ent := el.Value.(*lfuEntry[K, V])
	oldFreq := ent.freq
	oldList := c.freqs[oldFreq]
	oldList.Remove(el)
	if oldList.Len() == 0 {
		delete(c.freqs, oldFreq)
		if c.minFreq == oldFreq {
			c.minFreq++
		}
	}
	ent.freq++
	if c.freqs[ent.freq] == nil {
		c.freqs[ent.freq] = list.New()
	}
	c.items[ent.key] = c.freqs[ent.freq].PushFront(ent)
}

func (c *lfuCache[K, V]) Get(key K) (V, bool) {
	var zero V
	el, ok := c.items[key]
	if !ok {
		c.misses++
		return zero, false
	}
	c.touch(el)
	c.hits++
	return el.Value.(*lfuEntry[K, V]).val, true
}

func (c *lfuCache[K, V]) Put(key K, val V) {
	if c.cap <= 0 {
		return
	}
	if el, ok := c.items[key]; ok {
		el.Value.(*lfuEntry[K, V]).val = val
		c.touch(el)
		return
	}
	if len(c.items) >= c.cap {
		minList := c.freqs[c.minFreq]
		evictEl := minList.Back()
		evictEnt := evictEl.Value.(*lfuEntry[K, V])
		minList.Remove(evictEl)
		delete(c.items, evictEnt.key)
		if minList.Len() == 0 {
			delete(c.freqs, c.minFreq)
		}
	}
	c.minFreq = 1
	if c.freqs[1] == nil {
		c.freqs[1] = list.New()
	}
	c.items[key] = c.freqs[1].PushFront(&lfuEntry[K, V]{key: key, val: val, freq: 1})
}

func main() {
	var now int64 = 100
	lru := newLRUCache[string, int](3, &now)
	lru.Put("a", 1, 50)
	lru.Put("b", 2, 0)
	lru.Put("c", 3, 0)
	if v, ok := lru.Get("a"); !ok || v != 1 {
		panic("lru get a failed")
	}
	// 'b' is now least recently used; inserting 'd' evicts 'b'.
	lru.Put("d", 4, 0)
	if _, ok := lru.Get("b"); ok {
		panic("b should have been evicted")
	}
	// Advance clock past 'a' TTL (100+50=150).
	now = 160
	if _, ok := lru.Get("a"); ok {
		panic("a should have expired via TTL")
	}

	// LFU frequency retention vs scan resistance.
	lfu := newLFUCache[int, int](4)
	for _, k := range []int{1, 2, 3, 4} {
		lfu.Put(k, k*10)
	}
	// Make keys 1 and 2 hot.
	for i := 0; i < 10; i++ {
		lfu.Get(1)
		lfu.Get(2)
	}
	// Scan through 100 cold keys; hot keys 1 and 2 must remain cached!
	for k := 100; k < 200; k++ {
		lfu.Put(k, k)
	}
	if v, ok := lfu.Get(1); !ok || v != 10 {
		panic("hot key 1 was wrongly evicted from LFU")
	}
	if v, ok := lfu.Get(2); !ok || v != 20 {
		panic("hot key 2 was wrongly evicted from LFU")
	}

	// Hit-rate check on Zipf-like repeated workload.
	hotLFU := newLFUCache[int, int](8)
	for i := 0; i < 200; i++ {
		k := i % 6 // working set fits in cache
		if _, ok := hotLFU.Get(k); !ok {
			hotLFU.Put(k, k)
		}
	}
	hitRate := float64(hotLFU.hits) / float64(hotLFU.hits+hotLFU.misses)
	if hitRate < 0.95 {
		panic(fmt.Sprintf("expected >95%% hit rate, got %.2f%%", hitRate*100))
	}

	fmt.Println("OK: projects/p046_lru_lfu_cache")
}
