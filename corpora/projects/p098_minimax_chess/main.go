package main

import (
	"fmt"
	"math/rand"
)

const (
	rows = 6
	cols = 7
)

type Board struct {
	cells  [rows][cols]int8 // 0=empty, 1=P1, -1=P2
	height [cols]int
	moves  int
	hash   uint64
}

var zobrist [rows][cols][2]uint64

func init() {
	rng := rand.New(rand.NewSource(98))
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			zobrist[r][c][0] = rng.Uint64()
			zobrist[r][c][1] = rng.Uint64()
		}
	}
}

func playerIdx(p int8) int {
	if p == 1 {
		return 0
	}
	return 1
}

func (b *Board) CanPlay(c int) bool {
	return c >= 0 && c < cols && b.height[c] < rows
}

func (b *Board) Play(c int, p int8) {
	r := b.height[c]
	b.cells[r][c] = p
	b.height[c]++
	b.moves++
	b.hash ^= zobrist[r][c][playerIdx(p)]
}

func (b *Board) Undo(c int, p int8) {
	b.height[c]--
	r := b.height[c]
	b.cells[r][c] = 0
	b.moves--
	b.hash ^= zobrist[r][c][playerIdx(p)]
}

func (b *Board) HasWon(p int8) bool {
	// Horizontal
	for r := 0; r < rows; r++ {
		for c := 0; c <= cols-4; c++ {
			if b.cells[r][c] == p && b.cells[r][c+1] == p && b.cells[r][c+2] == p && b.cells[r][c+3] == p {
				return true
			}
		}
	}
	// Vertical
	for r := 0; r <= rows-4; r++ {
		for c := 0; c < cols; c++ {
			if b.cells[r][c] == p && b.cells[r+1][c] == p && b.cells[r+2][c] == p && b.cells[r+3][c] == p {
				return true
			}
		}
	}
	// Diagonal /
	for r := 0; r <= rows-4; r++ {
		for c := 0; c <= cols-4; c++ {
			if b.cells[r][c] == p && b.cells[r+1][c+1] == p && b.cells[r+2][c+2] == p && b.cells[r+3][c+3] == p {
				return true
			}
		}
	}
	// Diagonal \
	for r := 3; r < rows; r++ {
		for c := 0; c <= cols-4; c++ {
			if b.cells[r][c] == p && b.cells[r-1][c+1] == p && b.cells[r-2][c+2] == p && b.cells[r-3][c+3] == p {
				return true
			}
		}
	}
	return false
}

func scoreWindow(a, b, c, d, p int8) int {
	mine, opp := 0, 0
	for _, v := range [4]int8{a, b, c, d} {
		if v == p {
			mine++
		} else if v == -p {
			opp++
		}
	}
	if mine > 0 && opp > 0 {
		return 0
	}
	switch mine {
	case 3:
		return 15
	case 2:
		return 4
	}
	switch opp {
	case 3:
		return -18
	case 2:
		return -4
	}
	return 0
}

func (b *Board) Evaluate(p int8) int {
	score := 0
	// Center column control
	for r := 0; r < rows; r++ {
		if b.cells[r][3] == p {
			score += 3
		} else if b.cells[r][3] == -p {
			score -= 3
		}
	}
	for r := 0; r < rows; r++ {
		for c := 0; c <= cols-4; c++ {
			score += scoreWindow(b.cells[r][c], b.cells[r][c+1], b.cells[r][c+2], b.cells[r][c+3], p)
		}
	}
	for r := 0; r <= rows-4; r++ {
		for c := 0; c < cols; c++ {
			score += scoreWindow(b.cells[r][c], b.cells[r+1][c], b.cells[r+2][c], b.cells[r+3][c], p)
		}
	}
	for r := 0; r <= rows-4; r++ {
		for c := 0; c <= cols-4; c++ {
			score += scoreWindow(b.cells[r][c], b.cells[r+1][c+1], b.cells[r+2][c+2], b.cells[r+3][c+3], p)
		}
	}
	for r := 3; r < rows; r++ {
		for c := 0; c <= cols-4; c++ {
			score += scoreWindow(b.cells[r][c], b.cells[r-1][c+1], b.cells[r-2][c+2], b.cells[r-3][c+3], p)
		}
	}
	return score
}

const (
	ttExact = 0
	ttLower = 1
	ttUpper = 2
	winVal  = 100000
)

type ttEntry struct {
	depth    int
	flag     int8
	score    int
	bestMove int
}

type Engine struct {
	tt    map[uint64]ttEntry
	nodes int
}

var colOrder = [cols]int{3, 2, 4, 1, 5, 0, 6}

func (e *Engine) negamax(b *Board, depth, alpha, beta int, p int8) (int, int) {
	e.nodes++
	if b.HasWon(-p) {
		return -(winVal + depth), -1
	}
	if b.moves == rows*cols {
		return 0, -1
	}
	if depth == 0 {
		return b.Evaluate(p), -1
	}

	origAlpha := alpha
	key := b.hash
	if p == -1 {
		key ^= 0x9e3779b97f4a7c15
	}
	ttMove := -1
	if ent, ok := e.tt[key]; ok {
		ttMove = ent.bestMove
		if ent.depth >= depth {
			if ent.flag == ttExact {
				return ent.score, ent.bestMove
			}
			if ent.flag == ttLower && ent.score > alpha {
				alpha = ent.score
			} else if ent.flag == ttUpper && ent.score < beta {
				beta = ent.score
			}
			if alpha >= beta {
				return ent.score, ent.bestMove
			}
		}
	}

	// Move ordering: TT best move first, then center-out
	var moves [cols]int
	nMoves := 0
	if ttMove >= 0 && b.CanPlay(ttMove) {
		moves[nMoves] = ttMove
		nMoves++
	}
	for _, c := range colOrder {
		if c != ttMove && b.CanPlay(c) {
			moves[nMoves] = c
			nMoves++
		}
	}

	bestScore := -winVal * 2
	bestMove := moves[0]
	for i := 0; i < nMoves; i++ {
		c := moves[i]
		b.Play(c, p)
		sc, _ := e.negamax(b, depth-1, -beta, -alpha, -p)
		sc = -sc
		b.Undo(c, p)
		if sc > bestScore {
			bestScore = sc
			bestMove = c
		}
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}

	flag := int8(ttExact)
	if bestScore <= origAlpha {
		flag = ttUpper
	} else if bestScore >= beta {
		flag = ttLower
	}
	e.tt[key] = ttEntry{depth: depth, flag: flag, score: bestScore, bestMove: bestMove}
	return bestScore, bestMove
}

func (e *Engine) BestMove(b *Board, maxDepth int, p int8) (int, int) {
	bestMove := -1
	bestScore := 0
	for d := 1; d <= maxDepth; d++ {
		bestScore, bestMove = e.negamax(b, d, -winVal*2, winVal*2, p)
		if bestScore > winVal/2 || bestScore < -winVal/2 {
			break
		}
	}
	return bestMove, bestScore
}

func main() {
	eng := &Engine{tt: make(map[uint64]ttEntry)}

	// 1. Immediate winning move test (P1 has 3 in col 2)
	var b1 Board
	b1.Play(2, 1)
	b1.Play(0, -1)
	b1.Play(2, 1)
	b1.Play(0, -1)
	b1.Play(2, 1)
	b1.Play(1, -1)
	mv, sc := eng.BestMove(&b1, 5, 1)
	if mv != 2 || sc < winVal/2 {
		panic(fmt.Sprintf("missed immediate win: move=%d score=%d", mv, sc))
	}

	// 2. Immediate forced block test (P2 has 3 in row 0 at cols 1,2,3; col 0 blocked by P1 -> must play col 4)
	var b2 Board
	b2.Play(0, 1)
	b2.Play(1, -1)
	b2.Play(6, 1)
	b2.Play(2, -1)
	b2.Play(6, 1)
	b2.Play(3, -1)
	mv, _ = eng.BestMove(&b2, 5, 1)
	if mv != 4 {
		panic(fmt.Sprintf("failed to block opponent threat: got col %d want 4", mv))
	}

	// 3. Forced double-threat fork (P1 has pieces at (0,2) and (0,3) with empty (0,1) and (0,4))
	// Playing col 4 or col 1 creates an unstoppable open-ended 3-in-a-row on row 0!
	var b3 Board
	b3.Play(2, 1)
	b3.Play(0, -1)
	b3.Play(3, 1)
	b3.Play(6, -1)
	mv, sc = eng.BestMove(&b3, 6, 1)
	if (mv != 1 && mv != 4) || sc < winVal/2 {
		panic(fmt.Sprintf("failed to find forced double-threat win: move=%d score=%d", mv, sc))
	}

	if len(eng.tt) == 0 || eng.nodes == 0 {
		panic("transposition table unused")
	}

	fmt.Println("OK: projects/p098_minimax_chess")
}
