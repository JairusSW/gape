package main
import ("container/list"; "fmt")
type entry struct{ k, v int }
type LRU struct{ cap int; ll *list.List; m map[int]*list.Element }
func (c *LRU) Put(k, v int) {
	if e, ok := c.m[k]; ok { e.Value = entry{k, v}; c.ll.MoveToFront(e); return }
	if c.ll.Len() == c.cap {
		b := c.ll.Back(); delete(c.m, b.Value.(entry).k); c.ll.Remove(b)
	}
	c.m[k] = c.ll.PushFront(entry{k, v})
}
func (c *LRU) Get(k int) (int, bool) {
	if e, ok := c.m[k]; ok { c.ll.MoveToFront(e); return e.Value.(entry).v, true }
	return 0, false
}
func main() {
	c := &LRU{cap: 2, ll: list.New(), m: map[int]*list.Element{}}
	c.Put(1, 10); c.Put(2, 20); c.Get(1); c.Put(3, 30)
	if _, ok := c.Get(2); ok { panic("evict") }
	if v, ok := c.Get(1); !ok || v != 10 { panic("hit") }
	fmt.Println("OK: algorithms/lru_cache")
}
