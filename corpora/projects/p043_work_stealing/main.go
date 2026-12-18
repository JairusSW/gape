package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

type taskFn func(workerID int)

type workDeque struct {
	mu    sync.Mutex
	items []taskFn
}

func (d *workDeque) pushBottom(t taskFn) {
	d.mu.Lock()
	d.items = append(d.items, t)
	d.mu.Unlock()
}

func (d *workDeque) popBottom() (taskFn, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := len(d.items)
	if n == 0 {
		return nil, false
	}
	t := d.items[n-1]
	d.items = d.items[:n-1]
	return t, true
}

func (d *workDeque) stealTop() (taskFn, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.items) == 0 {
		return nil, false
	}
	t := d.items[0]
	d.items = d.items[1:]
	return t, true
}

type wsPool struct {
	deques   []*workDeque
	numW     int
	pending  atomic.Int64
	steals   atomic.Int64
	executed atomic.Int64
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

func newWSPool(numWorkers int) *wsPool {
	p := &wsPool{
		deques: make([]*workDeque, numWorkers),
		numW:   numWorkers,
		stopCh: make(chan struct{}),
	}
	for i := 0; i < numWorkers; i++ {
		p.deques[i] = &workDeque{}
	}
	for i := 0; i < numWorkers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	return p
}

func (p *wsPool) Submit(workerHint int, fn taskFn) {
	p.pending.Add(1)
	if workerHint < 0 || workerHint >= p.numW {
		workerHint = 0
	}
	p.deques[workerHint].pushBottom(fn)
}

func (p *wsPool) worker(id int) {
	defer p.wg.Done()
	for {
		if t, ok := p.deques[id].popBottom(); ok {
			t(id)
			p.executed.Add(1)
			p.pending.Add(-1)
			continue
		}
		// Try stealing from other workers.
		stolen := false
		for off := 1; off < p.numW; off++ {
			victim := (id + off) % p.numW
			if t, ok := p.deques[victim].stealTop(); ok {
				p.steals.Add(1)
				t(id)
				p.executed.Add(1)
				p.pending.Add(-1)
				stolen = true
				break
			}
		}
		if stolen {
			continue
		}
		select {
		case <-p.stopCh:
			if p.pending.Load() == 0 {
				return
			}
		default:
			runtime.Gosched()
		}
	}
}

func (p *wsPool) Shutdown() {
	close(p.stopCh)
	p.wg.Wait()
}

// Parallel divide-and-conquer sum of array using the work-stealing pool.
func parallelSum(pool *wsPool, data []int64, cutoff int) int64 {
	var total atomic.Int64
	var wg sync.WaitGroup

	var split func(workerID int, slice []int64)
	split = func(workerID int, slice []int64) {
		defer wg.Done()
		if len(slice) <= cutoff {
			var s int64
			for _, v := range slice {
				s += v
			}
			total.Add(s)
			return
		}
		mid := len(slice) / 2
		left, right := slice[:mid], slice[mid:]
		wg.Add(2)
		pool.Submit(workerID, func(wid int) { split(wid, left) })
		pool.Submit(workerID, func(wid int) { split(wid, right) })
	}

	wg.Add(1)
	pool.Submit(0, func(wid int) { split(wid, data) })
	wg.Wait()
	return total.Load()
}

func main() {
	const N = 20000
	data := make([]int64, N)
	var want int64
	for i := 0; i < N; i++ {
		data[i] = int64(i + 1)
		want += int64(i + 1)
	}

	pool := newWSPool(4)
	got := parallelSum(pool, data, 128)
	pool.Shutdown()

	if got != want {
		panic(fmt.Sprintf("parallelSum mismatch: got %d want %d", got, want))
	}
	if pool.executed.Load() < 100 {
		panic(fmt.Sprintf("expected many divide-and-conquer tasks, got %d", pool.executed.Load()))
	}
	if pool.steals.Load() == 0 {
		panic("expected work stealing to occur across workers")
	}

	fmt.Println("OK: projects/p043_work_stealing")
}
