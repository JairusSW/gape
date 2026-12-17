package main
import ("fmt"; "sync")
func main() {
	data := make([]int, 10000)
	for i := range data { data[i] = i + 1 }
	const chunks = 4
	part := make([]int, chunks)
	var wg sync.WaitGroup
	for c := 0; c < chunks; c++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			lo, hi := id*2500, (id+1)*2500
			s := 0
			for _, v := range data[lo:hi] { s += v }
			part[id] = s
		}(c)
	}
	wg.Wait()
	tot := part[0] + part[1] + part[2] + part[3]
	if tot != 50005000 { panic("psum") }
	fmt.Println("OK: concurrency/parallel_sum")
}
