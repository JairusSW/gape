package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type SQLVal struct {
	IsStr bool
	Str   string
	Int   int64
}

func cmpVal(a, b SQLVal) int {
	if a.IsStr && b.IsStr {
		return strings.Compare(a.Str, b.Str)
	}
	if a.Int < b.Int {
		return -1
	}
	if a.Int > b.Int {
		return 1
	}
	return 0
}

type Table struct {
	Cols   []string
	ColIdx map[string]int
	Rows   [][]SQLVal
}

type DB struct {
	Tables map[string]*Table
}

func NewDB() *DB { return &DB{Tables: make(map[string]*Table)} }

func lexSQL(src string) []string {
	var toks []string
	for i := 0; i < len(src); {
		r := rune(src[i])
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if src[i] == '\'' {
			j := i + 1
			for j < len(src) && src[j] != '\'' {
				j++
			}
			toks = append(toks, src[i:j+1])
			i = j + 1
			continue
		}
		if i+1 < len(src) {
			two := src[i : i+2]
			if two == "<=" || two == ">=" || two == "!=" {
				toks = append(toks, two)
				i += 2
				continue
			}
		}
		if strings.ContainsRune("(),;*=<>", r) {
			toks = append(toks, src[i:i+1])
			i++
			continue
		}
		start := i
		for i < len(src) && !unicode.IsSpace(rune(src[i])) && !strings.ContainsRune("(),;*=<>", rune(src[i])) {
			i++
		}
		toks = append(toks, src[start:i])
	}
	return toks
}

func parseLiteral(tok string) SQLVal {
	if len(tok) >= 2 && tok[0] == '\'' && tok[len(tok)-1] == '\'' {
		return SQLVal{IsStr: true, Str: tok[1 : len(tok)-1]}
	}
	n, err := strconv.ParseInt(tok, 10, 64)
	if err != nil {
		panic("bad literal: " + tok)
	}
	return SQLVal{Int: n}
}

func (db *DB) Exec(sql string) [][]SQLVal {
	toks := lexSQL(sql)
	pos := 0
	up := func(i int) string { return strings.ToUpper(toks[i]) }
	expect := func(kw string) {
		if pos >= len(toks) || up(pos) != kw {
			panic(fmt.Sprintf("expected %s at %d", kw, pos))
		}
		pos++
	}

	switch up(pos) {
	case "CREATE":
		pos++
		expect("TABLE")
		name := toks[pos]
		pos++
		expect("(")
		var cols []string
		for pos < len(toks) && toks[pos] != ")" {
			cols = append(cols, toks[pos])
			pos++
			// optional type name
			if pos < len(toks) && toks[pos] != "," && toks[pos] != ")" {
				pos++
			}
			if pos < len(toks) && toks[pos] == "," {
				pos++
			}
		}
		expect(")")
		idx := make(map[string]int, len(cols))
		for i, c := range cols {
			idx[c] = i
		}
		db.Tables[name] = &Table{Cols: cols, ColIdx: idx}
		return nil

	case "INSERT":
		pos++
		expect("INTO")
		name := toks[pos]
		pos++
		expect("VALUES")
		expect("(")
		var row []SQLVal
		for pos < len(toks) && toks[pos] != ")" {
			row = append(row, parseLiteral(toks[pos]))
			pos++
			if pos < len(toks) && toks[pos] == "," {
				pos++
			}
		}
		expect(")")
		t := db.Tables[name]
		t.Rows = append(t.Rows, row)
		return nil

	case "SELECT":
		pos++
		var selCols []string
		for pos < len(toks) && up(pos) != "FROM" {
			if toks[pos] != "," {
				selCols = append(selCols, toks[pos])
			}
			pos++
		}
		expect("FROM")
		name := toks[pos]
		pos++
		t := db.Tables[name]

		// Optional WHERE col op val (with AND support)
		type cond struct {
			col string
			op  string
			val SQLVal
		}
		var conds []cond
		if pos < len(toks) && up(pos) == "WHERE" {
			pos++
			for {
				c := cond{col: toks[pos], op: toks[pos+1], val: parseLiteral(toks[pos+2])}
				pos += 3
				conds = append(conds, c)
				if pos < len(toks) && up(pos) == "AND" {
					pos++
					continue
				}
				break
			}
		}

		orderCol := ""
		orderDesc := false
		if pos < len(toks) && up(pos) == "ORDER" {
			pos++
			expect("BY")
			orderCol = toks[pos]
			pos++
			if pos < len(toks) && (up(pos) == "ASC" || up(pos) == "DESC") {
				orderDesc = up(pos) == "DESC"
				pos++
			}
		}

		limit := -1
		if pos < len(toks) && up(pos) == "LIMIT" {
			pos++
			n, err := strconv.Atoi(toks[pos])
			if err != nil {
				panic(err)
			}
			limit = n
			pos++
		}

		// Filter
		var matched [][]SQLVal
		for _, r := range t.Rows {
			ok := true
			for _, c := range conds {
				got := r[t.ColIdx[c.col]]
				cmp := cmpVal(got, c.val)
				switch c.op {
				case "=":
					ok = cmp == 0
				case "!=":
					ok = cmp != 0
				case "<":
					ok = cmp < 0
				case "<=":
					ok = cmp <= 0
				case ">":
					ok = cmp > 0
				case ">=":
					ok = cmp >= 0
				}
				if !ok {
					break
				}
			}
			if ok {
				matched = append(matched, r)
			}
		}

		if orderCol != "" {
			oi := t.ColIdx[orderCol]
			sort.Slice(matched, func(i, j int) bool {
				c := cmpVal(matched[i][oi], matched[j][oi])
				if orderDesc {
					return c > 0
				}
				return c < 0
			})
		}

		if limit >= 0 && len(matched) > limit {
			matched = matched[:limit]
		}

		if len(selCols) == 1 && selCols[0] == "*" {
			return matched
		}
		out := make([][]SQLVal, len(matched))
		for i, r := range matched {
			proj := make([]SQLVal, len(selCols))
			for j, col := range selCols {
				proj[j] = r[t.ColIdx[col]]
			}
			out[i] = proj
		}
		return out
	}
	panic("unsupported statement")
}

func main() {
	db := NewDB()
	db.Exec("CREATE TABLE users (id INT, name TEXT, score INT)")
	db.Exec("INSERT INTO users VALUES (1, 'Alice', 92)")
	db.Exec("INSERT INTO users VALUES (2, 'Bob', 75)")
	db.Exec("INSERT INTO users VALUES (3, 'Carol', 98)")
	db.Exec("INSERT INTO users VALUES (4, 'Dave', 88)")

	rows := db.Exec("SELECT name, score FROM users WHERE score >= 80 AND id != 4 ORDER BY score DESC LIMIT 2")
	if len(rows) != 2 {
		panic(fmt.Sprintf("expected 2 rows, got %d", len(rows)))
	}
	if rows[0][0].Str != "Carol" || rows[0][1].Int != 98 {
		panic(fmt.Sprintf("row 0 mismatch: %+v", rows[0]))
	}
	if rows[1][0].Str != "Alice" || rows[1][1].Int != 92 {
		panic(fmt.Sprintf("row 1 mismatch: %+v", rows[1]))
	}

	fmt.Println("OK: projects/p015_sql_parser_exec")
}
