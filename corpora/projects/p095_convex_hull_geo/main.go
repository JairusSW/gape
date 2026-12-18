package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type Vec2 struct {
	X, Y float64
}

func cross(o, a, b Vec2) float64 {
	return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
}

func dist2(a, b Vec2) float64 {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx + dy*dy
}

// Andrew's Monotone Chain Convex Hull (CCW order, no duplicate endpoint).
func convexHull(pts []Vec2) []Vec2 {
	if len(pts) <= 1 {
		return append([]Vec2(nil), pts...)
	}
	sorted := append([]Vec2(nil), pts...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].X != sorted[j].X {
			return sorted[i].X < sorted[j].X
		}
		return sorted[i].Y < sorted[j].Y
	})
	// Deduplicate
	uniq := sorted[:1]
	for _, p := range sorted[1:] {
		if p != uniq[len(uniq)-1] {
			uniq = append(uniq, p)
		}
	}
	if len(uniq) <= 2 {
		return uniq
	}

	lower := make([]Vec2, 0, len(uniq))
	for _, p := range uniq {
		for len(lower) >= 2 && cross(lower[len(lower)-2], lower[len(lower)-1], p) <= 0 {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}
	upper := make([]Vec2, 0, len(uniq))
	for i := len(uniq) - 1; i >= 0; i-- {
		p := uniq[i]
		for len(upper) >= 2 && cross(upper[len(upper)-2], upper[len(upper)-1], p) <= 0 {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}
	return append(lower[:len(lower)-1], upper[:len(upper)-1]...)
}

// Rotating calipers diameter on a CCW convex hull.
func hullDiameterSq(hull []Vec2) float64 {
	n := len(hull)
	if n <= 1 {
		return 0
	}
	if n == 2 {
		return dist2(hull[0], hull[1])
	}
	best := 0.0
	j := 1
	for i := 0; i < n; i++ {
		ni := (i + 1) % n
		for {
			nj := (j + 1) % n
			if math.Abs(cross(hull[i], hull[ni], hull[nj])) > math.Abs(cross(hull[i], hull[ni], hull[j])) {
				j = nj
			} else {
				break
			}
		}
		if d := dist2(hull[i], hull[j]); d > best {
			best = d
		}
		if d := dist2(hull[ni], hull[j]); d > best {
			best = d
		}
	}
	return best
}

// Shoelace formula for polygon area.
func polygonArea(poly []Vec2) float64 {
	n := len(poly)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		sum += poly[i].X*poly[j].Y - poly[j].X*poly[i].Y
	}
	return math.Abs(sum) * 0.5
}

func onSegment(a, b, p Vec2) bool {
	const eps = 1e-9
	return math.Abs(cross(a, b, p)) <= eps &&
		p.X >= math.Min(a.X, b.X)-eps && p.X <= math.Max(a.X, b.X)+eps &&
		p.Y >= math.Min(a.Y, b.Y)-eps && p.Y <= math.Max(a.Y, b.Y)+eps
}

func orient(a, b, c Vec2) int {
	const eps = 1e-9
	v := cross(a, b, c)
	if v > eps {
		return 1
	}
	if v < -eps {
		return -1
	}
	return 0
}

func segmentsIntersect(a, b, c, d Vec2) bool {
	o1 := orient(a, b, c)
	o2 := orient(a, b, d)
	o3 := orient(c, d, a)
	o4 := orient(c, d, b)
	if o1 != o2 && o3 != o4 {
		return true
	}
	if o1 == 0 && onSegment(a, b, c) {
		return true
	}
	if o2 == 0 && onSegment(a, b, d) {
		return true
	}
	if o3 == 0 && onSegment(c, d, a) {
		return true
	}
	if o4 == 0 && onSegment(c, d, b) {
		return true
	}
	return false
}

func main() {
	rng := rand.New(rand.NewSource(95))

	// 1. Convex Hull + Rotating Calipers Diameter vs O(N^2) brute-force
	pts := make([]Vec2, 250)
	for i := range pts {
		pts[i] = Vec2{X: rng.Float64()*200 - 100, Y: rng.Float64()*200 - 100}
	}
	hull := convexHull(pts)
	if len(hull) < 3 {
		panic("hull too small")
	}

	// Verify strict CCW convexity and that every input point is on/left of every hull edge
	for i := 0; i < len(hull); i++ {
		a := hull[i]
		b := hull[(i+1)%len(hull)]
		c := hull[(i+2)%len(hull)]
		if cross(a, b, c) <= 0 {
			panic("hull not strictly convex CCW")
		}
		for _, p := range pts {
			if cross(a, b, p) < -1e-9 {
				panic("point lies outside convex hull")
			}
		}
	}

	// Verify rotating calipers diameter matches brute-force farthest pair
	caliperDiamSq := hullDiameterSq(hull)
	bruteDiamSq := 0.0
	for i := 0; i < len(pts); i++ {
		for j := i + 1; j < len(pts); j++ {
			if d := dist2(pts[i], pts[j]); d > bruteDiamSq {
				bruteDiamSq = d
			}
		}
	}
	if math.Abs(caliperDiamSq-bruteDiamSq) > 1e-6 {
		panic(fmt.Sprintf("diameter mismatch: calipers=%.6f brute=%.6f", caliperDiamSq, bruteDiamSq))
	}

	// 2. Verify Polygon Area on regular hexagon (radius 10 => area = 150*sqrt(3))
	hex := make([]Vec2, 6)
	for i := 0; i < 6; i++ {
		ang := float64(i) * math.Pi / 3.0
		hex[i] = Vec2{X: 10 * math.Cos(ang), Y: 10 * math.Sin(ang)}
	}
	expArea := 150.0 * math.Sqrt(3)
	if got := polygonArea(hex); math.Abs(got-expArea) > 1e-9 {
		panic(fmt.Sprintf("hexagon area mismatch: got %.6f want %.6f", got, expArea))
	}

	// 3. Verify Segment Intersection edge cases
	if !segmentsIntersect(Vec2{0, 0}, Vec2{4, 4}, Vec2{0, 4}, Vec2{4, 0}) {
		panic("expected X intersection")
	}
	if segmentsIntersect(Vec2{0, 0}, Vec2{4, 0}, Vec2{0, 1}, Vec2{4, 1}) {
		panic("parallel segments should not intersect")
	}
	if !segmentsIntersect(Vec2{0, 0}, Vec2{5, 0}, Vec2{3, 0}, Vec2{8, 0}) {
		panic("overlapping collinear segments should intersect")
	}
	if segmentsIntersect(Vec2{0, 0}, Vec2{2, 0}, Vec2{3, 0}, Vec2{5, 0}) {
		panic("disjoint collinear segments should not intersect")
	}
	if !segmentsIntersect(Vec2{0, 0}, Vec2{2, 2}, Vec2{2, 2}, Vec2{4, 0}) {
		panic("shared endpoint should intersect")
	}

	fmt.Println("OK: projects/p095_convex_hull_geo")
}
