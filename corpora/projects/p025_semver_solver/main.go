package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type SemVer struct {
	Major, Minor, Patch int
	Pre                 string
}

func ParseSemVer(s string) SemVer {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if plus := strings.IndexByte(s, '+'); plus >= 0 {
		s = s[:plus]
	}
	pre := ""
	if dash := strings.IndexByte(s, '-'); dash >= 0 {
		pre = s[dash+1:]
		s = s[:dash]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		panic("invalid semver: " + s)
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	pat, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		panic("bad semver numbers: " + s)
	}
	return SemVer{Major: maj, Minor: min, Patch: pat, Pre: pre}
}

func (v SemVer) String() string {
	base := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		return base + "-" + v.Pre
	}
	return base
}

func (a SemVer) Cmp(b SemVer) int {
	if a.Major != b.Major {
		if a.Major < b.Major {
			return -1
		}
		return 1
	}
	if a.Minor != b.Minor {
		if a.Minor < b.Minor {
			return -1
		}
		return 1
	}
	if a.Patch != b.Patch {
		if a.Patch < b.Patch {
			return -1
		}
		return 1
	}
	if a.Pre == b.Pre {
		return 0
	}
	if a.Pre == "" {
		return 1
	}
	if b.Pre == "" {
		return -1
	}
	return strings.Compare(a.Pre, b.Pre)
}

type Constraint func(SemVer) bool

func ParseConstraint(expr string) Constraint {
	parts := strings.Fields(expr)
	var preds []Constraint
	for _, p := range parts {
		switch {
		case strings.HasPrefix(p, "^"):
			lo := ParseSemVer(p[1:])
			var hi SemVer
			if lo.Major > 0 {
				hi = SemVer{Major: lo.Major + 1}
			} else if lo.Minor > 0 {
				hi = SemVer{Minor: lo.Minor + 1}
			} else {
				hi = SemVer{Patch: lo.Patch + 1}
			}
			preds = append(preds, func(v SemVer) bool { return v.Cmp(lo) >= 0 && v.Cmp(hi) < 0 })
		case strings.HasPrefix(p, "~"):
			lo := ParseSemVer(p[1:])
			hi := SemVer{Major: lo.Major, Minor: lo.Minor + 1}
			preds = append(preds, func(v SemVer) bool { return v.Cmp(lo) >= 0 && v.Cmp(hi) < 0 })
		case strings.HasPrefix(p, ">="):
			lo := ParseSemVer(p[2:])
			preds = append(preds, func(v SemVer) bool { return v.Cmp(lo) >= 0 })
		case strings.HasPrefix(p, "<="):
			hi := ParseSemVer(p[2:])
			preds = append(preds, func(v SemVer) bool { return v.Cmp(hi) <= 0 })
		case strings.HasPrefix(p, ">"):
			lo := ParseSemVer(p[1:])
			preds = append(preds, func(v SemVer) bool { return v.Cmp(lo) > 0 })
		case strings.HasPrefix(p, "<"):
			hi := ParseSemVer(p[1:])
			preds = append(preds, func(v SemVer) bool { return v.Cmp(hi) < 0 })
		default:
			eq := ParseSemVer(p)
			preds = append(preds, func(v SemVer) bool { return v.Cmp(eq) == 0 })
		}
	}
	return func(v SemVer) bool {
		for _, fn := range preds {
			if !fn(v) {
				return false
			}
		}
		return true
	}
}

type PkgRelease struct {
	Ver  SemVer
	Deps map[string]string
}

type Registry map[string][]PkgRelease

func Resolve(reg Registry, rootDeps map[string]string) (map[string]SemVer, bool) {
	// Sort each package's releases highest-first to prefer newest compatible versions.
	sorted := make(Registry, len(reg))
	for k, rels := range reg {
		cp := append([]PkgRelease(nil), rels...)
		sort.Slice(cp, func(i, j int) bool { return cp[i].Ver.Cmp(cp[j].Ver) > 0 })
		sorted[k] = cp
	}

	selected := make(map[string]SemVer)
	constraints := make(map[string][]Constraint)

	addReq := func(pkg, expr string) {
		constraints[pkg] = append(constraints[pkg], ParseConstraint(expr))
	}
	rootKeys := make([]string, 0, len(rootDeps))
	for k := range rootDeps {
		rootKeys = append(rootKeys, k)
	}
	sort.Strings(rootKeys)
	for _, k := range rootKeys {
		addReq(k, rootDeps[k])
	}

	satisfiesAll := func(pkg string, v SemVer) bool {
		for _, c := range constraints[pkg] {
			if !c(v) {
				return false
			}
		}
		return true
	}

	var solve func() bool
	solve = func() bool {
		// Find an unresolved package in constraints
		nextPkg := ""
		keys := make([]string, 0, len(constraints))
		for k := range constraints {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if v, ok := selected[k]; ok {
				if !satisfiesAll(k, v) {
					return false
				}
			} else if nextPkg == "" {
				nextPkg = k
			}
		}
		if nextPkg == "" {
			return true
		}
		for _, rel := range sorted[nextPkg] {
			if !satisfiesAll(nextPkg, rel.Ver) {
				continue
			}
			selected[nextPkg] = rel.Ver
			// Save constraint counts to backtrack cleanly
			savedLen := make(map[string]int)
			for dep, expr := range rel.Deps {
				if _, exists := savedLen[dep]; !exists {
					savedLen[dep] = len(constraints[dep])
				}
				constraints[dep] = append(constraints[dep], ParseConstraint(expr))
			}
			if solve() {
				return true
			}
			// Backtrack
			for dep, prev := range savedLen {
				if prev == 0 {
					delete(constraints, dep)
				} else {
					constraints[dep] = constraints[dep][:prev]
				}
			}
			delete(selected, nextPkg)
		}
		return false
	}

	if solve() {
		return selected, true
	}
	return nil, false
}

func main() {
	// Diamond dependency requiring backtracking:
	// app needs A ^1.0.0 and B ^1.0.0
	// A 1.2.0 needs C ^2.0.0 (conflicts with B 1.0.0 which needs C ^1.0.0)
	// A 1.1.0 needs C ~1.2.0 (compatible with B 1.0.0 -> C 1.2.4!)
	reg := Registry{
		"A": {
			{Ver: ParseSemVer("1.2.0"), Deps: map[string]string{"C": "^2.0.0"}},
			{Ver: ParseSemVer("1.1.0"), Deps: map[string]string{"C": "~1.2.0"}},
		},
		"B": {
			{Ver: ParseSemVer("1.0.0"), Deps: map[string]string{"C": ">=1.0.0 <2.0.0"}},
		},
		"C": {
			{Ver: ParseSemVer("2.1.0")},
			{Ver: ParseSemVer("1.3.0")},
			{Ver: ParseSemVer("1.2.4")},
			{Ver: ParseSemVer("1.2.0")},
		},
	}

	sol, ok := Resolve(reg, map[string]string{"A": "^1.0.0", "B": "^1.0.0"})
	if !ok {
		panic("failed to resolve diamond dependency")
	}
	if sol["A"].String() != "1.1.0" || sol["B"].String() != "1.0.0" || sol["C"].String() != "1.2.4" {
		panic(fmt.Sprintf("unexpected solution: %v", sol))
	}

	// Verify prerelease ordering: 1.0.0-alpha < 1.0.0-beta < 1.0.0
	if !(ParseSemVer("1.0.0-alpha").Cmp(ParseSemVer("1.0.0-beta")) < 0 &&
		ParseSemVer("1.0.0-beta").Cmp(ParseSemVer("1.0.0")) < 0) {
		panic("prerelease ordering failed")
	}

	fmt.Println("OK: projects/p025_semver_solver")
}
