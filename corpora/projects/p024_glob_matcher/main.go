package main

import (
	"fmt"
	"strings"
)

func matchSegment(pat, str string) bool {
	pi, si := 0, 0
	starP, starS := -1, -1
	for si < len(str) {
		if pi < len(pat) && pat[pi] == '?' {
			pi++
			si++
		} else if pi < len(pat) && pat[pi] == '*' {
			starP = pi
			starS = si
			pi++
		} else if pi < len(pat) && pat[pi] == '[' {
			closeB := strings.IndexByte(pat[pi:], ']')
			if closeB < 0 {
				return false
			}
			cls := pat[pi+1 : pi+closeB]
			neg := false
			if len(cls) > 0 && (cls[0] == '!' || cls[0] == '^') {
				neg = true
				cls = cls[1:]
			}
			ch := str[si]
			matched := false
			for k := 0; k < len(cls); k++ {
				if k+2 < len(cls) && cls[k+1] == '-' {
					if ch >= cls[k] && ch <= cls[k+2] {
						matched = true
					}
					k += 2
				} else if ch == cls[k] {
					matched = true
				}
			}
			if neg {
				matched = !matched
			}
			if matched {
				pi += closeB + 1
				si++
			} else if starP >= 0 {
				starS++
				si = starS
				pi = starP + 1
			} else {
				return false
			}
		} else if pi < len(pat) && pat[pi] == str[si] {
			pi++
			si++
		} else if starP >= 0 {
			starS++
			si = starS
			pi = starP + 1
		} else {
			return false
		}
	}
	for pi < len(pat) && pat[pi] == '*' {
		pi++
	}
	return pi == len(pat)
}

func matchPathSegments(pSegs, sSegs []string) bool {
	memo := make(map[[2]int]bool)
	var dp func(int, int) bool
	dp = func(pi, si int) bool {
		if pi == len(pSegs) && si == len(sSegs) {
			return true
		}
		if pi == len(pSegs) {
			return false
		}
		key := [2]int{pi, si}
		if v, ok := memo[key]; ok {
			return v
		}
		var res bool
		if pSegs[pi] == "**" {
			// Match zero segments or consume one path segment
			res = dp(pi+1, si) || (si < len(sSegs) && dp(pi, si+1))
		} else if si < len(sSegs) && matchSegment(pSegs[pi], sSegs[si]) {
			res = dp(pi+1, si+1)
		}
		memo[key] = res
		return res
	}
	return dp(0, 0)
}

func MatchGlob(pattern, path string) bool {
	pSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	sSegs := strings.Split(strings.Trim(path, "/"), "/")
	return matchPathSegments(pSegs, sSegs)
}

type IgnoreRule struct {
	Pattern string
	Negate  bool
}

type GitIgnore struct {
	Rules []IgnoreRule
}

func ParseGitIgnore(src string) *GitIgnore {
	gi := &GitIgnore{}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		neg := false
		if strings.HasPrefix(line, "!") {
			neg = true
			line = line[1:]
		}
		if !strings.Contains(line, "/") {
			line = "**/" + line
		}
		gi.Rules = append(gi.Rules, IgnoreRule{Pattern: line, Negate: neg})
	}
	return gi
}

func (g *GitIgnore) IsIgnored(path string) bool {
	ignored := false
	for _, r := range g.Rules {
		if MatchGlob(r.Pattern, path) {
			ignored = !r.Negate
		}
	}
	return ignored
}

func main() {
	if !MatchGlob("src/**/*.go", "src/pkg/http/server.go") {
		panic("expected ** match")
	}
	if !MatchGlob("src/**/*.go", "src/main.go") {
		panic("expected ** zero-dir match")
	}
	if MatchGlob("src/*.go", "src/a/b.go") {
		panic("single * should not cross /")
	}
	if !MatchGlob("file_[0-9][a-z].txt", "file_7k.txt") || MatchGlob("file_[0-9][a-z].txt", "file_7K.txt") {
		panic("char class match failed")
	}

	gi := ParseGitIgnore(`
# Ignore logs and build artifacts
*.log
!important.log
build/**
!build/keep.txt
`)
	if !gi.IsIgnored("app/debug.log") {
		panic("debug.log should be ignored")
	}
	if gi.IsIgnored("app/important.log") {
		panic("important.log should be un-ignored")
	}
	if !gi.IsIgnored("build/out/bin") || gi.IsIgnored("build/keep.txt") {
		panic("build negation rule failed")
	}

	fmt.Println("OK: projects/p024_glob_matcher")
}
