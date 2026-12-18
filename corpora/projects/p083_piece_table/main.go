package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

const (
	bufOrig = 0
	bufAdd  = 1
)

type piece struct {
	source int
	start  int
	length int
}

type PieceTable struct {
	orig        string
	add         strings.Builder
	pieces      []piece
	undoStack   [][]piece
	redoStack   [][]piece
	lineStarts  []int
	linesDirty  bool
}

func NewPieceTable(initial string) *PieceTable {
	pt := &PieceTable{
		orig:       initial,
		linesDirty: true,
	}
	if len(initial) > 0 {
		pt.pieces = []piece{{source: bufOrig, start: 0, length: len(initial)}}
	}
	return pt
}

func clonePieces(ps []piece) []piece {
	cp := make([]piece, len(ps))
	copy(cp, ps)
	return cp
}

func (pt *PieceTable) pushUndo() {
	pt.undoStack = append(pt.undoStack, clonePieces(pt.pieces))
	pt.redoStack = nil
	pt.linesDirty = true
}

func (pt *PieceTable) sliceText(p piece) string {
	if p.source == bufOrig {
		return pt.orig[p.start : p.start+p.length]
	}
	return pt.add.String()[p.start : p.start+p.length]
}

func (pt *PieceTable) Len() int {
	total := 0
	for _, p := range pt.pieces {
		total += p.length
	}
	return total
}

func (pt *PieceTable) Text() string {
	var sb strings.Builder
	sb.Grow(pt.Len())
	addStr := pt.add.String()
	for _, p := range pt.pieces {
		if p.source == bufOrig {
			sb.WriteString(pt.orig[p.start : p.start+p.length])
		} else {
			sb.WriteString(addStr[p.start : p.start+p.length])
		}
	}
	return sb.String()
}

func (pt *PieceTable) Insert(pos int, text string) {
	if len(text) == 0 {
		return
	}
	if pos < 0 || pos > pt.Len() {
		panic("insert position out of range")
	}
	pt.pushUndo()

	addStart := pt.add.Len()
	pt.add.WriteString(text)
	newP := piece{source: bufAdd, start: addStart, length: len(text)}

	if len(pt.pieces) == 0 {
		pt.pieces = []piece{newP}
		return
	}

	var out []piece
	offset := 0
	inserted := false
	for _, p := range pt.pieces {
		if !inserted && pos >= offset && pos <= offset+p.length {
			rel := pos - offset
			if rel > 0 {
				out = append(out, piece{source: p.source, start: p.start, length: rel})
			}
			out = append(out, newP)
			if rel < p.length {
				out = append(out, piece{source: p.source, start: p.start + rel, length: p.length - rel})
			}
			inserted = true
		} else {
			out = append(out, p)
		}
		offset += p.length
	}
	if !inserted {
		out = append(out, newP)
	}
	pt.pieces = coalesce(out)
}

func (pt *PieceTable) Delete(pos, length int) {
	if length <= 0 {
		return
	}
	if pos < 0 || pos+length > pt.Len() {
		panic("delete range out of bounds")
	}
	pt.pushUndo()

	end := pos + length
	var out []piece
	offset := 0
	for _, p := range pt.pieces {
		pStart := offset
		pEnd := offset + p.length
		if pEnd <= pos || pStart >= end {
			out = append(out, p)
		} else {
			if pStart < pos {
				out = append(out, piece{source: p.source, start: p.start, length: pos - pStart})
			}
			if pEnd > end {
				cut := end - pStart
				out = append(out, piece{source: p.source, start: p.start + cut, length: pEnd - end})
			}
		}
		offset = pEnd
	}
	pt.pieces = coalesce(out)
}

func coalesce(ps []piece) []piece {
	if len(ps) <= 1 {
		return ps
	}
	out := ps[:1]
	for _, p := range ps[1:] {
		last := &out[len(out)-1]
		if last.source == p.source && last.start+last.length == p.start {
			last.length += p.length
		} else {
			out = append(out, p)
		}
	}
	return out
}

func (pt *PieceTable) Undo() bool {
	if len(pt.undoStack) == 0 {
		return false
	}
	pt.redoStack = append(pt.redoStack, clonePieces(pt.pieces))
	pt.pieces = pt.undoStack[len(pt.undoStack)-1]
	pt.undoStack = pt.undoStack[:len(pt.undoStack)-1]
	pt.linesDirty = true
	return true
}

func (pt *PieceTable) Redo() bool {
	if len(pt.redoStack) == 0 {
		return false
	}
	pt.undoStack = append(pt.undoStack, clonePieces(pt.pieces))
	pt.pieces = pt.redoStack[len(pt.redoStack)-1]
	pt.redoStack = pt.redoStack[:len(pt.redoStack)-1]
	pt.linesDirty = true
	return true
}

func (pt *PieceTable) rebuildLines() {
	if !pt.linesDirty {
		return
	}
	pt.lineStarts = []int{0}
	addStr := pt.add.String()
	offset := 0
	for _, p := range pt.pieces {
		var s string
		if p.source == bufOrig {
			s = pt.orig[p.start : p.start+p.length]
		} else {
			s = addStr[p.start : p.start+p.length]
		}
		for i := 0; i < len(s); i++ {
			if s[i] == '\n' {
				pt.lineStarts = append(pt.lineStarts, offset+i+1)
			}
		}
		offset += p.length
	}
	pt.linesDirty = false
}

func (pt *PieceTable) LineCount() int {
	pt.rebuildLines()
	return len(pt.lineStarts)
}

func (pt *PieceTable) LineOfOffset(pos int) int {
	pt.rebuildLines()
	idx := sort.SearchInts(pt.lineStarts, pos+1) - 1
	if idx < 0 {
		return 0
	}
	return idx
}

func (pt *PieceTable) Line(lineIdx int) string {
	pt.rebuildLines()
	if lineIdx < 0 || lineIdx >= len(pt.lineStarts) {
		panic("line index out of range")
	}
	start := pt.lineStarts[lineIdx]
	end := pt.Len()
	if lineIdx+1 < len(pt.lineStarts) {
		end = pt.lineStarts[lineIdx+1] - 1 // exclude '\n'
	}
	return pt.Substr(start, end)
}

func (pt *PieceTable) Substr(start, end int) string {
	if start >= end {
		return ""
	}
	var sb strings.Builder
	sb.Grow(end - start)
	addStr := pt.add.String()
	offset := 0
	for _, p := range pt.pieces {
		pStart := offset
		pEnd := offset + p.length
		if pEnd > start && pStart < end {
			lo := start - pStart
			if lo < 0 {
				lo = 0
			}
			hi := end - pStart
			if hi > p.length {
				hi = p.length
			}
			if p.source == bufOrig {
				sb.WriteString(pt.orig[p.start+lo : p.start+hi])
			} else {
				sb.WriteString(addStr[p.start+lo : p.start+hi])
			}
		}
		offset = pEnd
	}
	return sb.String()
}

func main() {
	rng := rand.New(rand.NewSource(83))
	initial := "line one\nline two\nline three"
	pt := NewPieceTable(initial)

	history := []string{initial}
	histIdx := 0

	tokens := []string{"foo", "bar\n", "\nbaz", "12345", " ", "\n", "hello world"}

	for step := 0; step < 250; step++ {
		op := rng.Intn(5)
		cur := history[histIdx]
		switch op {
		case 0, 1: // insert
			pos := rng.Intn(len(cur) + 1)
			tok := tokens[rng.Intn(len(tokens))]
			pt.Insert(pos, tok)
			next := cur[:pos] + tok + cur[pos:]
			history = append(history[:histIdx+1], next)
			histIdx++
		case 2: // delete
			if len(cur) > 0 {
				pos := rng.Intn(len(cur))
				maxL := len(cur) - pos
				if maxL > 12 {
					maxL = 12
				}
				l := rng.Intn(maxL) + 1
				pt.Delete(pos, l)
				next := cur[:pos] + cur[pos+l:]
				history = append(history[:histIdx+1], next)
				histIdx++
			}
		case 3: // undo
			ok := pt.Undo()
			if (histIdx > 0) != ok {
				panic("undo availability mismatch")
			}
			if ok {
				histIdx--
			}
		case 4: // redo
			ok := pt.Redo()
			if (histIdx+1 < len(history)) != ok {
				panic("redo availability mismatch")
			}
			if ok {
				histIdx++
			}
		}

		expected := history[histIdx]
		if pt.Text() != expected {
			panic("text mismatch")
		}
		if step%10 == 0 {
			lines := strings.Split(expected, "\n")
			if pt.LineCount() != len(lines) {
				panic("line count mismatch")
			}
			for i, l := range lines {
				if pt.Line(i) != l {
					panic(fmt.Sprintf("line %d mismatch: got %q want %q", i, pt.Line(i), l))
				}
			}
			if len(expected) > 0 {
				pos := rng.Intn(len(expected))
				expLine := strings.Count(expected[:pos], "\n")
				if pt.LineOfOffset(pos) != expLine {
					panic("LineOfOffset mismatch")
				}
			}
		}
	}

	// Undo all the way to initial, then redo all the way back
	for pt.Undo() {
		histIdx--
		if pt.Text() != history[histIdx] {
			panic("full undo mismatch")
		}
	}
	if histIdx != 0 || pt.Text() != initial {
		panic("did not return to initial state")
	}
	for pt.Redo() {
		histIdx++
		if pt.Text() != history[histIdx] {
			panic("full redo mismatch")
		}
	}
	if histIdx != len(history)-1 {
		panic("did not redo to end")
	}

	fmt.Println("OK: projects/p083_piece_table")
}
