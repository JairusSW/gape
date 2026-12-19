package main
import "fmt"
type Trie struct{ ch [26]*Trie; end bool }
func (t *Trie) Insert(s string) {
	cur := t
	for _, c := range s {
		i := c - 'a'
		if cur.ch[i] == nil { cur.ch[i] = &Trie{} }
		cur = cur.ch[i]
	}
	cur.end = true
}
func (t *Trie) Has(s string) bool {
	cur := t
	for _, c := range s {
		cur = cur.ch[c-'a']
		if cur == nil { return false }
	}
	return cur.end
}
func main() {
	tr := &Trie{}
	for _, w := range []string{"go", "goape", "ape", "apple"} { tr.Insert(w) }
	if !tr.Has("goape") || tr.Has("gap") || !tr.Has("apple") { panic("trie") }
	fmt.Println("OK: algorithms/trie")
}
