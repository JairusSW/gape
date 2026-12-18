package main

import (
	"fmt"
	"strings"
)

type TNode interface{ tnode() }

type TextNode struct{ Text string }
type VarNode struct {
	Expr    string
	Filters []string
}
type IfNode struct {
	Cond string
	Then []TNode
	Else []TNode
}
type ForNode struct {
	ItemVar string
	ListVar string
	Body    []TNode
}

func (TextNode) tnode() {}
func (VarNode) tnode()  {}
func (IfNode) tnode()   {}
func (ForNode) tnode()  {}

type tTok struct {
	kind string // "text", "var", "tag"
	body string
}

func lexTemplate(src string) []tTok {
	var out []tTok
	for i := 0; i < len(src); {
		nextVar := strings.Index(src[i:], "{{")
		nextTag := strings.Index(src[i:], "{%")
		next := -1
		kind := ""
		if nextVar >= 0 && (nextTag < 0 || nextVar < nextTag) {
			next = nextVar
			kind = "var"
		} else if nextTag >= 0 {
			next = nextTag
			kind = "tag"
		}
		if next < 0 {
			out = append(out, tTok{kind: "text", body: src[i:]})
			break
		}
		if next > 0 {
			out = append(out, tTok{kind: "text", body: src[i : i+next]})
		}
		i += next + 2
		closeSeq := "}}"
		if kind == "tag" {
			closeSeq = "%}"
		}
		end := strings.Index(src[i:], closeSeq)
		if end < 0 {
			panic("unclosed template tag")
		}
		out = append(out, tTok{kind: kind, body: strings.TrimSpace(src[i : i+end])})
		i += end + 2
	}
	return out
}

func parseNodes(toks []tTok, pos *int, stopTags ...string) ([]TNode, string) {
	var nodes []TNode
	isStop := func(tag string) bool {
		for _, s := range stopTags {
			if tag == s {
				return true
			}
		}
		return false
	}
	for *pos < len(toks) {
		tk := toks[*pos]
		*pos++
		switch tk.kind {
		case "text":
			nodes = append(nodes, TextNode{Text: tk.body})
		case "var":
			parts := strings.Split(tk.body, "|")
			expr := strings.TrimSpace(parts[0])
			var filters []string
			for _, f := range parts[1:] {
				filters = append(filters, strings.TrimSpace(f))
			}
			nodes = append(nodes, VarNode{Expr: expr, Filters: filters})
		case "tag":
			fields := strings.Fields(tk.body)
			kw := fields[0]
			if isStop(kw) {
				return nodes, kw
			}
			switch kw {
			case "if":
				thenNodes, stopped := parseNodes(toks, pos, "else", "endif")
				var elseNodes []TNode
				if stopped == "else" {
					elseNodes, _ = parseNodes(toks, pos, "endif")
				}
				nodes = append(nodes, IfNode{Cond: fields[1], Then: thenNodes, Else: elseNodes})
			case "for":
				// {% for x in xs %}
				body, _ := parseNodes(toks, pos, "endfor")
				nodes = append(nodes, ForNode{ItemVar: fields[1], ListVar: fields[3], Body: body})
			default:
				panic("unknown tag: " + kw)
			}
		}
	}
	return nodes, ""
}

func lookup(ctx map[string]any, path string) any {
	parts := strings.Split(path, ".")
	var cur any = ctx
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

func truthy(v any) bool {
	if v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != ""
	case int:
		return t != 0
	case []any:
		return len(t) > 0
	}
	return true
}

func applyFilter(s, f string) string {
	switch f {
	case "upper":
		return strings.ToUpper(s)
	case "lower":
		return strings.ToLower(s)
	case "trim":
		return strings.TrimSpace(s)
	case "len":
		return fmt.Sprintf("%d", len(s))
	default:
		panic("unknown filter: " + f)
	}
}

func renderNodes(nodes []TNode, ctx map[string]any, out *strings.Builder) {
	for _, n := range nodes {
		switch nd := n.(type) {
		case TextNode:
			out.WriteString(nd.Text)
		case VarNode:
			v := fmt.Sprint(lookup(ctx, nd.Expr))
			for _, f := range nd.Filters {
				v = applyFilter(v, f)
			}
			out.WriteString(v)
		case IfNode:
			if truthy(lookup(ctx, nd.Cond)) {
				renderNodes(nd.Then, ctx, out)
			} else {
				renderNodes(nd.Else, ctx, out)
			}
		case ForNode:
			list := lookup(ctx, nd.ListVar).([]any)
			saved, had := ctx[nd.ItemVar]
			for _, item := range list {
				ctx[nd.ItemVar] = item
				renderNodes(nd.Body, ctx, out)
			}
			if had {
				ctx[nd.ItemVar] = saved
			} else {
				delete(ctx, nd.ItemVar)
			}
		}
	}
}

func RenderTemplate(tmpl string, ctx map[string]any) string {
	toks := lexTemplate(tmpl)
	pos := 0
	nodes, _ := parseNodes(toks, &pos)
	var out strings.Builder
	renderNodes(nodes, ctx, &out)
	return out.String()
}

func main() {
	tmpl := `Hello {{ user.name | trim | upper }}! {% if admin %}[ADMIN]{% else %}[USER]{% endif %} Items:{% for it in items %} {{ it.title | lower }}({{ it.title | len }}){% endfor %}`
	ctx := map[string]any{
		"user":  map[string]any{"name": "  alice  "},
		"admin": true,
		"items": []any{
			map[string]any{"title": "Go"},
			map[string]any{"title": "Rust"},
		},
	}
	got := RenderTemplate(tmpl, ctx)
	want := "Hello ALICE! [ADMIN] Items: go(2) rust(4)"
	if got != want {
		panic(fmt.Sprintf("got %q, want %q", got, want))
	}

	ctx["admin"] = false
	got2 := RenderTemplate(tmpl, ctx)
	if !strings.Contains(got2, "[USER]") {
		panic("else branch failed: " + got2)
	}

	fmt.Println("OK: projects/p019_template_engine")
}
