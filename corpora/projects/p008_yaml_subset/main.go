package main

import (
	"fmt"
	"strconv"
	"strings"
)

type yLine struct {
	indent int
	text   string
}

func stripComment(s string) string {
	inQuote := false
	for i := 0; i < len(s); i++ {
		if s[i] == '"' {
			inQuote = !inQuote
		} else if s[i] == '#' && !inQuote {
			return strings.TrimRight(s[:i], " \t")
		}
	}
	return strings.TrimRight(s, " \t")
}

func preprocessYAML(src string) []yLine {
	var lines []yLine
	for _, raw := range strings.Split(src, "\n") {
		clean := stripComment(raw)
		trimmed := strings.TrimLeft(clean, " ")
		if trimmed == "" {
			continue
		}
		lines = append(lines, yLine{indent: len(clean) - len(trimmed), text: trimmed})
	}
	return lines
}

func parseScalar(s string) any {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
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
	if s == "null" || s == "~" {
		return nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

func parseBlock(lines []yLine, idx *int, minIndent int) any {
	if *idx >= len(lines) {
		return nil
	}
	if strings.HasPrefix(lines[*idx].text, "- ") || lines[*idx].text == "-" {
		return parseSeq(lines, idx, lines[*idx].indent)
	}
	return parseMap(lines, idx, lines[*idx].indent)
}

func parseSeq(lines []yLine, idx *int, indent int) []any {
	var out []any
	for *idx < len(lines) {
		ln := lines[*idx]
		if ln.indent < indent || !(strings.HasPrefix(ln.text, "- ") || ln.text == "-") {
			break
		}
		if ln.indent > indent {
			panic("unexpected seq indent")
		}
		rest := strings.TrimSpace(strings.TrimPrefix(ln.text, "-"))
		*idx++
		if rest == "" {
			if *idx < len(lines) && lines[*idx].indent > indent {
				out = append(out, parseBlock(lines, idx, lines[*idx].indent))
			} else {
				out = append(out, nil)
			}
		} else if colon := strings.Index(rest, ":"); colon > 0 && !strings.HasPrefix(rest, "\"") {
			// Inline map entry starting on the sequence dash line
			k := strings.TrimSpace(rest[:colon])
			vStr := strings.TrimSpace(rest[colon+1:])
			m := map[string]any{}
			if vStr == "" {
				m[k] = parseBlock(lines, idx, indent+2)
			} else {
				m[k] = parseScalar(vStr)
			}
			for *idx < len(lines) && lines[*idx].indent > indent {
				sub := lines[*idx]
				c := strings.Index(sub.text, ":")
				if c < 0 {
					panic("expected key:val in seq map")
				}
				sk := strings.TrimSpace(sub.text[:c])
				sv := strings.TrimSpace(sub.text[c+1:])
				*idx++
				if sv == "" {
					m[sk] = parseBlock(lines, idx, sub.indent+1)
				} else {
					m[sk] = parseScalar(sv)
				}
			}
			out = append(out, m)
		} else {
			out = append(out, parseScalar(rest))
		}
	}
	return out
}

func parseMap(lines []yLine, idx *int, indent int) map[string]any {
	m := make(map[string]any)
	for *idx < len(lines) {
		ln := lines[*idx]
		if ln.indent < indent {
			break
		}
		if ln.indent > indent {
			panic("unexpected map indent")
		}
		if strings.HasPrefix(ln.text, "- ") {
			break
		}
		colon := strings.Index(ln.text, ":")
		if colon < 0 {
			panic("missing colon in map: " + ln.text)
		}
		k := strings.TrimSpace(ln.text[:colon])
		vStr := strings.TrimSpace(ln.text[colon+1:])
		*idx++
		if vStr == "" {
			if *idx < len(lines) && lines[*idx].indent > indent {
				m[k] = parseBlock(lines, idx, lines[*idx].indent)
			} else {
				m[k] = nil
			}
		} else {
			m[k] = parseScalar(vStr)
		}
	}
	return m
}

func ParseYAML(src string) any {
	lines := preprocessYAML(src)
	idx := 0
	return parseBlock(lines, &idx, 0)
}

func main() {
	doc := `
# Service configuration
name: "go-ape-engine"
port: 8080
debug: true
ratio: 0.75
database:
  host: localhost # inline comment
  replicas:
    - primary
    - secondary
services:
  - name: auth
    port: 9001
  - name: billing
    port: 9002
`
	root := ParseYAML(doc).(map[string]any)
	if root["name"] != "go-ape-engine" || root["port"] != 8080 || root["debug"] != true {
		panic(fmt.Sprintf("top-level mismatch: %v", root))
	}
	if root["ratio"] != 0.75 {
		panic(fmt.Sprintf("ratio mismatch: %v", root["ratio"]))
	}
	db := root["database"].(map[string]any)
	if db["host"] != "localhost" {
		panic(fmt.Sprintf("db host mismatch: %v", db["host"]))
	}
	reps := db["replicas"].([]any)
	if len(reps) != 2 || reps[0] != "primary" || reps[1] != "secondary" {
		panic(fmt.Sprintf("replicas mismatch: %v", reps))
	}
	svcs := root["services"].([]any)
	if len(svcs) != 2 {
		panic("expected 2 services")
	}
	s0 := svcs[0].(map[string]any)
	s1 := svcs[1].(map[string]any)
	if s0["name"] != "auth" || s0["port"] != 9001 || s1["name"] != "billing" || s1["port"] != 9002 {
		panic(fmt.Sprintf("services mismatch: %v", svcs))
	}

	fmt.Println("OK: projects/p008_yaml_subset")
}
