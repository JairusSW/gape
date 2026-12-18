package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

type taskSpec struct {
	id         string
	deps       []string
	maxRetries int
	fn         func(ctx context.Context) error
}

type dagScheduler struct {
	tasks       map[string]*taskSpec
	concurrency int
}

func newDAGScheduler(concurrency int) *dagScheduler {
	return &dagScheduler{
		tasks:       make(map[string]*taskSpec),
		concurrency: concurrency,
	}
}

func (d *dagScheduler) Add(t taskSpec) {
	cp := t
	d.tasks[t.id] = &cp
}

func (d *dagScheduler) validateDAG() error {
	indeg := make(map[string]int, len(d.tasks))
	adj := make(map[string][]string, len(d.tasks))
	for id, t := range d.tasks {
		indeg[id] = len(t.deps)
		for _, dep := range t.deps {
			if _, ok := d.tasks[dep]; !ok {
				return fmt.Errorf("missing dep %q for %q", dep, id)
			}
			adj[dep] = append(adj[dep], id)
		}
	}
	var q []string
	for id, deg := range indeg {
		if deg == 0 {
			q = append(q, id)
		}
	}
	visited := 0
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		visited++
		for _, nxt := range adj[cur] {
			indeg[nxt]--
			if indeg[nxt] == 0 {
				q = append(q, nxt)
			}
		}
	}
	if visited != len(d.tasks) {
		return errors.New("cycle detected in DAG")
	}
	return nil
}

func (d *dagScheduler) Run(parentCtx context.Context) error {
	if err := d.validateDAG(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	remDeps := make(map[string]int, len(d.tasks))
	children := make(map[string][]string, len(d.tasks))
	for id, t := range d.tasks {
		remDeps[id] = len(t.deps)
		for _, dep := range t.deps {
			children[dep] = append(children[dep], id)
		}
	}

	ready := make(chan string, len(d.tasks))
	done := make(chan struct {
		id  string
		err error
	}, len(d.tasks))

	for id, deg := range remDeps {
		if deg == 0 {
			ready <- id
		}
	}

	sem := make(chan struct{}, d.concurrency)
	var wg sync.WaitGroup
	var firstErr error
	var errOnce sync.Once

	launch := func(id string) {
		t := d.tasks[id]
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				done <- struct {
					id  string
					err error
				}{id: id, err: ctx.Err()}
				return
			}
			var err error
			for attempt := 0; attempt <= t.maxRetries; attempt++ {
				if ctx.Err() != nil {
					err = ctx.Err()
					break
				}
				err = t.fn(ctx)
				if err == nil {
					break
				}
			}
			done <- struct {
				id  string
				err error
			}{id: id, err: err}
		}()
	}

	inFlight := 0
	completed := 0
	drainReady := func() {
		for {
			select {
			case id := <-ready:
				if firstErr != nil {
					continue
				}
				inFlight++
				launch(id)
			default:
				return
			}
		}
	}

	drainReady()
	for completed < len(d.tasks) && inFlight > 0 {
		res := <-done
		inFlight--
		completed++
		if res.err != nil {
			errOnce.Do(func() {
				firstErr = res.err
				cancel()
			})
			continue
		}
		for _, ch := range children[res.id] {
			remDeps[ch]--
			if remDeps[ch] == 0 {
				ready <- ch
			}
		}
		drainReady()
	}
	wg.Wait()
	return firstErr
}

func main() {
	sched := newDAGScheduler(2)
	var mu sync.Mutex
	finishOrder := make(map[string]int)
	step := 0
	var active atomic.Int32
	var maxActive atomic.Int32
	var flakyAttempts atomic.Int32

	makeTask := func(id string, failTimes int) func(context.Context) error {
		return func(ctx context.Context) error {
			cur := active.Add(1)
			for {
				prev := maxActive.Load()
				if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
					break
				}
			}
			defer active.Add(-1)

			if failTimes > 0 {
				if int(flakyAttempts.Add(1)) <= failTimes {
					return errors.New("transient error")
				}
			}
			mu.Lock()
			step++
			finishOrder[id] = step
			mu.Unlock()
			return nil
		}
	}

	sched.Add(taskSpec{id: "fetch", fn: makeTask("fetch", 0)})
	sched.Add(taskSpec{id: "parse", deps: []string{"fetch"}, maxRetries: 2, fn: makeTask("parse", 2)})
	sched.Add(taskSpec{id: "enrich", deps: []string{"fetch"}, fn: makeTask("enrich", 0)})
	sched.Add(taskSpec{id: "join", deps: []string{"parse", "enrich"}, fn: makeTask("join", 0)})
	sched.Add(taskSpec{id: "export", deps: []string{"join"}, fn: makeTask("export", 0)})

	if err := sched.Run(context.Background()); err != nil {
		panic(fmt.Sprintf("DAG run failed: %v", err))
	}
	if maxActive.Load() > 2 {
		panic(fmt.Sprintf("concurrency limit violated: %d > 2", maxActive.Load()))
	}
	if flakyAttempts.Load() != 3 {
		panic(fmt.Sprintf("expected 3 attempts on flaky task, got %d", flakyAttempts.Load()))
	}
	// Verify topological order constraints.
	if !(finishOrder["fetch"] < finishOrder["parse"] &&
		finishOrder["fetch"] < finishOrder["enrich"] &&
		finishOrder["parse"] < finishOrder["join"] &&
		finishOrder["enrich"] < finishOrder["join"] &&
		finishOrder["join"] < finishOrder["export"]) {
		panic(fmt.Sprintf("topological order violated: %v", finishOrder))
	}

	// Verify cycle detection.
	cyc := newDAGScheduler(2)
	cyc.Add(taskSpec{id: "a", deps: []string{"b"}, fn: makeTask("a", 0)})
	cyc.Add(taskSpec{id: "b", deps: []string{"a"}, fn: makeTask("b", 0)})
	if err := cyc.Run(context.Background()); err == nil {
		panic("expected cycle error")
	}

	// Verify failure cancels downstream tasks.
	failDAG := newDAGScheduler(2)
	var downstreamRan atomic.Bool
	failDAG.Add(taskSpec{id: "root", fn: func(context.Context) error { return errors.New("boom") }})
	failDAG.Add(taskSpec{id: "child", deps: []string{"root"}, fn: func(context.Context) error {
		downstreamRan.Store(true)
		return nil
	}})
	if err := failDAG.Run(context.Background()); err == nil {
		panic("expected error from failing DAG")
	}
	if downstreamRan.Load() {
		panic("downstream task should not have run after root failed")
	}

	fmt.Println("OK: projects/p040_dag_workflow")
}
