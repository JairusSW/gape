package main

import (
	"fmt"
	"strings"
)

type NodeKind int

const (
	NodeDoc NodeKind = iota
	NodeElem
	NodeText
)

type Node struct {
	Kind     NodeKind
	Tag      string
	Attrs    map[string]string
	Text     string
	Parent   *Node
	Children []*Node
}

type HTokenKind int

const (
	HTokStart HTokenKind = iota
	HTokEnd
	HTokSelfClose
	HTokText
)

type HToken struct {
	Kind  HTokenKind
	Tag   string
	Attrs map[string]string
	Text  string
}

func TokenizeHTML(src string) []HToken {
	var toks []HToken
	for i := 0; i < len(src); {
		if src[i] == '<' {
			end := strings.IndexByte(src[i:], '>')
			if end < 0 {
				panic("unclosed tag")
			}
			raw := strings.TrimSpace(src[i+1 : i+end])
			i += end + 1
			if strings.HasPrefix(raw, "/") {
				toks = append(toks, HToken{Kind: HTokEnd, Tag: strings.ToLower(strings.TrimSpace(raw[1:]))})
				continue
			}
			selfClose := strings.HasSuffix(raw, "/")
			if selfClose {
				raw = strings.TrimSpace(raw[:len(raw)-1])
			}
			tag, attrs := parseTagAttrs(raw)
			kind := HTokStart
			if selfClose || tag == "br" || tag == "img" || tag == "hr" || tag == "input" {
				kind = HTokSelfClose
			}
			toks = append(toks, HToken{Kind: kind, Tag: tag, Attrs: attrs})
		} else {
			next := strings.IndexByte(src[i:], '<')
			var text string
			if next < 0 {
				text = src[i:]
				i = len(src)
			} else {
				text = src[i : i+next]
				i += next
			}
			if strings.TrimSpace(text) != "" {
				toks = append(toks, HToken{Kind: HTokText, Text: strings.TrimSpace(text)})
			}
		}
	}
	return toks
}

func parseTagAttrs(raw string) (string, map[string]string) {
	attrs := make(map[string]string)
	i := 0
	for i < len(raw) && raw[i] != ' ' && raw[i] != '\t' && raw[i] != '\n' {
		i++
	}
	tag := strings.ToLower(raw[:i])
	for i < len(raw) {
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n') {
			i++
		}
		if i >= len(raw) {
			break
		}
		kStart := i
		for i < len(raw) && raw[i] != '=' && raw[i] != ' ' {
			i++
		}
		key := strings.ToLower(raw[kStart:i])
		if i < len(raw) && raw[i] == '=' {
			i++
			var val string
			if i < len(raw) && (raw[i] == '"' || raw[i] == '\'') {
				q := raw[i]
				i++
				vStart := i
				for i < len(raw) && raw[i] != q {
					i++
				}
				val = raw[vStart:i]
				if i < len(raw) {
					i++
				}
			} else {
				vStart := i
				for i < len(raw) && raw[i] != ' ' {
					i++
				}
				val = raw[vStart:i]
			}
			attrs[key] = val
		} else {
			attrs[key] = ""
		}
	}
	return tag, attrs
}

func ParseHTML(src string) *Node {
	doc := &Node{Kind: NodeDoc}
	stack := []*Node{doc}
	for _, tok := range TokenizeHTML(src) {
		cur := stack[len(stack)-1]
		switch tok.Kind {
		case HTokStart:
			n := &Node{Kind: NodeElem, Tag: tok.Tag, Attrs: tok.Attrs, Parent: cur}
			cur.Children = append(cur.Children, n)
			stack = append(stack, n)
		case HTokSelfClose:
			n := &Node{Kind: NodeElem, Tag: tok.Tag, Attrs: tok.Attrs, Parent: cur}
			cur.Children = append(cur.Children, n)
		case HTokEnd:
			for len(stack) > 1 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if top.Tag == tok.Tag {
					break
				}
			}
		case HTokText:
			cur.Children = append(cur.Children, &Node{Kind: NodeText, Text: tok.Text, Parent: cur})
		}
	}
	return doc
}

func matchSimple(n *Node, sel string) bool {
	if n.Kind != NodeElem {
		return false
	}
	// Parse tag, #id, .class parts
	var tag, id string
	var classes []string
	i := 0
	for i < len(sel) {
		if sel[i] == '#' || sel[i] == '.' {
			kind := sel[i]
			i++
			start := i
			for i < len(sel) && sel[i] != '#' && sel[i] != '.' {
				i++
			}
			if kind == '#' {
				id = sel[start:i]
			} else {
				classes = append(classes, sel[start:i])
			}
		} else {
			start := i
			for i < len(sel) && sel[i] != '#' && sel[i] != '.' {
				i++
			}
			tag = strings.ToLower(sel[start:i])
		}
	}
	if tag != "" && n.Tag != tag {
		return false
	}
	if id != "" && n.Attrs["id"] != id {
		return false
	}
	if len(classes) > 0 {
		have := strings.Fields(n.Attrs["class"])
		for _, want := range classes {
			found := false
			for _, h := range have {
				if h == want {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	return true
}

func matchChain(n *Node, parts []string) bool {
	if !matchSimple(n, parts[len(parts)-1]) {
		return false
	}
	if len(parts) == 1 {
		return true
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if matchChain(p, parts[:len(parts)-1]) {
			return true
		}
	}
	return false
}

func QuerySelectorAll(root *Node, selector string) []*Node {
	parts := strings.Fields(selector)
	var res []*Node
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Kind == NodeElem && matchChain(n, parts) {
			res = append(res, n)
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(root)
	return res
}

func main() {
	html := `
	<div id="app" class="container main">
		<ul class="nav">
			<li class="item active"><a href="/home">Home</a></li>
			<li class="item"><a href="/about">About</a></li>
		</ul>
		<section class="content">
			<p class="lead">Welcome</p>
			<img src="logo.png"/>
		</section>
	</div>`

	doc := ParseHTML(html)
	if got := QuerySelectorAll(doc, "#app.main"); len(got) != 1 || got[0].Tag != "div" {
		panic("failed #app.main")
	}
	links := QuerySelectorAll(doc, "#app ul.nav li.active a")
	if len(links) != 1 || links[0].Attrs["href"] != "/home" || links[0].Children[0].Text != "Home" {
		panic(fmt.Sprintf("descendant selector mismatch: %v", links))
	}
	items := QuerySelectorAll(doc, "div .item")
	if len(items) != 2 {
		panic(fmt.Sprintf("expected 2 .item, got %d", len(items)))
	}

	fmt.Println("OK: projects/p013_html_tokenizer")
}
