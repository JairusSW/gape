package main

import (
	"fmt"
	"strconv"
	"strings"
)

func stripTOMLComment(s string) string {
	inStr := false
	esc := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if esc {
			esc = false
			continue
		}
		if ch == '\\' && inStr {
			esc = true
			continue
		}
		if ch == '"' {
			inStr = !inStr
		} else if ch == '#' && !inStr {
			return strings.TrimSpace(s[:i])
		}
	}
	return strings.TrimSpace(s)
}

func splitTopLevel(s string, sep byte) []string {
	var parts []string
	depth := 0
	inStr := false
	start := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '"' && (i == 0 || s[i-1] != '\\') {
			inStr = !inStr
		} else if !inStr {
			switch ch {
			case '[', '{':
				depth++
			case ']', '}':
				depth--
			default:
				if ch == sep && depth == 0 {
					parts = append(parts, strings.TrimSpace(s[start:i]))
					start = i + 1
				}
			}
		}
	}
	tail := strings.TrimSpace(s[start:])
	if tail != "" {
		parts = append(parts, tail)
	}
	return parts
}

func parseTOMLValue(s string) any {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		u, err := strconv.Unquote(s)
		if err != nil {
			panic(err)
		}
		return u
	}
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}
		}
		elems := splitTopLevel(inner, ',')
		out := make([]any, 0, len(elems))
		for _, el := range elems {
			if el == "" {
				continue
			}
			out = append(out, parseTOMLValue(el))
		}
		return out
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		m := make(map[string]any)
		if inner == "" {
			return m
		}
		for _, entry := range splitTopLevel(inner, ',') {
			eq := strings.IndexByte(entry, '=')
			if eq < 0 {
				panic("bad inline table entry: " + entry)
			}
			k := strings.TrimSpace(entry[:eq])
			v := parseTOMLValue(entry[eq+1:])
			m[k] = v
		}
		return m
	}
	cleanNum := strings.ReplaceAll(s, "_", "")
	if n, err := strconv.ParseInt(cleanNum, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(cleanNum, 64); err == nil {
		return f
	}
	panic("invalid TOML value: " + s)
}

func ensureTable(root map[string]any, path []string) map[string]any {
	cur := root
	for _, seg := range path {
		next, ok := cur[seg]
		if !ok {
			m := make(map[string]any)
			cur[seg] = m
			cur = m
			continue
		}
		switch t := next.(type) {
		case map[string]any:
			cur = t
		case []map[string]any:
			cur = t[len(t)-1]
		default:
			panic("path conflict at " + seg)
		}
	}
	return cur
}

func ParseTOML(src string) map[string]any {
	root := make(map[string]any)
	cur := root
	for _, raw := range strings.Split(src, "\n") {
		line := stripTOMLComment(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			path := strings.Split(strings.TrimSpace(line[2:len(line)-2]), ".")
			parent := ensureTable(root, path[:len(path)-1])
			key := path[len(path)-1]
			item := make(map[string]any)
			if existing, ok := parent[key]; ok {
				arr := existing.([]map[string]any)
				parent[key] = append(arr, item)
			} else {
				parent[key] = []map[string]any{item}
			}
			cur = item
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			path := strings.Split(strings.TrimSpace(line[1:len(line)-1]), ".")
			cur = ensureTable(root, path)
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			panic("expected key = value: " + line)
		}
		k := strings.TrimSpace(line[:eq])
		v := parseTOMLValue(line[eq+1:])
		cur[k] = v
	}
	return root
}

func main() {
	src := `
title = "GOAPE Config"
enabled = true
ports = [8000, 8001, 8002]

[server]
host = "127.0.0.1"
limit = 1_000
meta = { env = "prod", retries = 3 }

[[workers]]
name = "w1"
threads = 4

[[workers]]
name = "w2"
threads = 8
`
	cfg := ParseTOML(src)
	if cfg["title"] != "GOAPE Config" || cfg["enabled"] != true {
		panic("top-level mismatch")
	}
	ports := cfg["ports"].([]any)
	if len(ports) != 3 || ports[2].(int64) != 8002 {
		panic("ports mismatch")
	}
	srv := cfg["server"].(map[string]any)
	if srv["host"] != "127.0.0.1" || srv["limit"].(int64) != 1000 {
		panic("server mismatch")
	}
	meta := srv["meta"].(map[string]any)
	if meta["env"] != "prod" || meta["retries"].(int64) != 3 {
		panic("inline table mismatch")
	}
	workers := cfg["workers"].([]map[string]any)
	if len(workers) != 2 || workers[0]["name"] != "w1" || workers[1]["threads"].(int64) != 8 {
		panic("array of tables mismatch")
	}

	fmt.Println("OK: projects/p009_toml_parser")
}
