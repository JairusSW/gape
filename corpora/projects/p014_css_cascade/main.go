package main

import (
	"fmt"
	"sort"
	"strings"
)

type Specificity [3]int // [ids, classes, tags]

func (a Specificity) Less(b Specificity) bool {
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

type Decl struct {
	Prop      string
	Val       string
	Important bool
}

type Rule struct {
	Selector string
	Spec     Specificity
	Order    int
	Decls    []Decl
}

func calcSpecificity(sel string) Specificity {
	var sp Specificity
	for _, part := range strings.Fields(sel) {
		i := 0
		for i < len(part) {
			if part[i] == '#' {
				sp[0]++
				i++
				for i < len(part) && part[i] != '#' && part[i] != '.' {
					i++
				}
			} else if part[i] == '.' {
				sp[1]++
				i++
				for i < len(part) && part[i] != '#' && part[i] != '.' {
					i++
				}
			} else if part[i] == '*' {
				i++
			} else {
				sp[2]++
				for i < len(part) && part[i] != '#' && part[i] != '.' {
					i++
				}
			}
		}
	}
	return sp
}

func ParseCSS(src string) []Rule {
	var rules []Rule
	order := 0
	for i := 0; i < len(src); {
		open := strings.IndexByte(src[i:], '{')
		if open < 0 {
			break
		}
		selGroup := strings.TrimSpace(src[i : i+open])
		i += open + 1
		closeB := strings.IndexByte(src[i:], '}')
		if closeB < 0 {
			panic("unclosed CSS block")
		}
		body := src[i : i+closeB]
		i += closeB + 1

		var decls []Decl
		for _, item := range strings.Split(body, ";") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			colon := strings.IndexByte(item, ':')
			if colon < 0 {
				continue
			}
			prop := strings.ToLower(strings.TrimSpace(item[:colon]))
			val := strings.TrimSpace(item[colon+1:])
			imp := false
			if strings.HasSuffix(val, "!important") {
				imp = true
				val = strings.TrimSpace(strings.TrimSuffix(val, "!important"))
			}
			decls = append(decls, Decl{Prop: prop, Val: val, Important: imp})
		}

		for _, sel := range strings.Split(selGroup, ",") {
			sel = strings.TrimSpace(sel)
			if sel == "" {
				continue
			}
			rules = append(rules, Rule{
				Selector: sel,
				Spec:     calcSpecificity(sel),
				Order:    order,
				Decls:    decls,
			})
			order++
		}
	}
	return rules
}

type Elem struct {
	Tag     string
	ID      string
	Classes []string
	Parent  *Elem
}

func elemMatchesSimple(e *Elem, sel string) bool {
	if sel == "*" {
		return true
	}
	i := 0
	for i < len(sel) {
		switch sel[i] {
		case '#':
			i++
			s := i
			for i < len(sel) && sel[i] != '#' && sel[i] != '.' {
				i++
			}
			if e.ID != sel[s:i] {
				return false
			}
		case '.':
			i++
			s := i
			for i < len(sel) && sel[i] != '#' && sel[i] != '.' {
				i++
			}
			want := sel[s:i]
			found := false
			for _, c := range e.Classes {
				if c == want {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		default:
			s := i
			for i < len(sel) && sel[i] != '#' && sel[i] != '.' {
				i++
			}
			if e.Tag != sel[s:i] {
				return false
			}
		}
	}
	return true
}

func elemMatches(e *Elem, selector string) bool {
	parts := strings.Fields(selector)
	var match func(*Elem, []string) bool
	match = func(cur *Elem, ps []string) bool {
		if !elemMatchesSimple(cur, ps[len(ps)-1]) {
			return false
		}
		if len(ps) == 1 {
			return true
		}
		for p := cur.Parent; p != nil; p = p.Parent {
			if match(p, ps[:len(ps)-1]) {
				return true
			}
		}
		return false
	}
	return match(e, parts)
}

var inheritable = map[string]bool{
	"color":       true,
	"font-family": true,
	"font-size":   true,
}

func ComputeStyle(e *Elem, rules []Rule) map[string]string {
	style := make(map[string]string)
	if e.Parent != nil {
		parentStyle := ComputeStyle(e.Parent, rules)
		for k, v := range parentStyle {
			if inheritable[k] {
				style[k] = v
			}
		}
	}
	type cand struct {
		imp   bool
		spec  Specificity
		order int
		val   string
	}
	byProp := make(map[string][]cand)
	for _, r := range rules {
		if elemMatches(e, r.Selector) {
			for _, d := range r.Decls {
				byProp[d.Prop] = append(byProp[d.Prop], cand{
					imp: d.Important, spec: r.Spec, order: r.Order, val: d.Val,
				})
			}
		}
	}
	for prop, list := range byProp {
		sort.Slice(list, func(i, j int) bool {
			if list[i].imp != list[j].imp {
				return !list[i].imp
			}
			if list[i].spec != list[j].spec {
				return list[i].spec.Less(list[j].spec)
			}
			return list[i].order < list[j].order
		})
		style[prop] = list[len(list)-1].val
	}
	return style
}

func main() {
	css := `
		body { color: black; font-family: sans-serif; margin: 0; }
		p { color: gray; padding: 4px; }
		.card p { color: blue; }
		#hero p.lead { color: green; }
		p.lead { color: red !important; }
	`
	rules := ParseCSS(css)
	body := &Elem{Tag: "body"}
	card := &Elem{Tag: "div", ID: "hero", Classes: []string{"card"}, Parent: body}
	p1 := &Elem{Tag: "p", Classes: []string{"lead"}, Parent: card}
	p2 := &Elem{Tag: "p", Parent: card}

	s1 := ComputeStyle(p1, rules)
	if s1["color"] != "red" || s1["font-family"] != "sans-serif" || s1["padding"] != "4px" {
		panic(fmt.Sprintf("p1 style mismatch: %v", s1))
	}
	if _, inheritedMargin := s1["margin"]; inheritedMargin {
		panic("margin should not inherit")
	}

	s2 := ComputeStyle(p2, rules)
	if s2["color"] != "blue" {
		panic(fmt.Sprintf("p2 color = %s, want blue", s2["color"]))
	}

	fmt.Println("OK: projects/p014_css_cascade")
}
