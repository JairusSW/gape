package main

import (
	"fmt"
	"math"
	"math/rand"
)

type GameState interface {
	Clone() GameState
	LegalMoves() []int
	Apply(move int)
	CurrentPlayer() int // 1 or -1
	Winner() (int, bool) // (winner: 1, -1, or 0 for draw; terminal: true/false)
}

type mctsNode struct {
	state    GameState
	parent   *mctsNode
	move     int
	player   int // player who made `move` to reach this node
	untried  []int
	children []*mctsNode
	visits   int
	wins     float64
}

func newMCTSNode(s GameState, parent *mctsNode, move, player int) *mctsNode {
	return &mctsNode{
		state:   s,
		parent:  parent,
		move:    move,
		player:  player,
		untried: s.LegalMoves(),
	}
}

func (n *mctsNode) uctSelect(c float64) *mctsNode {
	bestScore := math.Inf(-1)
	var best *mctsNode
	logParent := math.Log(float64(n.visits))
	for _, ch := range n.children {
		exploit := ch.wins / float64(ch.visits)
		explore := c * math.Sqrt(logParent/float64(ch.visits))
		if s := exploit + explore; s > bestScore {
			bestScore = s
			best = ch
		}
	}
	return best
}

func MCTSBestMove(rootState GameState, iterations int, rng *rand.Rand) int {
	root := newMCTSNode(rootState.Clone(), nil, -1, -rootState.CurrentPlayer())
	const c = 1.41421356

	for iter := 0; iter < iterations; iter++ {
		node := root
		// 1. Selection
		for len(node.untried) == 0 && len(node.children) > 0 {
			node = node.uctSelect(c)
		}
		// 2. Expansion
		if _, done := node.state.Winner(); !done && len(node.untried) > 0 {
			idx := rng.Intn(len(node.untried))
			mv := node.untried[idx]
			node.untried[idx] = node.untried[len(node.untried)-1]
			node.untried = node.untried[:len(node.untried)-1]

			nextState := node.state.Clone()
			mover := nextState.CurrentPlayer()
			nextState.Apply(mv)
			child := newMCTSNode(nextState, node, mv, mover)
			node.children = append(node.children, child)
			node = child
		}
		// 3. Simulation (random playout)
		sim := node.state.Clone()
		winner, done := sim.Winner()
		for !done {
			moves := sim.LegalMoves()
			sim.Apply(moves[rng.Intn(len(moves))])
			winner, done = sim.Winner()
		}
		// 4. Backpropagation
		for cur := node; cur != nil; cur = cur.parent {
			cur.visits++
			if winner == cur.player {
				cur.wins += 1.0
			} else if winner == 0 {
				cur.wins += 0.5
			}
		}
	}

	bestMove := -1
	bestVisits := -1
	for _, ch := range root.children {
		if ch.visits > bestVisits {
			bestVisits = ch.visits
			bestMove = ch.move
		}
	}
	return bestMove
}

// --- Tic-Tac-Toe ---

type TTT struct {
	board [9]int
	turn  int
}

func NewTTT() *TTT { return &TTT{turn: 1} }

func (t *TTT) Clone() GameState {
	cp := *t
	return &cp
}

func (t *TTT) CurrentPlayer() int { return t.turn }

func (t *TTT) LegalMoves() []int {
	if _, done := t.Winner(); done {
		return nil
	}
	var m []int
	for i, v := range t.board {
		if v == 0 {
			m = append(m, i)
		}
	}
	return m
}

func (t *TTT) Apply(move int) {
	t.board[move] = t.turn
	t.turn = -t.turn
}

var tttLines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
	{0, 4, 8}, {2, 4, 6},
}

func (t *TTT) Winner() (int, bool) {
	for _, l := range tttLines {
		if t.board[l[0]] != 0 && t.board[l[0]] == t.board[l[1]] && t.board[l[1]] == t.board[l[2]] {
			return t.board[l[0]], true
		}
	}
	for _, v := range t.board {
		if v == 0 {
			return 0, false
		}
	}
	return 0, true
}

// --- Connect-4 (6x7) ---

type C4 struct {
	cells  [6][7]int
	height [7]int
	turn   int
	moves  int
	winner int
	done   bool
}

func NewC4() *C4 { return &C4{turn: 1} }

func (c *C4) Clone() GameState {
	cp := *c
	return &cp
}

func (c *C4) CurrentPlayer() int { return c.turn }

func (c *C4) LegalMoves() []int {
	if c.done {
		return nil
	}
	var m []int
	for col := 0; col < 7; col++ {
		if c.height[col] < 6 {
			m = append(m, col)
		}
	}
	return m
}

func (c *C4) Apply(col int) {
	r := c.height[col]
	p := c.turn
	c.cells[r][col] = p
	c.height[col]++
	c.moves++
	if c.checkWinFrom(r, col, p) {
		c.winner = p
		c.done = true
	} else if c.moves == 42 {
		c.winner = 0
		c.done = true
	}
	c.turn = -p
}

func (c *C4) checkWinFrom(r, col, p int) bool {
	dirs := [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	for _, d := range dirs {
		cnt := 1
		for _, s := range [2]int{1, -1} {
			rr, cc := r+d[0]*s, col+d[1]*s
			for rr >= 0 && rr < 6 && cc >= 0 && cc < 7 && c.cells[rr][cc] == p {
				cnt++
				rr += d[0] * s
				cc += d[1] * s
			}
		}
		if cnt >= 4 {
			return true
		}
	}
	return false
}

func (c *C4) Winner() (int, bool) { return c.winner, c.done }

func main() {
	rng := rand.New(rand.NewSource(99))

	// 1. Tic-Tac-Toe immediate win & immediate block
	t1 := NewTTT()
	t1.board = [9]int{1, 1, 0, -1, -1, 0, 0, 0, 0}
	t1.turn = 1
	if mv := MCTSBestMove(t1, 400, rng); mv != 2 {
		panic(fmt.Sprintf("TTT missed immediate win: got %d want 2", mv))
	}

	t2 := NewTTT()
	t2.board = [9]int{-1, -1, 0, 1, 0, 0, 0, 0, 1}
	t2.turn = 1
	if mv := MCTSBestMove(t2, 500, rng); mv != 2 {
		panic(fmt.Sprintf("TTT missed forced block: got %d want 2", mv))
	}

	// 2. MCTS vs MCTS full Tic-Tac-Toe game should draw
	game := NewTTT()
	for {
		if w, done := game.Winner(); done {
			if w != 0 {
				panic(fmt.Sprintf("expected TTT draw under strong MCTS, got winner %d", w))
			}
			break
		}
		mv := MCTSBestMove(game, 600, rng)
		game.Apply(mv)
	}

	// 3. Connect-4 immediate win & block
	c1 := NewC4()
	c1.Apply(3) // P1
	c1.Apply(0) // P2
	c1.Apply(3) // P1
	c1.Apply(0) // P2
	c1.Apply(3) // P1
	c1.Apply(1) // P2
	if mv := MCTSBestMove(c1, 600, rng); mv != 3 {
		panic(fmt.Sprintf("C4 missed immediate win: got %d want 3", mv))
	}

	c2 := NewC4()
	c2.Apply(0) // P1
	c2.Apply(1) // P2
	c2.Apply(6) // P1
	c2.Apply(2) // P2
	c2.Apply(6) // P1
	c2.Apply(3) // P2 -> threatens col 4
	if mv := MCTSBestMove(c2, 800, rng); mv != 4 {
		panic(fmt.Sprintf("C4 missed forced block: got %d want 4", mv))
	}

	fmt.Println("OK: projects/p099_mcts_game")
}
