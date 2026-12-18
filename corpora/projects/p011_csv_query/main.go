package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type CSVTable struct {
	Headers []string
	ColIdx  map[string]int
	Rows    [][]string
}

func ParseCSV(src string) *CSVTable {
	var records [][]string
	var row []string
	var field strings.Builder
	inQuote := false

	for i := 0; i < len(src); i++ {
		ch := src[i]
		if inQuote {
			if ch == '"' {
				if i+1 < len(src) && src[i+1] == '"' {
					field.WriteByte('"')
					i++
				} else {
					inQuote = false
				}
			} else {
				field.WriteByte(ch)
			}
		} else {
			switch ch {
			case '"':
				inQuote = true
			case ',':
				row = append(row, field.String())
				field.Reset()
			case '\r':
				// ignore CR before LF
			case '\n':
				row = append(row, field.String())
				field.Reset()
				if len(row) > 1 || row[0] != "" {
					records = append(records, row)
				}
				row = nil
			default:
				field.WriteByte(ch)
			}
		}
	}
	if field.Len() > 0 || len(row) > 0 {
		row = append(row, field.String())
		records = append(records, row)
	}
	if len(records) == 0 {
		panic("empty CSV")
	}
	colIdx := make(map[string]int, len(records[0]))
	for i, h := range records[0] {
		colIdx[h] = i
	}
	return &CSVTable{Headers: records[0], ColIdx: colIdx, Rows: records[1:]}
}

func (t *CSVTable) Filter(pred func(get func(string) string) bool) *CSVTable {
	var out [][]string
	for _, r := range t.Rows {
		row := r
		get := func(col string) string { return row[t.ColIdx[col]] }
		if pred(get) {
			out = append(out, row)
		}
	}
	return &CSVTable{Headers: t.Headers, ColIdx: t.ColIdx, Rows: out}
}

func (t *CSVTable) Project(cols ...string) *CSVTable {
	idx := make(map[string]int, len(cols))
	for i, c := range cols {
		idx[c] = i
	}
	rows := make([][]string, len(t.Rows))
	for r, row := range t.Rows {
		nr := make([]string, len(cols))
		for i, c := range cols {
			nr[i] = row[t.ColIdx[c]]
		}
		rows[r] = nr
	}
	return &CSVTable{Headers: cols, ColIdx: idx, Rows: rows}
}

type GroupAgg struct {
	Key   string
	Count int
	Sum   float64
	Avg   float64
}

func (t *CSVTable) GroupBy(keyCol, valCol string) []GroupAgg {
	ki := t.ColIdx[keyCol]
	vi := t.ColIdx[valCol]
	acc := make(map[string]*GroupAgg)
	for _, row := range t.Rows {
		k := row[ki]
		v, err := strconv.ParseFloat(row[vi], 64)
		if err != nil {
			panic(err)
		}
		g, ok := acc[k]
		if !ok {
			g = &GroupAgg{Key: k}
			acc[k] = g
		}
		g.Count++
		g.Sum += v
	}
	keys := make([]string, 0, len(acc))
	for k := range acc {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	res := make([]GroupAgg, len(keys))
	for i, k := range keys {
		g := acc[k]
		g.Avg = g.Sum / float64(g.Count)
		res[i] = *g
	}
	return res
}

func main() {
	data := "dept,employee,salary,note\n" +
		"eng,\"Alice, A.\",120000,\"senior \"\"lead\"\"\"\n" +
		"eng,Bob,100000,mid\n" +
		"sales,Carol,90000,west\n" +
		"sales,Dave,110000,east\n" +
		"ops,Eve,80000,night\n"

	tbl := ParseCSV(data)
	if len(tbl.Rows) != 5 {
		panic(fmt.Sprintf("rows = %d", len(tbl.Rows)))
	}
	if tbl.Rows[0][1] != "Alice, A." || tbl.Rows[0][3] != `senior "lead"` {
		panic(fmt.Sprintf("RFC4180 quote handling failed: %q %q", tbl.Rows[0][1], tbl.Rows[0][3]))
	}

	high := tbl.Filter(func(get func(string) string) bool {
		v, _ := strconv.Atoi(get("salary"))
		return v >= 90000
	})
	proj := high.Project("dept", "salary")
	if len(proj.Headers) != 2 || len(proj.Rows) != 4 {
		panic("projection mismatch")
	}

	aggs := proj.GroupBy("dept", "salary")
	if len(aggs) != 2 {
		panic(fmt.Sprintf("expected 2 groups, got %d", len(aggs)))
	}
	if aggs[0].Key != "eng" || math.Abs(aggs[0].Sum-220000) > 1e-6 || math.Abs(aggs[0].Avg-110000) > 1e-6 {
		panic(fmt.Sprintf("eng agg mismatch: %+v", aggs[0]))
	}
	if aggs[1].Key != "sales" || math.Abs(aggs[1].Sum-200000) > 1e-6 || math.Abs(aggs[1].Avg-100000) > 1e-6 {
		panic(fmt.Sprintf("sales agg mismatch: %+v", aggs[1]))
	}

	fmt.Println("OK: projects/p011_csv_query")
}
