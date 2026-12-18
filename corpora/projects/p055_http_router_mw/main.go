package main

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

type ctxKey struct{}

type Params map[string]string

func GetParams(r *http.Request) Params {
	if p, ok := r.Context().Value(ctxKey{}).(Params); ok {
		return p
	}
	return nil
}

type node struct {
	segment  string
	param    string
	wildcard string
	children map[string]*node
	paramCh  *node
	wildCh   *node
	handlers map[string]http.HandlerFunc
}

func newNode(seg string) *node {
	return &node{
		segment:  seg,
		children: make(map[string]*node),
		handlers: make(map[string]http.HandlerFunc),
	}
}

type Router struct {
	root        *node
	middlewares []func(http.Handler) http.Handler
}

func NewRouter() *Router {
	return &Router{root: newNode("")}
}

func (r *Router) Use(mw func(http.Handler) http.Handler) {
	r.middlewares = append(r.middlewares, mw)
}

func (r *Router) Handle(method, pattern string, h http.HandlerFunc) {
	segs := splitPath(pattern)
	cur := r.root
	for _, seg := range segs {
		if strings.HasPrefix(seg, ":") {
			if cur.paramCh == nil {
				cur.paramCh = newNode(seg)
				cur.paramCh.param = seg[1:]
			}
			cur = cur.paramCh
		} else if strings.HasPrefix(seg, "*") {
			if cur.wildCh == nil {
				cur.wildCh = newNode(seg)
				cur.wildCh.wildcard = seg[1:]
			}
			cur = cur.wildCh
			break
		} else {
			ch, ok := cur.children[seg]
			if !ok {
				ch = newNode(seg)
				cur.children[seg] = ch
			}
			cur = ch
		}
	}
	cur.handlers[method] = h
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func (r *Router) match(segs []string) (*node, Params) {
	params := make(Params)
	cur := r.root
	for i, seg := range segs {
		if ch, ok := cur.children[seg]; ok {
			cur = ch
			continue
		}
		if cur.paramCh != nil {
			params[cur.paramCh.param] = seg
			cur = cur.paramCh
			continue
		}
		if cur.wildCh != nil {
			params[cur.wildCh.wildcard] = strings.Join(segs[i:], "/")
			return cur.wildCh, params
		}
		return nil, nil
	}
	return cur, params
}

func (r *Router) serveRoute(w http.ResponseWriter, req *http.Request) {
	n, params := r.match(splitPath(req.URL.Path))
	if n == nil || len(n.handlers) == 0 {
		http.NotFound(w, req)
		return
	}
	h, ok := n.handlers[req.Method]
	if !ok {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("method not allowed"))
		return
	}
	ctx := context.WithValue(req.Context(), ctxKey{}, params)
	h(w, req.WithContext(ctx))
}

func (r *Router) Handler() http.Handler {
	var h http.Handler = http.HandlerFunc(r.serveRoute)
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		h = r.middlewares[i](h)
	}
	return h
}

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("X-Recovered", "true")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = fmt.Fprintf(w, "internal error: %v", rec)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func CORSMiddleware(allowOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gw *gzip.Writer
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	return g.gw.Write(b)
}

func GzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")
		gw := gzip.NewWriter(w)
		defer gw.Close()
		next.ServeHTTP(&gzipResponseWriter{ResponseWriter: w, gw: gw}, r)
	})
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	router := NewRouter()
	router.Use(RecoverMiddleware)
	router.Use(CORSMiddleware("https://example.com"))
	router.Use(GzipMiddleware)

	router.Handle(http.MethodGet, "/users/:id/posts/:postId", func(w http.ResponseWriter, r *http.Request) {
		p := GetParams(r)
		_, _ = fmt.Fprintf(w, "user=%s post=%s", p["id"], p["postId"])
	})
	router.Handle(http.MethodGet, "/files/*filepath", func(w http.ResponseWriter, r *http.Request) {
		p := GetParams(r)
		_, _ = fmt.Fprintf(w, "file=%s", p["filepath"])
	})
	router.Handle(http.MethodGet, "/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	srv := httptest.NewServer(router.Handler())
	defer srv.Close()

	// Disable automatic gzip so we can inspect Content-Encoding ourselves.
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}

	// 1. Radix params + gzip response
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/users/42/posts/99", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := client.Do(req)
	assert(err == nil && resp.StatusCode == 200, "params route")
	assert(resp.Header.Get("Content-Encoding") == "gzip", "gzip header")
	assert(resp.Header.Get("Access-Control-Allow-Origin") == "https://example.com", "cors header")
	gr, err := gzip.NewReader(resp.Body)
	assert(err == nil, "gzip reader")
	body, _ := io.ReadAll(gr)
	_ = gr.Close()
	_ = resp.Body.Close()
	assert(string(body) == "user=42 post=99", "params body mismatch: "+string(body))

	// 2. Wildcard route without gzip
	resp, err = client.Get(srv.URL + "/files/a/b/c.txt")
	assert(err == nil && resp.StatusCode == 200, "wildcard route")
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	assert(string(body) == "file=a/b/c.txt", "wildcard body")

	// 3. Method not allowed
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/users/1/posts/2", nil)
	resp, err = client.Do(req)
	assert(err == nil && resp.StatusCode == http.StatusMethodNotAllowed, "405 status")
	_ = resp.Body.Close()

	// 4. 404 Not Found
	resp, err = client.Get(srv.URL + "/unknown/path")
	assert(err == nil && resp.StatusCode == http.StatusNotFound, "404 status")
	_ = resp.Body.Close()

	// 5. CORS preflight
	req, _ = http.NewRequest(http.MethodOptions, srv.URL+"/users/1/posts/2", nil)
	resp, err = client.Do(req)
	assert(err == nil && resp.StatusCode == http.StatusNoContent, "cors preflight 204")
	assert(strings.Contains(resp.Header.Get("Access-Control-Allow-Methods"), "DELETE"), "cors methods")
	_ = resp.Body.Close()

	// 6. Panic recovery
	resp, err = client.Get(srv.URL + "/panic")
	assert(err == nil && resp.StatusCode == http.StatusInternalServerError, "panic 500")
	assert(resp.Header.Get("X-Recovered") == "true", "recovered header")
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	assert(strings.Contains(string(body), "boom"), "panic body")

	fmt.Println("OK: projects/p055_http_router_mw")
}
