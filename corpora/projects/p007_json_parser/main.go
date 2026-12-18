package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type JKind int

const (
	JNull JKind = iota
	JBool
	JNum
	JStr
	JArr
	JObj
)

type JVal struct {
	Kind JKind
	Bool bool
	Num  float64
	Str  string
	Arr  []JVal
	Obj  map[string]JVal
}

type jParser struct {
	src string
	pos int
}

func (p *jParser) skipWS() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\r', '\n':
			p.pos++
		default:
			return
		}
	}
}

func (p *jParser) parseVal() JVal {
	p.skipWS()
	if p.pos >= len(p.src) {
		panic("unexpected EOF")
	}
	switch p.src[p.pos] {
	case '{':
		return p.parseObj()
	case '[':
		return p.parseArr()
	case '"':
		return JVal{Kind: JStr, Str: p.parseStr()}
	case 't':
		if strings.HasPrefix(p.src[p.pos:], "true") {
			p.pos += 4
			return JVal{Kind: JBool, Bool: true}
		}
	case 'f':
		if strings.HasPrefix(p.src[p.pos:], "false") {
			p.pos += 5
			return JVal{Kind: JBool, Bool: false}
		}
	case 'n':
		if strings.HasPrefix(p.src[p.pos:], "null") {
			p.pos += 4
			return JVal{Kind: JNull}
		}
	default:
		return p.parseNum()
	}
	panic("invalid JSON token")
}

func (p *jParser) parseStr() string {
	p.pos++ // skip opening "
	var sb strings.Builder
	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		p.pos++
		if ch == '"' {
			return sb.String()
		}
		if ch == '\\' {
			esc := p.src[p.pos]
			p.pos++
			switch esc {
			case '"', '\\', '/':
				sb.WriteByte(esc)
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			case 'u':
				hex := p.src[p.pos : p.pos+4]
				p.pos += 4
				code, err := strconv.ParseInt(hex, 16, 32)
				if err != nil {
					panic(err)
				}
				sb.WriteRune(rune(code))
			default:
				panic("bad escape")
			}
			continue
		}
		sb.WriteByte(ch)
	}
	panic("unterminated string")
}

func (p *jParser) parseNum() JVal {
	start := p.pos
	if p.src[p.pos] == '-' {
		p.pos++
	}
	for p.pos < len(p.src) && strings.ContainsRune("0123456789.eE+-", rune(p.src[p.pos])) {
		p.pos++
	}
	v, err := strconv.ParseFloat(p.src[start:p.pos], 64)
	if err != nil {
		panic(err)
	}
	return JVal{Kind: JNum, Num: v}
}

func (p *jParser) parseArr() JVal {
	p.pos++ // [
	p.skipWS()
	var items []JVal
	if p.src[p.pos] == ']' {
		p.pos++
		return JVal{Kind: JArr, Arr: items}
	}
	for {
		items = append(items, p.parseVal())
		p.skipWS()
		if p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.src[p.pos] == ']' {
			p.pos++
			break
		}
		panic("expected , or ]")
	}
	return JVal{Kind: JArr, Arr: items}
}

func (p *jParser) parseObj() JVal {
	p.pos++ // {
	p.skipWS()
	m := make(map[string]JVal)
	if p.src[p.pos] == '}' {
		p.pos++
		return JVal{Kind: JObj, Obj: m}
	}
	for {
		p.skipWS()
		k := p.parseStr()
		p.skipWS()
		if p.src[p.pos] != ':' {
			panic("expected :")
		}
		p.pos++
		m[k] = p.parseVal()
		p.skipWS()
		if p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.src[p.pos] == '}' {
			p.pos++
			break
		}
		panic("expected , or }")
	}
	return JVal{Kind: JObj, Obj: m}
}

func ParseJSON(src string) JVal {
	p := &jParser{src: src}
	v := p.parseVal()
	p.skipWS()
	if p.pos != len(p.src) {
		panic("trailing garbage")
	}
	return v
}

func CanonicalJSON(v JVal) string {
	switch v.Kind {
	case JNull:
		return "null"
	case JBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case JNum:
		return strconv.FormatFloat(v.Num, 'g', -1, 64)
	case JStr:
		return strconv.Quote(v.Str)
	case JArr:
		parts := make([]string, len(v.Arr))
		for i, el := range v.Arr {
			parts[i] = CanonicalJSON(el)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case JObj:
		keys := make([]string, 0, len(v.Obj))
		for k := range v.Obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = strconv.Quote(k) + ":" + CanonicalJSON(v.Obj[k])
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	panic("unknown kind")
}

// Query supports simple JSONPath like "$.users[1].name" or "$.users[*].age".
func Query(root JVal, path string) []JVal {
	path = strings.TrimPrefix(path, "$")
	cur := []JVal{root}
	for len(path) > 0 {
		if path[0] == '.' {
			path = path[1:]
			end := strings.IndexAny(path, ".[")
			var key string
			if end < 0 {
				key, path = path, ""
			} else {
				key, path = path[:end], path[end:]
			}
			var next []JVal
			for _, v := range cur {
				if v.Kind == JObj {
					if child, ok := v.Obj[key]; ok {
						next = append(next, child)
					}
				}
			}
			cur = next
		} else if path[0] == '[' {
			closeIdx := strings.IndexByte(path, ']')
			idxStr := path[1:closeIdx]
			path = path[closeIdx+1:]
			var next []JVal
			for _, v := range cur {
				if v.Kind != JArr {
					continue
				}
				if idxStr == "*" {
					next = append(next, v.Arr...)
				} else {
					idx, err := strconv.Atoi(idxStr)
					if err != nil {
						panic(err)
					}
					if idx >= 0 && idx < len(v.Arr) {
						next = append(next, v.Arr[idx])
					}
				}
			}
			cur = next
		} else {
			panic("bad query path: " + path)
		}
	}
	return cur
}

func main() {
	raw := `{
		"z": null,
		"active": true,
		"users": [
			{"name": "Alice\u0021", "score": 95.5},
			{"name": "Bob", "score": 82}
		]
	}`
	doc := ParseJSON(raw)
	canon := CanonicalJSON(doc)
	doc2 := ParseJSON(canon)
	if CanonicalJSON(doc2) != canon {
		panic("canonical roundtrip mismatch")
	}
	if !strings.HasPrefix(canon, `{"active":true,"users":[`) {
		panic("keys not sorted canonically: " + canon)
	}

	names := Query(doc, "$.users[*].name")
	if len(names) != 2 || names[0].Str != "Alice!" || names[1].Str != "Bob" {
		panic(fmt.Sprintf("query names mismatch: %v", names))
	}
	second := Query(doc, "$.users[1].score")
	if len(second) != 1 || second[0].Num != 82 {
		panic(fmt.Sprintf("query score mismatch: %v", second))
	}

	fmt.Println("OK: projects/p007_json_parser")
}
