package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
)

type SSEEvent struct {
	ID    int64
	Event string
	Data  string
}

type SSEHub struct {
	mu      sync.Mutex
	nextID  int64
	history []SSEEvent
	clients map[chan SSEEvent]struct{}
}

func NewSSEHub() *SSEHub {
	return &SSEHub{clients: make(map[chan SSEEvent]struct{})}
}

func (h *SSEHub) Publish(eventType, data string) SSEEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.nextID++
	ev := SSEEvent{ID: h.nextID, Event: eventType, Data: data}
	h.history = append(h.history, ev)
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
		}
	}
	return ev
}

func (h *SSEHub) subscribe(lastID int64) (chan SSEEvent, []SSEEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan SSEEvent, 32)
	var replay []SSEEvent
	if lastID > 0 {
		for _, ev := range h.history {
			if ev.ID > lastID {
				replay = append(replay, ev)
			}
		}
	}
	h.clients[ch] = struct{}{}
	return ch, replay
}

func (h *SSEHub) unsubscribe(ch chan SSEEvent) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func writeSSEEvent(w http.ResponseWriter, flusher http.Flusher, ev SSEEvent) {
	_, _ = fmt.Fprintf(w, "id: %d\n", ev.ID)
	if ev.Event != "" {
		_, _ = fmt.Fprintf(w, "event: %s\n", ev.Event)
	}
	for _, line := range strings.Split(ev.Data, "\n") {
		_, _ = fmt.Fprintf(w, "data: %s\n", line)
	}
	_, _ = fmt.Fprint(w, "\n")
	flusher.Flush()
}

func (h *SSEHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	var lastID int64
	if raw := r.Header.Get("Last-Event-ID"); raw != "" {
		lastID, _ = strconv.ParseInt(raw, 10, 64)
	}

	ch, replay := h.subscribe(lastID)
	defer h.unsubscribe(ch)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	for _, ev := range replay {
		writeSSEEvent(w, flusher, ev)
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			writeSSEEvent(w, flusher, ev)
		}
	}
}

func readSSEEvent(sc *bufio.Scanner) (SSEEvent, error) {
	var ev SSEEvent
	var dataLines []string
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			if len(dataLines) > 0 || ev.ID != 0 || ev.Event != "" {
				ev.Data = strings.Join(dataLines, "\n")
				return ev, nil
			}
			continue
		}
		if strings.HasPrefix(line, "id:") {
			ev.ID, _ = strconv.ParseInt(strings.TrimSpace(line[3:]), 10, 64)
		} else if strings.HasPrefix(line, "event:") {
			ev.Event = strings.TrimSpace(line[6:])
		} else if strings.HasPrefix(line, "data:") {
			val := line[5:]
			if strings.HasPrefix(val, " ") {
				val = val[1:]
			}
			dataLines = append(dataLines, val)
		}
	}
	if err := sc.Err(); err != nil {
		return SSEEvent{}, err
	}
	return SSEEvent{}, fmt.Errorf("stream closed")
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	hub := NewSSEHub()
	srv := httptest.NewServer(hub)
	defer srv.Close()

	// 1. Live client subscribes
	resp1, err := http.Get(srv.URL + "/events")
	assert(err == nil && resp1.StatusCode == 200, "connect client 1")
	assert(resp1.Header.Get("Content-Type") == "text/event-stream", "sse content-type")
	sc1 := bufio.NewScanner(resp1.Body)

	// Publish 3 events (including multi-line data)
	hub.Publish("notice", "first")
	hub.Publish("update", "line1\nline2")
	hub.Publish("notice", "third")

	e1, err := readSSEEvent(sc1)
	assert(err == nil && e1.ID == 1 && e1.Event == "notice" && e1.Data == "first", "c1 event 1")
	e2, err := readSSEEvent(sc1)
	assert(err == nil && e2.ID == 2 && e2.Event == "update" && e2.Data == "line1\nline2", "c1 multiline event 2")
	e3, err := readSSEEvent(sc1)
	assert(err == nil && e3.ID == 3 && e3.Data == "third", "c1 event 3")

	// Close client 1
	_ = resp1.Body.Close()

	// Publish 2 events while no client is connected
	hub.Publish("metric", "cpu=42")
	hub.Publish("metric", "mem=64")

	// 2. Client 2 reconnects with Last-Event-ID: 2 -> must replay 3, 4, 5 then get live 6
	req2, _ := http.NewRequest(http.MethodGet, srv.URL+"/events", nil)
	req2.Header.Set("Last-Event-ID", "2")
	resp2, err := http.DefaultClient.Do(req2)
	assert(err == nil && resp2.StatusCode == 200, "connect client 2")
	sc2 := bufio.NewScanner(resp2.Body)

	for _, want := range []struct {
		id   int64
		data string
	}{
		{3, "third"},
		{4, "cpu=42"},
		{5, "mem=64"},
	} {
		ev, err := readSSEEvent(sc2)
		assert(err == nil && ev.ID == want.id && ev.Data == want.data, fmt.Sprintf("replay id=%d", want.id))
	}

	// Now publish live event 6 and verify Client 2 receives it
	hub.Publish("done", "final")
	e6, err := readSSEEvent(sc2)
	assert(err == nil && e6.ID == 6 && e6.Event == "done" && e6.Data == "final", "live event 6")
	_ = resp2.Body.Close()

	fmt.Println("OK: projects/p081_http_sse_hub")
}
