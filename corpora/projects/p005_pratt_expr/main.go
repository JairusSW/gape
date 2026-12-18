package main

import (
	"fmt"
	"math"
	"strconv"
	"unicode"
)

type TokKind int

const (
	TokEOF TokKind = iota
	TokNum
	TokIdent
	TokPlus
	TokMinus
	TokStar
	TokSlash
	TokCaret
	TokLParen
	TokRParen
	TokComma
)

type Token struct {
	Kind TokKind
	Text string
	Num  float64
}

func lex(src string) []Token {
	var out []Token
	for i := 0; i < len(src); {
		r := rune(src[i])
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if unicode.IsDigit(r) || r == '.' {
			start := i
			for i < len(src) && (unicode.IsDigit(rune(src[i])) || src[i] == '.') {
				i++
			}
			v, err := strconv.ParseFloat(src[start:i], 64)
			if err != nil {
				panic(err)
			}
			out = append(out, Token{Kind: TokNum, Text: src[start:i], Num: v})
			continue
		}
		if unicode.IsLetter(r) || r == '_' {
			start := i
			for i < len(src) && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '_') {
				i++
			}
			out = append(out, Token{Kind: TokIdent, Text: src[start:i]})
			continue
		}
		var k TokKind
		switch src[i] {
		case '+':
			k = TokPlus
		case '-':
			k = TokMinus
		case '*':
			k = TokStar
		case '/':
			k = TokSlash
		case '^':
			k = TokCaret
		case '(':
			k = TokLParen
		case ')':
			k = TokRParen
		case ',':
			k = TokComma
		default:
			panic(fmt.Sprintf("unexpected char %q", src[i]))
		}
		out = append(out, Token{Kind: k, Text: src[i : i+1]})
		i++
	}
	out = append(out, Token{Kind: TokEOF})
	return out
}

type Expr interface{ exprNode() }

type NumExpr struct{ Val float64 }
type VarExpr struct{ Name string }
type UnaryExpr struct {
	Op   TokKind
	Expr Expr
}
type BinaryExpr struct {
	Op          TokKind
	Left, Right Expr
}
type CallExpr struct {
	Name string
	Args []Expr
}

func (NumExpr) exprNode()    {}
func (VarExpr) exprNode()    {}
func (UnaryExpr) exprNode()  {}
func (BinaryExpr) exprNode() {}
func (CallExpr) exprNode()   {}

type Parser struct {
	toks []Token
	pos  int
}

func (p *Parser) peek() Token { return p.toks[p.pos] }
func (p *Parser) next() Token { t := p.toks[p.pos]; p.pos++; return t }

func infixBP(k TokKind) (int, int, bool) {
	switch k {
	case TokPlus, TokMinus:
		return 10, 11, true
	case TokStar, TokSlash:
		return 20, 21, true
	case TokCaret:
		return 31, 30, true // right-associative
	}
	return 0, 0, false
}

func (p *Parser) parseExpr(minBP int) Expr {
	t := p.next()
	var lhs Expr
	switch t.Kind {
	case TokNum:
		lhs = NumExpr{Val: t.Num}
	case TokIdent:
		if p.peek().Kind == TokLParen {
			p.next()
			var args []Expr
			if p.peek().Kind != TokRParen {
				for {
					args = append(args, p.parseExpr(0))
					if p.peek().Kind != TokComma {
						break
					}
					p.next()
				}
			}
			if p.next().Kind != TokRParen {
				panic("expected )")
			}
			lhs = CallExpr{Name: t.Text, Args: args}
		} else {
			lhs = VarExpr{Name: t.Text}
		}
	case TokMinus, TokPlus:
		lhs = UnaryExpr{Op: t.Kind, Expr: p.parseExpr(25)}
	case TokLParen:
		lhs = p.parseExpr(0)
		if p.next().Kind != TokRParen {
			panic("expected )")
		}
	default:
		panic("unexpected token: " + t.Text)
	}

	for {
		op := p.peek().Kind
		lBP, rBP, ok := infixBP(op)
		if !ok || lBP < minBP {
			break
		}
		p.next()
		rhs := p.parseExpr(rBP)
		lhs = BinaryExpr{Op: op, Left: lhs, Right: rhs}
	}
	return lhs
}

func Fold(e Expr) Expr {
	switch n := e.(type) {
	case UnaryExpr:
		inner := Fold(n.Expr)
		if num, ok := inner.(NumExpr); ok {
			if n.Op == TokMinus {
				return NumExpr{Val: -num.Val}
			}
			return num
		}
		return UnaryExpr{Op: n.Op, Expr: inner}
	case BinaryExpr:
		l, r := Fold(n.Left), Fold(n.Right)
		ln, lok := l.(NumExpr)
		rn, rok := r.(NumExpr)
		if lok && rok {
			return NumExpr{Val: applyBin(n.Op, ln.Val, rn.Val)}
		}
		return BinaryExpr{Op: n.Op, Left: l, Right: r}
	case CallExpr:
		args := make([]Expr, len(n.Args))
		for i, a := range n.Args {
			args[i] = Fold(a)
		}
		return CallExpr{Name: n.Name, Args: args}
	}
	return e
}

func applyBin(op TokKind, a, b float64) float64 {
	switch op {
	case TokPlus:
		return a + b
	case TokMinus:
		return a - b
	case TokStar:
		return a * b
	case TokSlash:
		return a / b
	case TokCaret:
		return math.Pow(a, b)
	}
	panic("unknown op")
}

func Eval(e Expr, vars map[string]float64) float64 {
	switch n := e.(type) {
	case NumExpr:
		return n.Val
	case VarExpr:
		v, ok := vars[n.Name]
		if !ok {
			panic("undefined var: " + n.Name)
		}
		return v
	case UnaryExpr:
		v := Eval(n.Expr, vars)
		if n.Op == TokMinus {
			return -v
		}
		return v
	case BinaryExpr:
		return applyBin(n.Op, Eval(n.Left, vars), Eval(n.Right, vars))
	case CallExpr:
		args := make([]float64, len(n.Args))
		for i, a := range n.Args {
			args[i] = Eval(a, vars)
		}
		switch n.Name {
		case "sqrt":
			return math.Sqrt(args[0])
		case "max":
			return math.Max(args[0], args[1])
		case "abs":
			return math.Abs(args[0])
		default:
			panic("unknown fn: " + n.Name)
		}
	}
	panic("unknown expr")
}

func parseAndEval(src string, vars map[string]float64) (float64, Expr) {
	p := &Parser{toks: lex(src)}
	ast := p.parseExpr(0)
	folded := Fold(ast)
	return Eval(folded, vars), folded
}

func main() {
	vars := map[string]float64{"x": 3, "y": 4}

	// Precedence & right-associative exponentiation: 2^3^2 = 2^9 = 512
	v, folded := parseAndEval("2 ^ 3 ^ 2", vars)
	if v != 512 {
		panic(fmt.Sprintf("2^3^2 = %v, want 512", v))
	}
	if _, ok := folded.(NumExpr); !ok {
		panic("expected constant expression to fold to NumExpr")
	}

	// Variables, unary minus, and built-in functions
	v, _ = parseAndEval("sqrt(x^2 + y^2) + max(-10, abs(-7)) * (2 + 3)", vars)
	if math.Abs(v-40.0) > 1e-9 {
		panic(fmt.Sprintf("got %v, want 40", v))
	}

	// Partial folding with variables
	v, folded = parseAndEval("(10 + 20) * x - 4 / 2", vars)
	if math.Abs(v-88.0) > 1e-9 {
		panic(fmt.Sprintf("got %v, want 88", v))
	}
	bin := folded.(BinaryExpr)
	if _, ok := bin.Right.(NumExpr); !ok {
		panic("expected right subtree 4/2 to fold")
	}

	fmt.Println("OK: projects/p005_pratt_expr")
}
