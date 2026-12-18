package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type Backend struct {
	Name    string
	URL     *url.URL
	Proxy   *httputil.ReverseProxy
	healthy atomic.Bool
	hits    atomic.Int64
}

func NewBackend(name, rawURL string) *Backend {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(err)
	}
	b := &Backend{
		Name:  name,
		URL:   u,
		Proxy: httputil.NewSingleHostReverseProxy(u),
	}
	b.healthy.Store(true)
	return b
}

func (b *Backend) IsHealthy() bool {
	return b.healthy.Load()
}

type LoadBalancer struct {
	backends []*Backend
	counter  atomic.Uint64
	client   *http.Client
	mu       sync.RWMutex
	retries  int
}

func NewLoadBalancer(backends []*Backend, retries int) *LoadBalancer {
	return &LoadBalancer{
		backends: backends,
		client:   &http.Client{Timeout: 500 * time.Millisecond},
		retries:  retries,
	}
}

func (lb *LoadBalancer) CheckHealth() {
	lb.mu.RLock()
	list := lb.backends
	lb.mu.RUnlock()

	for _, b := range list {
		resp, err := lb.client.Get(b.URL.String() + "/health")
		if err != nil {
			b.healthy.Store(false)
			continue
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		b.healthy.Store(resp.StatusCode == http.StatusOK)
	}
}

func (lb *LoadBalancer) nextHealthy(skip map[*Backend]bool) *Backend {
	lb.mu.RLock()
	list := lb.backends
	lb.mu.RUnlock()

	n := uint64(len(list))
	if n == 0 {
		return nil
	}
	for i := uint64(0); i < n; i++ {
		idx := (lb.counter.Add(1) - 1) % n
		b := list[idx]
		if b.IsHealthy() && !skip[b] {
			return b
		}
	}
	return nil
}

type statusCapture struct {
	w           http.ResponseWriter
	hdr         http.Header
	code        int
	wroteHeader bool
	buf         []byte
	bufferable  bool
}

func (s *statusCapture) Header() http.Header {
	return s.hdr
}

func (s *statusCapture) WriteHeader(code int) {
	s.code = code
	s.wroteHeader = true
	if code < 500 {
		s.bufferable = false
		dst := s.w.Header()
		for k, vals := range s.hdr {
			for _, v := range vals {
				dst.Add(k, v)
			}
		}
		s.w.WriteHeader(code)
	}
}

func (s *statusCapture) Write(b []byte) (int, error) {
	if !s.wroteHeader {
		s.WriteHeader(http.StatusOK)
	}
	if s.bufferable {
		s.buf = append(s.buf, b...)
		return len(b), nil
	}
	return s.w.Write(b)
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tried := make(map[*Backend]bool)
	attempts := lb.retries + 1
	var lastCode int
	for attempt := 0; attempt < attempts; attempt++ {
		b := lb.nextHealthy(tried)
		if b == nil {
			break
		}
		tried[b] = true
		capW := &statusCapture{w: w, hdr: make(http.Header), code: http.StatusOK, bufferable: true}
		var proxyErr bool
		p := httputil.NewSingleHostReverseProxy(b.URL)
		p.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
			proxyErr = true
			b.healthy.Store(false)
		}
		p.ServeHTTP(capW, r)
		if proxyErr || capW.code >= 500 {
			lastCode = capW.code
			continue
		}
		b.hits.Add(1)
		return
	}
	if lastCode == 0 {
		lastCode = http.StatusServiceUnavailable
	}
	w.WriteHeader(lastCode)
	_, _ = w.Write([]byte("no healthy backends"))
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	var b1Fail, b2HealthDown atomic.Bool

	mkServer := func(name string, failFlag, healthDown *atomic.Bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health" {
				if healthDown != nil && healthDown.Load() {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				w.WriteHeader(http.StatusOK)
				return
			}
			if failFlag != nil && failFlag.Load() {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte("upstream error"))
				return
			}
			w.Header().Set("X-Backend", name)
			_, _ = fmt.Fprintf(w, "ok:%s:%s", name, r.URL.Path)
		}))
	}

	s1 := mkServer("b1", &b1Fail, nil)
	defer s1.Close()
	s2 := mkServer("b2", nil, &b2HealthDown)
	defer s2.Close()
	s3 := mkServer("b3", nil, nil)
	defer s3.Close()

	b1 := NewBackend("b1", s1.URL)
	b2 := NewBackend("b2", s2.URL)
	b3 := NewBackend("b3", s3.URL)

	lb := NewLoadBalancer([]*Backend{b1, b2, b3}, 2)
	proxySrv := httptest.NewServer(lb)
	defer proxySrv.Close()

	// 1. Round-robin across all 3 healthy backends
	seen := map[string]int{}
	for i := 0; i < 6; i++ {
		resp, err := http.Get(proxySrv.URL + "/api/test")
		assert(err == nil && resp.StatusCode == 200, "rr request")
		name := resp.Header.Get("X-Backend")
		seen[name]++
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
	}
	assert(seen["b1"] == 2 && seen["b2"] == 2 && seen["b3"] == 2, "even round-robin")

	// 2. Mark b2 unhealthy via health check
	b2HealthDown.Store(true)
	lb.CheckHealth()
	assert(!b2.IsHealthy() && b1.IsHealthy() && b3.IsHealthy(), "health check status")

	seen = map[string]int{}
	for i := 0; i < 4; i++ {
		resp, err := http.Get(proxySrv.URL + "/after-hc")
		assert(err == nil && resp.StatusCode == 200, "post-hc request")
		seen[resp.Header.Get("X-Backend")]++
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
	}
	assert(seen["b2"] == 0 && seen["b1"] == 2 && seen["b3"] == 2, "unhealthy skipped")

	// 3. Retry on 502 from b1 -> should transparently succeed on b3
	b1Fail.Store(true)
	for i := 0; i < 4; i++ {
		resp, err := http.Get(proxySrv.URL + "/retry")
		assert(err == nil && resp.StatusCode == 200, "retry succeeds")
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		assert(string(body) == "ok:b3:/retry", "retried to b3")
	}

	// 4. Health recovery of b2
	b2HealthDown.Store(false)
	lb.CheckHealth()
	assert(b2.IsHealthy(), "b2 recovered")

	fmt.Println("OK: projects/p056_reverse_proxy")
}
