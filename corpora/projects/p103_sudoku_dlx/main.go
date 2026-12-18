package main

import (
	"fmt"
	"math"
)

type dlxNode struct {
	left, right, up, down *dlxNode
	col                   *dlxNode
	size                  int
	rowID                 int
}

type DLX struct {
	header *dlxNode
	cols   []*dlxNode
}

func NewDLX(numCols int) *DLX {
	h := &dlxNode{}
	h.left, h.right, h.up, h.down = h, h, h, h
	cols := make([]*dlxNode, numCols)
	prev := h
	for i := 0; i < numCols; i++ {
		c := &dlxNode{}
		c.up, c.down, c.col = c, c, c
		c.left = prev
		c.right = h
		prev.right = c
		h.left = c
		cols[i] = c
		prev = c
	}
	return &DLX{header: h, cols: cols}
}

func (d *DLX) AddRow(rowID int, colIndices []int) {
	var first *dlxNode
	for _, ci := range colIndices {
		c := d.cols[ci]
		n := &dlxNode{col: c, rowID: rowID}
		// Vertical insert above column header
		n.up = c.up
		n.down = c
		c.up.down = n
		c.up = n
		c.size++
		// Horizontal circular link
		if first == nil {
			n.left, n.right = n, n
			first = n
		} else {
			n.left = first.left
			n.right = first
			first.left.right = n
			first.left = n
		}
	}
}

func cover(c *dlxNode) {
	c.right.left = c.left
	c.left.right = c.right
	for i := c.down; i != c; i = i.down {
		for j := i.right; j != i; j = j.right {
			j.down.up = j.up
			j.up.down = j.down
			j.col.size--
		}
	}
}

func uncover(c *dlxNode) {
	for i := c.up; i != c; i = i.up {
		for j := i.left; j != i; j = j.left {
			j.col.size++
			j.down.up = j
			j.up.down = j
		}
	}
	c.right.left = c
	c.left.right = c
}

func (d *DLX) Solve(limit int) [][]int {
	var solutions [][]int
	var current []int

	var search func()
	search = func() {
		if len(solutions) >= limit {
			return
		}
		if d.header.right == d.header {
			cp := make([]int, len(current))
			copy(cp, current)
			solutions = append(solutions, cp)
			return
		}
		// Choose column with minimum remaining values (MRV)
		var best *dlxNode
		minSize := math.MaxInt
		for c := d.header.right; c != d.header; c = c.right {
			if c.size < minSize {
				minSize = c.size
				best = c
				if minSize == 0 {
					return
				}
			}
		}
		cover(best)
		for r := best.down; r != best; r = r.down {
			current = append(current, r.rowID)
			for j := r.right; j != r; j = j.right {
				cover(j.col)
			}
			search()
			for j := r.left; j != r; j = j.left {
				uncover(j.col)
			}
			current = current[:len(current)-1]
			if len(solutions) >= limit {
				break
			}
		}
		uncover(best)
	}
	search()
	return solutions
}

func solveSudoku(puzzle string) ([9][9]int, int) {
	if len(puzzle) != 81 {
		panic("invalid puzzle length")
	}
	// 324 constraints:
	// 0..80:    cell (r,c) has a digit
	// 81..161:  row r has digit d
	// 162..242: col c has digit d
	// 243..323: box b has digit d
	dlx := NewDLX(324)
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			ch := puzzle[r*9+c]
			dStart, dEnd := 0, 8
			if ch >= '1' && ch <= '9' {
				dStart = int(ch - '1')
				dEnd = dStart
			}
			box := (r/3)*3 + (c / 3)
			for d := dStart; d <= dEnd; d++ {
				rowID := (r*9+c)*9 + d
				dlx.AddRow(rowID, []int{
					r*9 + c,
					81 + r*9 + d,
					162 + c*9 + d,
					243 + box*9 + d,
				})
			}
		}
	}
	sols := dlx.Solve(2)
	var grid [9][9]int
	if len(sols) > 0 {
		for _, rid := range sols[0] {
			d := rid%9 + 1
			cell := rid / 9
			grid[cell/9][cell%9] = d
		}
	}
	return grid, len(sols)
}

func verifySudoku(puzzle string, grid [9][9]int) {
	for r := 0; r < 9; r++ {
		var rowMask, colMask int
		for c := 0; c < 9; c++ {
			ch := puzzle[r*9+c]
			if ch >= '1' && ch <= '9' && grid[r][c] != int(ch-'0') {
				panic("clue overwritten")
			}
			vr := grid[r][c]
			vc := grid[c][r]
			if vr < 1 || vr > 9 || vc < 1 || vc > 9 {
				panic("invalid digit")
			}
			rowMask |= 1 << vr
			colMask |= 1 << vc
		}
		if rowMask != 0x3FE || colMask != 0x3FE {
			panic("row/col constraint violated")
		}
	}
	for br := 0; br < 9; br += 3 {
		for bc := 0; bc < 9; bc += 3 {
			mask := 0
			for dr := 0; dr < 3; dr++ {
				for dc := 0; dc < 3; dc++ {
					mask |= 1 << grid[br+dr][bc+dc]
				}
			}
			if mask != 0x3FE {
				panic("3x3 box constraint violated")
			}
		}
	}
}

func main() {
	puzzles := []string{
		// Classic hard puzzle
		"530070000600195000098000060800060003400803001700020006060000280000419005000080079",
		// Arto Inkala's "AI Escargot" (notoriously difficult 9x9 Sudoku)
		"100007090030020008009600500005300900010080002600004000300000010040000007007000300",
		// Arto Inkala's 2012 "World's Hardest Sudoku"
		"800000000003600000070090200050007000000045700000100030001000068008500010090000400",
	}

	for idx, puz := range puzzles {
		grid, count := solveSudoku(puz)
		if count != 1 {
			panic(fmt.Sprintf("puzzle %d: expected unique solution, got %d", idx, count))
		}
		verifySudoku(puz, grid)
	}

	fmt.Println("OK: projects/p103_sudoku_dlx")
}
