package main

import (
	"fmt"
)

// Dictionary-encoded string column.
type dictColumn struct {
	dict  []string
	index map[string]uint32
	codes []uint32
}

func newDictColumn() *dictColumn {
	return &dictColumn{index: make(map[string]uint32)}
}

func (c *dictColumn) Append(val string) {
	code, ok := c.index[val]
	if !ok {
		code = uint32(len(c.dict))
		c.dict = append(c.dict, val)
		c.index[val] = code
	}
	c.codes = append(c.codes, code)
}

func (c *dictColumn) Get(row int) string {
	return c.dict[c.codes[row]]
}

// Run-Length Encoded int64 column.
type rleRun struct {
	val   int64
	count int
}

type rleColumn struct {
	runs []rleRun
	rows int
}

func (c *rleColumn) Append(val int64) {
	c.rows++
	if n := len(c.runs); n > 0 && c.runs[n-1].val == val {
		c.runs[n-1].count++
		return
	}
	c.runs = append(c.runs, rleRun{val: val, count: 1})
}

func (c *rleColumn) Materialize() []int64 {
	out := make([]int64, 0, c.rows)
	for _, r := range c.runs {
		for i := 0; i < r.count; i++ {
			out = append(out, r.val)
		}
	}
	return out
}

type columnarTable struct {
	region *dictColumn
	year   *rleColumn
	amount []int64
	rows   int
}

func newColumnarTable() *columnarTable {
	return &columnarTable{
		region: newDictColumn(),
		year:   &rleColumn{},
	}
}

func (t *columnarTable) Insert(region string, year, amount int64) {
	t.region.Append(region)
	t.year.Append(year)
	t.amount = append(t.amount, amount)
	t.rows++
}

// Vectorized filter: returns row indices where year >= minYear and amount >= minAmt.
func (t *columnarTable) Filter(minYear, minAmt int64) []int {
	years := t.year.Materialize()
	sel := make([]int, 0, t.rows/2)
	for i := 0; i < t.rows; i++ {
		if years[i] >= minYear && t.amount[i] >= minAmt {
			sel = append(sel, i)
		}
	}
	return sel
}

func (t *columnarTable) SumAmount(sel []int) int64 {
	var total int64
	for _, idx := range sel {
		total += t.amount[idx]
	}
	return total
}

func (t *columnarTable) GroupSumByRegion(sel []int) map[string]int64 {
	// Aggregate directly by dictionary code, then map codes to strings.
	sums := make([]int64, len(t.region.dict))
	seen := make([]bool, len(t.region.dict))
	for _, idx := range sel {
		code := t.region.codes[idx]
		sums[code] += t.amount[idx]
		seen[code] = true
	}
	out := make(map[string]int64)
	for code, ok := range seen {
		if ok {
			out[t.region.dict[code]] = sums[code]
		}
	}
	return out
}

func main() {
	tbl := newColumnarTable()
	regions := []string{"us-east", "us-west", "eu-central", "ap-south"}
	wantTotal := int64(0)
	wantGroup := make(map[string]int64)

	// Insert 400 rows sorted by year to exercise RLE compression.
	for y := int64(2022); y <= 2025; y++ {
		for i := 0; i < 100; i++ {
			reg := regions[(int(y)+i)%len(regions)]
			amt := int64((i*17+int(y))%200 + 10)
			tbl.Insert(reg, y, amt)
			if y >= 2024 && amt >= 100 {
				wantTotal += amt
				wantGroup[reg] += amt
			}
		}
	}

	if len(tbl.region.dict) != 4 {
		panic(fmt.Sprintf("dict size %d != 4", len(tbl.region.dict)))
	}
	if len(tbl.year.runs) != 4 {
		panic(fmt.Sprintf("RLE runs %d != 4", len(tbl.year.runs)))
	}

	sel := tbl.Filter(2024, 100)
	gotTotal := tbl.SumAmount(sel)
	if gotTotal != wantTotal {
		panic(fmt.Sprintf("sum %d != %d", gotTotal, wantTotal))
	}

	gotGroup := tbl.GroupSumByRegion(sel)
	if len(gotGroup) != len(wantGroup) {
		panic("group count mismatch")
	}
	for k, wv := range wantGroup {
		if gotGroup[k] != wv {
			panic(fmt.Sprintf("group %s: got %d want %d", k, gotGroup[k], wv))
		}
	}

	fmt.Println("OK: projects/p032_columnar_store")
}
