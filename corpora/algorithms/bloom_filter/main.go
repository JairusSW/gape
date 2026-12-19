package main
import ("fmt"; "hash/fnv")
type Bloom struct{ bits [64]uint64 }
func (b *Bloom) hash(s string, seed uint64) uint64 {
	h := fnv.New64a(); h.Write([]byte(s)); return (h.Sum64() ^ seed*0x9e3779b97f4a7c15) % (64 * 64)
}
func (b *Bloom) Add(s string) {
	for i := uint64(1); i <= 3; i++ { p := b.hash(s, i); b.bits[p/64] |= 1 << (p % 64) }
}
func (b *Bloom) MightHave(s string) bool {
	for i := uint64(1); i <= 3; i++ { p := b.hash(s, i); if b.bits[p/64]&(1<<(p%64)) == 0 { return false } }
	return true
}
func main() {
	var bf Bloom
	bf.Add("go-ape"); bf.Add("portable")
	if !bf.MightHave("go-ape") || !bf.MightHave("portable") { panic("bloom") }
	fmt.Println("OK: algorithms/bloom_filter")
}
