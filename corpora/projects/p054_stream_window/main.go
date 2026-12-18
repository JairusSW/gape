package main

import (
	"fmt"
	"sort"
)

type streamEvent struct {
	key       string
	eventTime int64
	value     int64
}

type windowResult struct {
	key   string
	start int64
	end   int64
	sum   int64
	count int
}

// 1. Tumbling window engine with watermark & late-event drop.
type tumblingEngine struct {
	size         int64
	maxOutOfOrd  int64
	maxSeenTime  int64
	watermark    int64
	buckets      map[string]map[int64]*windowResult
	emitted      []windowResult
	lateDropped  int
}

func newTumblingEngine(size, maxOutOfOrder int64) *tumblingEngine {
	return &tumblingEngine{
		size:        size,
		maxOutOfOrd: maxOutOfOrder,
		buckets:     make(map[string]map[int64]*windowResult),
	}
}

func (e *tumblingEngine) Ingest(ev streamEvent) {
	if ev.eventTime < e.watermark {
		e.lateDropped++
		return
	}
	if ev.eventTime > e.maxSeenTime {
		e.maxSeenTime = ev.eventTime
		if wm := e.maxSeenTime - e.maxOutOfOrd; wm > e.watermark {
			e.watermark = wm
		}
	}
	wStart := (ev.eventTime / e.size) * e.size
	if e.buckets[ev.key] == nil {
		e.buckets[ev.key] = make(map[int64]*windowResult)
	}
	b := e.buckets[ev.key][wStart]
	if b == nil {
		b = &windowResult{key: ev.key, start: wStart, end: wStart + e.size}
		e.buckets[ev.key][wStart] = b
	}
	b.sum += ev.value
	b.count++
	e.flushClosed(false)
}

func (e *tumblingEngine) flushClosed(all bool) {
	for key, m := range e.buckets {
		for start, res := range m {
			if all || res.end <= e.watermark {
				e.emitted = append(e.emitted, *res)
				delete(m, start)
			}
		}
		if len(m) == 0 {
			delete(e.buckets, key)
		}
	}
}

func (e *tumblingEngine) Close() []windowResult {
	e.flushClosed(true)
	sort.Slice(e.emitted, func(i, j int) bool {
		if e.emitted[i].key != e.emitted[j].key {
			return e.emitted[i].key < e.emitted[j].key
		}
		return e.emitted[i].start < e.emitted[j].start
	})
	return e.emitted
}

// 2. Sliding window aggregator (windowSize, slideStep).
func computeSlidingWindows(events []streamEvent, size, slide int64) []windowResult {
	byKey := make(map[string]map[int64]*windowResult)
	for _, ev := range events {
		if byKey[ev.key] == nil {
			byKey[ev.key] = make(map[int64]*windowResult)
		}
		lastStart := (ev.eventTime / slide) * slide
		for s := lastStart; s > ev.eventTime-size && s >= 0; s -= slide {
			if ev.eventTime >= s && ev.eventTime < s+size {
				w := byKey[ev.key][s]
				if w == nil {
					w = &windowResult{key: ev.key, start: s, end: s + size}
					byKey[ev.key][s] = w
				}
				w.sum += ev.value
				w.count++
			}
		}
	}
	var out []windowResult
	for _, m := range byKey {
		for _, w := range m {
			out = append(out, *w)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].start < out[j].start
	})
	return out
}

// 3. Session window aggregator (merges events separated by <= gap).
func computeSessionWindows(events []streamEvent, gap int64) []windowResult {
	byKey := make(map[string][]streamEvent)
	for _, ev := range events {
		byKey[ev.key] = append(byKey[ev.key], ev)
	}
	var out []windowResult
	for key, evs := range byKey {
		sort.Slice(evs, func(i, j int) bool { return evs[i].eventTime < evs[j].eventTime })
		cur := windowResult{key: key, start: evs[0].eventTime, end: evs[0].eventTime + gap, sum: evs[0].value, count: 1}
		for _, ev := range evs[1:] {
			if ev.eventTime <= cur.end {
				if ev.eventTime+gap > cur.end {
					cur.end = ev.eventTime + gap
				}
				cur.sum += ev.value
				cur.count++
			} else {
				out = append(out, cur)
				cur = windowResult{key: key, start: ev.eventTime, end: ev.eventTime + gap, sum: ev.value, count: 1}
			}
		}
		out = append(out, cur)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].start < out[j].start
	})
	return out
}

func main() {
	// Events with out-of-order arrival and one very late event.
	events := []streamEvent{
		{key: "u1", eventTime: 2, value: 10},
		{key: "u1", eventTime: 8, value: 20},
		{key: "u1", eventTime: 14, value: 30}, // watermark advances to 14-5=9
		{key: "u1", eventTime: 18, value: 40}, // watermark advances to 13 -> [0,10) closes
		{key: "u1", eventTime: 4, value: 999}, // late (< watermark 13) -> dropped!
		{key: "u1", eventTime: 45, value: 50},
	}

	// Tumbling windows of size 10, maxOutOfOrder 5.
	te := newTumblingEngine(10, 5)
	for _, ev := range events {
		te.Ingest(ev)
	}
	tRes := te.Close()
	if te.lateDropped != 1 {
		panic(fmt.Sprintf("expected 1 late event dropped, got %d", te.lateDropped))
	}
	if len(tRes) != 3 || tRes[0].sum != 30 || tRes[1].sum != 70 || tRes[2].sum != 50 {
		panic(fmt.Sprintf("tumbling mismatch: %+v", tRes))
	}

	// Sliding windows (size 10, slide 5) on clean non-late events.
	clean := []streamEvent{
		{key: "u1", eventTime: 2, value: 10},
		{key: "u1", eventTime: 7, value: 20},
		{key: "u1", eventTime: 12, value: 30},
	}
	slRes := computeSlidingWindows(clean, 10, 5)
	// Windows containing events: [0,10): 10+20=30, [5,15): 20+30=50, [10,20): 30
	if len(slRes) != 3 || slRes[0].sum != 30 || slRes[1].sum != 50 || slRes[2].sum != 30 {
		panic(fmt.Sprintf("sliding mismatch: %+v", slRes))
	}

	// Session windows with inactivity gap = 10.
	sessEvents := []streamEvent{
		{key: "u1", eventTime: 1, value: 5},
		{key: "u1", eventTime: 8, value: 10},  // within 1+10=11 -> merges, end=18
		{key: "u1", eventTime: 16, value: 15}, // within 18 -> merges, end=26
		{key: "u1", eventTime: 40, value: 25}, // new session [40, 50]
	}
	sRes := computeSessionWindows(sessEvents, 10)
	if len(sRes) != 2 || sRes[0].sum != 30 || sRes[0].count != 3 || sRes[1].sum != 25 || sRes[1].count != 1 {
		panic(fmt.Sprintf("session mismatch: %+v", sRes))
	}

	fmt.Println("OK: projects/p054_stream_window")
}
