package main

import (
	"fmt"
	"strings"
)

type EditKind byte

const (
	EditEqual EditKind = '='
	EditIns   EditKind = '+'
	EditDel   EditKind = '-'
)

type Edit struct {
	Kind EditKind
	Line string
}

// MyersDiff computes a shortest edit script between a and b in O((N+M)D) time.
func MyersDiff(a, b []string) []Edit {
	n, m := len(a), len(b)
	maxD := n + m
	offset := maxD
	v := make([]int, 2*maxD+1)
	var trace [][]int

	foundD := -1
	for d := 0; d <= maxD; d++ {
		snap := make([]int, len(v))
		copy(snap, v)
		trace = append(trace, snap)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[k-1+offset] < v[k+1+offset]) {
				x = v[k+1+offset] // insert
			} else {
				x = v[k-1+offset] + 1 // delete
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[k+offset] = x
			if x >= n && y >= m {
				foundD = d
				break
			}
		}
		if foundD >= 0 {
			break
		}
	}

	// Backtrack to construct edits
	var rev []Edit
	x, y := n, m
	for d := foundD; d > 0; d-- {
		prev := trace[d]
		k := x - y
		var prevK int
		if k == -d || (k != d && prev[k-1+offset] < prev[k+1+offset]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := prev[prevK+offset]
		prevY := prevX - prevK
		for x > prevX && y > prevY {
			rev = append(rev, Edit{Kind: EditEqual, Line: a[x-1]})
			x--
			y--
		}
		if x == prevX {
			rev = append(rev, Edit{Kind: EditIns, Line: b[y-1]})
			y--
		} else {
			rev = append(rev, Edit{Kind: EditDel, Line: a[x-1]})
			x--
		}
	}
	for x > 0 && y > 0 {
		rev = append(rev, Edit{Kind: EditEqual, Line: a[x-1]})
		x--
		y--
	}
	// Reverse
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func FormatUnified(edits []Edit) string {
	var sb strings.Builder
	sb.WriteString("--- a\n+++ b\n")
	oldCount, newCount := 0, 0
	for _, e := range edits {
		if e.Kind != EditIns {
			oldCount++
		}
		if e.Kind != EditDel {
			newCount++
		}
	}
	fmt.Fprintf(&sb, "@@ -1,%d +1,%d @@\n", oldCount, newCount)
	for _, e := range edits {
		switch e.Kind {
		case EditEqual:
			sb.WriteString(" " + e.Line + "\n")
		case EditDel:
			sb.WriteString("-" + e.Line + "\n")
		case EditIns:
			sb.WriteString("+" + e.Line + "\n")
		}
	}
	return sb.String()
}

func ApplyUnified(orig []string, patch string) []string {
	lines := strings.Split(strings.TrimRight(patch, "\n"), "\n")
	var out []string
	idx := 0
	for _, ln := range lines {
		if strings.HasPrefix(ln, "---") || strings.HasPrefix(ln, "+++") || strings.HasPrefix(ln, "@@") {
			continue
		}
		if len(ln) == 0 {
			continue
		}
		switch ln[0] {
		case ' ':
			if orig[idx] != ln[1:] {
				panic(fmt.Sprintf("context mismatch at %d: %q != %q", idx, orig[idx], ln[1:]))
			}
			out = append(out, orig[idx])
			idx++
		case '-':
			if orig[idx] != ln[1:] {
				panic(fmt.Sprintf("delete mismatch at %d", idx))
			}
			idx++
		case '+':
			out = append(out, ln[1:])
		}
	}
	return out
}

func main() {
	a := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta"}
	b := []string{"alpha", "BETA", "gamma", "delta", "eta", "zeta", "omega"}

	edits := MyersDiff(a, b)
	// Minimum edit distance: del beta, ins BETA, del epsilon, ins eta, ins omega = 5
	changes := 0
	for _, e := range edits {
		if e.Kind != EditEqual {
			changes++
		}
	}
	if changes != 5 {
		panic(fmt.Sprintf("expected 5 edits, got %d: %v", changes, edits))
	}

	patch := FormatUnified(edits)
	patched := ApplyUnified(a, patch)
	if strings.Join(patched, "\n") != strings.Join(b, "\n") {
		panic(fmt.Sprintf("patched mismatch:\ngot:  %v\nwant: %v", patched, b))
	}

	// Identical inputs should produce 0 changes
	same := MyersDiff(a, a)
	for _, e := range same {
		if e.Kind != EditEqual {
			panic("expected 0 edits for identical slices")
		}
	}

	fmt.Println("OK: projects/p027_diff_myers")
}
