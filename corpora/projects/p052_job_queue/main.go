package main

import (
	"container/heap"
	"fmt"
)

type job struct {
	id         string
	priority   int   // lower value = higher priority
	runAt      int64 // earliest logical timestamp when job is visible
	attempts   int
	maxRetries int
	payload    string
	seq        uint64
}

type jobHeap []*job

func (h jobHeap) Len() int { return len(h) }
func (h jobHeap) Less(i, j int) bool {
	if h[i].runAt != h[j].runAt {
		return h[i].runAt < h[j].runAt
	}
	if h[i].priority != h[j].priority {
		return h[i].priority < h[j].priority
	}
	return h[i].seq < h[j].seq
}
func (h jobHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *jobHeap) Push(x any)   { *h = append(*h, x.(*job)) }
func (h *jobHeap) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

type readyHeap []*job

func (h readyHeap) Len() int { return len(h) }
func (h readyHeap) Less(i, j int) bool {
	if h[i].priority != h[j].priority {
		return h[i].priority < h[j].priority
	}
	return h[i].seq < h[j].seq
}
func (h readyHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *readyHeap) Push(x any)   { *h = append(*h, x.(*job)) }
func (h *readyHeap) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

type inflightJob struct {
	j          *job
	visibleAt  int64
}

type jobQueue struct {
	clock    int64
	seq      uint64
	delayed  jobHeap
	ready    readyHeap
	inflight map[string]inflightJob
	dlq      []*job
	acked    []string
}

func newJobQueue() *jobQueue {
	return &jobQueue{inflight: make(map[string]inflightJob)}
}

func (q *jobQueue) Enqueue(id string, priority int, delay int64, maxRetries int, payload string) {
	q.seq++
	j := &job{
		id:         id,
		priority:   priority,
		runAt:      q.clock + delay,
		maxRetries: maxRetries,
		payload:    payload,
		seq:        q.seq,
	}
	if delay <= 0 {
		heap.Push(&q.ready, j)
	} else {
		heap.Push(&q.delayed, j)
	}
}

func (q *jobQueue) Advance(delta int64) {
	q.clock += delta
	q.promote()
}

func (q *jobQueue) promote() {
	// Move due delayed jobs to ready heap.
	for q.delayed.Len() > 0 && q.delayed[0].runAt <= q.clock {
		j := heap.Pop(&q.delayed).(*job)
		heap.Push(&q.ready, j)
	}
	// Reclaim expired in-flight jobs (visibility timeout exceeded).
	for id, inf := range q.inflight {
		if q.clock >= inf.visibleAt {
			delete(q.inflight, id)
			if inf.j.attempts > inf.j.maxRetries {
				q.dlq = append(q.dlq, inf.j)
			} else {
				heap.Push(&q.ready, inf.j)
			}
		}
	}
}

func (q *jobQueue) Dequeue(visTimeout int64) (*job, bool) {
	q.promote()
	if q.ready.Len() == 0 {
		return nil, false
	}
	j := heap.Pop(&q.ready).(*job)
	j.attempts++
	q.inflight[j.id] = inflightJob{j: j, visibleAt: q.clock + visTimeout}
	return j, true
}

func (q *jobQueue) Ack(id string) bool {
	if _, ok := q.inflight[id]; !ok {
		return false
	}
	delete(q.inflight, id)
	q.acked = append(q.acked, id)
	return true
}

func (q *jobQueue) Nack(id string, backoff int64) {
	inf, ok := q.inflight[id]
	if !ok {
		return
	}
	delete(q.inflight, id)
	if inf.j.attempts > inf.j.maxRetries {
		q.dlq = append(q.dlq, inf.j)
		return
	}
	inf.j.runAt = q.clock + backoff
	heap.Push(&q.delayed, inf.j)
}

func main() {
	q := newJobQueue()

	// Enqueue jobs with different priorities and delays.
	q.Enqueue("low", 10, 0, 1, "low-prio")
	q.Enqueue("high", 1, 0, 1, "high-prio")
	q.Enqueue("mid", 5, 0, 1, "mid-prio")
	q.Enqueue("delayed", 0, 100, 1, "delayed-urgent")
	q.Enqueue("poison", 2, 0, 1, "always-fails")

	// Dequeue order must follow priority: high(1), poison(2), mid(5), low(10).
	j1, ok := q.Dequeue(30)
	if !ok || j1.id != "high" {
		panic("expected high first")
	}
	q.Ack(j1.id)

	// Poison job fails twice -> lands in DLQ (maxRetries=1 -> 2 attempts total).
	jp, _ := q.Dequeue(30)
	if jp.id != "poison" {
		panic("expected poison second")
	}
	q.Nack(jp.id, 10) // attempt 1 failed, retry after 10 ticks
	q.Advance(10)
	jp2, ok := q.Dequeue(30)
	if !ok || jp2.id != "poison" || jp2.attempts != 2 {
		panic("expected poison retry")
	}
	q.Nack(jp2.id, 10) // attempt 2 > maxRetries(1) -> DLQ
	if len(q.dlq) != 1 || q.dlq[0].id != "poison" {
		panic("poison job did not reach DLQ")
	}

	// Simulate worker crash on "mid" (no Ack, visibility timeout expires).
	jm, _ := q.Dequeue(20)
	if jm.id != "mid" {
		panic("expected mid")
	}
	q.Advance(25) // exceeds visibility timeout 20 -> "mid" reclaimed
	jm2, ok := q.Dequeue(20)
	if !ok || jm2.id != "mid" || jm2.attempts != 2 {
		panic("mid was not reclaimed after visibility timeout")
	}
	q.Ack(jm2.id)

	// Advance to tick 100 -> "delayed" (priority 0) becomes ready ahead of "low" (priority 10).
	q.Advance(70)
	jd, ok := q.Dequeue(20)
	if !ok || jd.id != "delayed" {
		panic(fmt.Sprintf("expected delayed job at tick %d, got %v", q.clock, jd))
	}
	q.Ack(jd.id)

	jl, ok := q.Dequeue(20)
	if !ok || jl.id != "low" {
		panic("expected low last")
	}
	q.Ack(jl.id)

	if len(q.acked) != 4 || len(q.dlq) != 1 {
		panic("final queue counts mismatch")
	}

	fmt.Println("OK: projects/p052_job_queue")
}
