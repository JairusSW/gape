package main

import (
	"fmt"
	"math/rand"
)

type Clause []int // positive k => x_k, negative -k => !x_k (1-indexed)

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func evalLit(lit int, assign []int8) int8 {
	v := assign[absInt(lit)]
	if v == 0 {
		return 0
	}
	if lit < 0 {
		return -v
	}
	return v
}

func dpll(clauses []Clause, numVars int, assign []int8) ([]int8, bool) {
	// Work on a local copy of assign so backtracking is clean
	cur := make([]int8, len(assign))
	copy(cur, assign)

	// Unit propagation loop
	for {
		propagated := false
		for _, cl := range clauses {
			sat := false
			unassignedCount := 0
			lastUnassigned := 0
			for _, lit := range cl {
				e := evalLit(lit, cur)
				if e == 1 {
					sat = true
					break
				}
				if e == 0 {
					unassignedCount++
					lastUnassigned = lit
				}
			}
			if sat {
				continue
			}
			if unassignedCount == 0 {
				return nil, false // conflict
			}
			if unassignedCount == 1 {
				v := absInt(lastUnassigned)
				if lastUnassigned > 0 {
					cur[v] = 1
				} else {
					cur[v] = -1
				}
				propagated = true
			}
		}
		if !propagated {
			break
		}
	}

	// Pure literal elimination & check if all clauses satisfied
	seenPos := make([]bool, numVars+1)
	seenNeg := make([]bool, numVars+1)
	allSat := true
	bestVar := 0
	bestClauseLen := 1 << 30

	for _, cl := range clauses {
		sat := false
		unassigned := 0
		firstUn := 0
		for _, lit := range cl {
			e := evalLit(lit, cur)
			if e == 1 {
				sat = true
				break
			}
			if e == 0 {
				unassigned++
				if firstUn == 0 {
					firstUn = absInt(lit)
				}
			}
		}
		if sat {
			continue
		}
		allSat = false
		if unassigned < bestClauseLen {
			bestClauseLen = unassigned
			bestVar = firstUn
		}
		for _, lit := range cl {
			if evalLit(lit, cur) == 0 {
				if lit > 0 {
					seenPos[lit] = true
				} else {
					seenNeg[-lit] = true
				}
			}
		}
	}
	if allSat {
		return cur, true
	}

	pureAssigned := false
	for v := 1; v <= numVars; v++ {
		if cur[v] != 0 {
			continue
		}
		if seenPos[v] && !seenNeg[v] {
			cur[v] = 1
			pureAssigned = true
		} else if seenNeg[v] && !seenPos[v] {
			cur[v] = -1
			pureAssigned = true
		}
	}
	if pureAssigned {
		return dpll(clauses, numVars, cur)
	}

	// Branch on variable from shortest unsatisfied clause
	cur[bestVar] = 1
	if sol, ok := dpll(clauses, numVars, cur); ok {
		return sol, true
	}
	cur[bestVar] = -1
	return dpll(clauses, numVars, cur)
}

func verifyModel(clauses []Clause, model []int8) bool {
	for _, cl := range clauses {
		sat := false
		for _, lit := range cl {
			if evalLit(lit, model) == 1 {
				sat = true
				break
			}
		}
		if !sat {
			return false
		}
	}
	return true
}

func buildPigeonhole(pigeons, holes int) ([]Clause, int) {
	v := func(p, h int) int { return p*holes + h + 1 }
	var clauses []Clause
	// Each pigeon in at least one hole
	for p := 0; p < pigeons; p++ {
		cl := make(Clause, holes)
		for h := 0; h < holes; h++ {
			cl[h] = v(p, h)
		}
		clauses = append(clauses, cl)
	}
	// No two pigeons in same hole
	for h := 0; h < holes; h++ {
		for p1 := 0; p1 < pigeons; p1++ {
			for p2 := p1 + 1; p2 < pigeons; p2++ {
				clauses = append(clauses, Clause{-v(p1, h), -v(p2, h)})
			}
		}
	}
	return clauses, pigeons * holes
}

func buildNQueens(n int) ([]Clause, int) {
	v := func(r, c int) int { return r*n + c + 1 }
	var clauses []Clause
	// At least one queen per row
	for r := 0; r < n; r++ {
		cl := make(Clause, n)
		for c := 0; c < n; c++ {
			cl[c] = v(r, c)
		}
		clauses = append(clauses, cl)
	}
	// Pairwise non-attacking constraints (rows, cols, diagonals)
	for r1 := 0; r1 < n; r1++ {
		for c1 := 0; c1 < n; c1++ {
			for r2 := r1; r2 < n; r2++ {
				for c2 := 0; c2 < n; c2++ {
					if r1 == r2 && c2 <= c1 {
						continue
					}
					if r1 == r2 || c1 == c2 || absInt(r1-r2) == absInt(c1-c2) {
						clauses = append(clauses, Clause{-v(r1, c1), -v(r2, c2)})
					}
				}
			}
		}
	}
	return clauses, n * n
}

func main() {
	rng := rand.New(rand.NewSource(102))

	// 1. Planted-solution 3-SAT (30 vars, 120 clauses)
	const nVars = 30
	planted := make([]int8, nVars+1)
	for i := 1; i <= nVars; i++ {
		if rng.Intn(2) == 0 {
			planted[i] = 1
		} else {
			planted[i] = -1
		}
	}
	var satClauses []Clause
	for c := 0; c < 120; c++ {
		cl := make(Clause, 3)
		for k := 0; k < 3; k++ {
			v := rng.Intn(nVars) + 1
			if rng.Intn(2) == 0 {
				cl[k] = v
			} else {
				cl[k] = -v
			}
		}
		// Ensure planted assignment satisfies the clause
		if !verifyModel([]Clause{cl}, planted) {
			v := absInt(cl[0])
			cl[0] = v * int(planted[v])
		}
		satClauses = append(satClauses, cl)
	}
	sol, ok := dpll(satClauses, nVars, make([]int8, nVars+1))
	if !ok || !verifyModel(satClauses, sol) {
		panic("DPLL failed on satisfiable 3-SAT")
	}

	// 2. Unsatisfiable Pigeonhole Principle PHP(4, 3)
	phpClauses, phpVars := buildPigeonhole(4, 3)
	if _, ok := dpll(phpClauses, phpVars, make([]int8, phpVars+1)); ok {
		panic("DPLL erroneously satisfied PHP(4,3)")
	}

	// 3. 8-Queens via SAT
	qClauses, qVars := buildNQueens(8)
	qSol, ok := dpll(qClauses, qVars, make([]int8, qVars+1))
	if !ok || !verifyModel(qClauses, qSol) {
		panic("DPLL failed on 8-Queens")
	}
	var queens [][2]int
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			if qSol[r*8+c+1] == 1 {
				queens = append(queens, [2]int{r, c})
			}
		}
	}
	if len(queens) != 8 {
		panic(fmt.Sprintf("expected 8 queens, got %d", len(queens)))
	}
	for i := 0; i < 8; i++ {
		for j := i + 1; j < 8; j++ {
			r1, c1 := queens[i][0], queens[i][1]
			r2, c2 := queens[j][0], queens[j][1]
			if r1 == r2 || c1 == c2 || absInt(r1-r2) == absInt(c1-c2) {
				panic("queens attack each other")
			}
		}
	}

	fmt.Println("OK: projects/p102_sat_dpll")
}
