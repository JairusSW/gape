package main

import (
	"fmt"
	"net/url"
	"strings"
)

// ExpandURITemplate supports RFC 6570 Level 3 expressions:
// {var}, {+var}, {#var}, {/var}, {?var1,var2}, {&var1,var2}
func ExpandURITemplate(tmpl string, vars map[string]string) string {
	var out strings.Builder
	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' {
			out.WriteByte(tmpl[i])
			i++
			continue
		}
		end := strings.IndexByte(tmpl[i:], '}')
		if end < 0 {
			panic("unclosed { in URI template")
		}
		expr := tmpl[i+1 : i+end]
		i += end + 1

		op := byte(0)
		if len(expr) > 0 && strings.ContainsRune("+#./;?&", rune(expr[0])) {
			op = expr[0]
			expr = expr[1:]
		}
		names := strings.Split(expr, ",")
		first := true
		for _, name := range names {
			val, ok := vars[name]
			if !ok {
				continue
			}
			prefix := ""
			sep := ","
			named := false
			allowReserved := false
			switch op {
			case '+':
				allowReserved = true
			case '#':
				prefix = "#"
				allowReserved = true
			case '/':
				prefix = "/"
				sep = "/"
			case '.':
				prefix = "."
				sep = "."
			case '?':
				prefix = "?"
				sep = "&"
				named = true
			case '&':
				prefix = "&"
				sep = "&"
				named = true
			}
			if first {
				out.WriteString(prefix)
				first = false
			} else {
				out.WriteString(sep)
			}
			if named {
				out.WriteString(name)
				out.WriteByte('=')
			}
			if allowReserved {
				out.WriteString(val)
			} else {
				out.WriteString(url.PathEscape(val))
			}
		}
	}
	return out.String()
}

type routeNode struct {
	children map[string]*routeNode
	param    *routeNode
	paramKey string
	wild     *routeNode
	wildKey  string
	handler  string
}

type Router struct {
	root *routeNode
}

func NewRouter() *Router {
	return &Router{root: &routeNode{children: make(map[string]*routeNode)}}
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func (r *Router) Add(pattern, handler string) {
	cur := r.root
	for _, seg := range splitPath(pattern) {
		if strings.HasPrefix(seg, "*") {
			if cur.wild == nil {
				cur.wild = &routeNode{children: make(map[string]*routeNode), wildKey: seg[1:]}
			}
			cur = cur.wild
			break
		}
		if strings.HasPrefix(seg, ":") {
			if cur.param == nil {
				cur.param = &routeNode{children: make(map[string]*routeNode), paramKey: seg[1:]}
			}
			cur = cur.param
			continue
		}
		next, ok := cur.children[seg]
		if !ok {
			next = &routeNode{children: make(map[string]*routeNode)}
			cur.children[seg] = next
		}
		cur = next
	}
	cur.handler = handler
}

func (r *Router) Match(path string) (string, map[string]string, bool) {
	segs := splitPath(path)
	params := make(map[string]string)

	var dfs func(*routeNode, int) (string, bool)
	dfs = func(n *routeNode, idx int) (string, bool) {
		if idx == len(segs) {
			if n.handler != "" {
				return n.handler, true
			}
			return "", false
		}
		seg := segs[idx]
		if child, ok := n.children[seg]; ok {
			if h, ok2 := dfs(child, idx+1); ok2 {
				return h, true
			}
		}
		if n.param != nil {
			params[n.param.paramKey] = seg
			if h, ok2 := dfs(n.param, idx+1); ok2 {
				return h, true
			}
			delete(params, n.param.paramKey)
		}
		if n.wild != nil && n.wild.handler != "" {
			params[n.wild.wildKey] = strings.Join(segs[idx:], "/")
			return n.wild.handler, true
		}
		return "", false
	}

	h, ok := dfs(r.root, 0)
	return h, params, ok
}

func main() {
	vars := map[string]string{
		"ver":  "v2",
		"user": "ada lovelace",
		"q":    "go",
		"page": "3",
		"path": "a/b/c",
	}
	u1 := ExpandURITemplate("https://api.example.com{/ver}/users/{user}{?q,page}", vars)
	want1 := "https://api.example.com/v2/users/ada%20lovelace?q=go&page=3"
	if u1 != want1 {
		panic(fmt.Sprintf("uri1 = %q, want %q", u1, want1))
	}
	u2 := ExpandURITemplate("https://cdn.example.com/{+path}{#ver}", vars)
	if u2 != "https://cdn.example.com/a/b/c#v2" {
		panic("uri2 = " + u2)
	}

	rt := NewRouter()
	rt.Add("/api/users/:id/posts/:postId", "getPost")
	rt.Add("/api/users/me", "getMe")
	rt.Add("/files/*filepath", "serveFile")

	h, p, ok := rt.Match("/api/users/me")
	if !ok || h != "getMe" || len(p) != 0 {
		panic(fmt.Sprintf("static precedence failed: %v %v %v", h, p, ok))
	}
	h, p, ok = rt.Match("/api/users/42/posts/99")
	if !ok || h != "getPost" || p["id"] != "42" || p["postId"] != "99" {
		panic(fmt.Sprintf("param match failed: %v %v %v", h, p, ok))
	}
	h, p, ok = rt.Match("/files/docs/2025/report.pdf")
	if !ok || h != "serveFile" || p["filepath"] != "docs/2025/report.pdf" {
		panic(fmt.Sprintf("wildcard match failed: %v %v %v", h, p, ok))
	}

	fmt.Println("OK: projects/p026_uri_template")
}
