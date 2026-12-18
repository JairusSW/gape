package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type GQLField struct {
	Alias      string
	Name       string
	Args       map[string]any
	Selections []GQLField
}

type GQLDoc struct {
	Op         string
	Selections []GQLField
}

type gqlParser struct {
	toks []string
	pos  int
}

func lexGQL(src string) []string {
	var toks []string
	for i := 0; i < len(src); {
		ch := src[i]
		if unicode.IsSpace(rune(ch)) || ch == ',' {
			i++
			continue
		}
		if ch == '"' {
			j := i + 1
			for j < len(src) && src[j] != '"' {
				j++
			}
			toks = append(toks, src[i:j+1])
			i = j + 1
			continue
		}
		if strings.ContainsRune("{}():", rune(ch)) {
			toks = append(toks, src[i:i+1])
			i++
			continue
		}
		start := i
		for i < len(src) && !unicode.IsSpace(rune(src[i])) && !strings.ContainsRune("{}():,", rune(src[i])) {
			i++
		}
		toks = append(toks, src[start:i])
	}
	return toks
}

func (p *gqlParser) peek() string {
	if p.pos >= len(p.toks) {
		return ""
	}
	return p.toks[p.pos]
}

func (p *gqlParser) next() string {
	t := p.toks[p.pos]
	p.pos++
	return t
}

func (p *gqlParser) expect(s string) {
	if got := p.next(); got != s {
		panic(fmt.Sprintf("expected %q, got %q", s, got))
	}
}

func (p *gqlParser) parseValue() any {
	t := p.next()
	if strings.HasPrefix(t, "\"") && strings.HasSuffix(t, "\"") {
		return t[1 : len(t)-1]
	}
	if t == "true" {
		return true
	}
	if t == "false" {
		return false
	}
	if n, err := strconv.Atoi(t); err == nil {
		return n
	}
	return t
}

func (p *gqlParser) parseSelections() []GQLField {
	p.expect("{")
	var fields []GQLField
	for p.peek() != "}" {
		name := p.next()
		alias := ""
		if p.peek() == ":" {
			p.next()
			alias = name
			name = p.next()
		}
		args := make(map[string]any)
		if p.peek() == "(" {
			p.next()
			for p.peek() != ")" {
				k := p.next()
				p.expect(":")
				args[k] = p.parseValue()
			}
			p.next()
		}
		var subs []GQLField
		if p.peek() == "{" {
			subs = p.parseSelections()
		}
		fields = append(fields, GQLField{Alias: alias, Name: name, Args: args, Selections: subs})
	}
	p.expect("}")
	return fields
}

func ParseGQL(src string) GQLDoc {
	p := &gqlParser{toks: lexGQL(src)}
	op := "query"
	if p.peek() == "query" || p.peek() == "mutation" {
		op = p.next()
		if p.peek() != "{" {
			p.next() // optional operation name
		}
	}
	return GQLDoc{Op: op, Selections: p.parseSelections()}
}

type ResolverFunc func(parent any, args map[string]any) any

type ObjectType struct {
	Name   string
	Fields map[string]ResolverFunc
}

type Schema struct {
	Types map[string]*ObjectType
}

func (s *Schema) Execute(typeName string, parent any, fields []GQLField) map[string]any {
	objType, ok := s.Types[typeName]
	if !ok {
		panic("unknown type: " + typeName)
	}
	res := make(map[string]any)
	for _, f := range fields {
		resolver, ok := objType.Fields[f.Name]
		if !ok {
			panic(fmt.Sprintf("unknown field %s.%s", typeName, f.Name))
		}
		val := resolver(parent, f.Args)
		key := f.Name
		if f.Alias != "" {
			key = f.Alias
		}
		if len(f.Selections) > 0 {
			switch v := val.(type) {
			case TypedVal:
				res[key] = s.Execute(v.TypeName, v.Data, f.Selections)
			case []TypedVal:
				arr := make([]map[string]any, len(v))
				for i, item := range v {
					arr[i] = s.Execute(item.TypeName, item.Data, f.Selections)
				}
				res[key] = arr
			default:
				panic("selection on non-object")
			}
		} else {
			res[key] = val
		}
	}
	return res
}

type TypedVal struct {
	TypeName string
	Data     any
}

type User struct {
	ID    int
	Name  string
	Posts []Post
}

type Post struct {
	Title string
	Likes int
}

func main() {
	users := map[int]User{
		1: {ID: 1, Name: "Ada", Posts: []Post{{Title: "Notes", Likes: 42}, {Title: "Engine", Likes: 17}}},
	}

	schema := &Schema{Types: map[string]*ObjectType{
		"Query": {
			Name: "Query",
			Fields: map[string]ResolverFunc{
				"user": func(_ any, args map[string]any) any {
					return TypedVal{TypeName: "User", Data: users[args["id"].(int)]}
				},
			},
		},
		"User": {
			Name: "User",
			Fields: map[string]ResolverFunc{
				"id":   func(p any, _ map[string]any) any { return p.(User).ID },
				"name": func(p any, _ map[string]any) any { return p.(User).Name },
				"posts": func(p any, args map[string]any) any {
					u := p.(User)
					minLikes := 0
					if v, ok := args["minLikes"]; ok {
						minLikes = v.(int)
					}
					var out []TypedVal
					for _, post := range u.Posts {
						if post.Likes >= minLikes {
							out = append(out, TypedVal{TypeName: "Post", Data: post})
						}
					}
					return out
				},
			},
		},
		"Post": {
			Name: "Post",
			Fields: map[string]ResolverFunc{
				"title": func(p any, _ map[string]any) any { return p.(Post).Title },
				"likes": func(p any, _ map[string]any) any { return p.(Post).Likes },
			},
		},
	}}

	doc := ParseGQL(`
		query GetProfile {
			profile: user(id: 1) {
				name
				topPosts: posts(minLikes: 20) {
					title
					likes
				}
			}
		}
	`)

	result := schema.Execute("Query", nil, doc.Selections)
	prof := result["profile"].(map[string]any)
	if prof["name"] != "Ada" {
		panic("name mismatch")
	}
	posts := prof["topPosts"].([]map[string]any)
	if len(posts) != 1 || posts[0]["title"] != "Notes" || posts[0]["likes"] != 42 {
		panic(fmt.Sprintf("posts mismatch: %v", posts))
	}

	fmt.Println("OK: projects/p016_graphql_parser")
}
