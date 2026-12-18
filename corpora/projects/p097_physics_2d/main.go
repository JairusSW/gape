package main

import (
	"fmt"
	"math"
)

type vec2 struct{ x, y float64 }

func (a vec2) add(b vec2) vec2    { return vec2{a.x + b.x, a.y + b.y} }
func (a vec2) sub(b vec2) vec2    { return vec2{a.x - b.x, a.y - b.y} }
func (a vec2) mul(s float64) vec2 { return vec2{a.x * s, a.y * s} }
func (a vec2) dot(b vec2) float64 { return a.x*b.x + a.y*b.y }
func (a vec2) lenSq() float64     { return a.dot(a) }
func (a vec2) len() float64       { return math.Sqrt(a.lenSq()) }

type shapeKind int

const (
	shapeCircle shapeKind = iota
	shapeAABB
)

type Body struct {
	Pos         vec2
	Vel         vec2
	Mass        float64
	InvMass     float64
	Restitution float64
	Kind        shapeKind
	Radius      float64
	HalfW       float64
	HalfH       float64
}

func NewCircle(pos, vel vec2, mass, radius, rest float64) *Body {
	inv := 0.0
	if mass > 0 {
		inv = 1.0 / mass
	}
	return &Body{Pos: pos, Vel: vel, Mass: mass, InvMass: inv, Restitution: rest, Kind: shapeCircle, Radius: radius}
}

func NewAABB(pos, vel vec2, mass, hw, hh, rest float64) *Body {
	inv := 0.0
	if mass > 0 {
		inv = 1.0 / mass
	}
	return &Body{Pos: pos, Vel: vel, Mass: mass, InvMass: inv, Restitution: rest, Kind: shapeAABB, HalfW: hw, HalfH: hh}
}

type manifold struct {
	a, b        *Body
	normal      vec2 // from a to b
	penetration float64
}

func detectCollision(a, b *Body) (manifold, bool) {
	if a.Kind == shapeCircle && b.Kind == shapeCircle {
		return collideCircleCircle(a, b)
	}
	if a.Kind == shapeAABB && b.Kind == shapeAABB {
		return collideAABBAABB(a, b)
	}
	if a.Kind == shapeCircle && b.Kind == shapeAABB {
		return collideCircleAABB(a, b)
	}
	m, ok := collideCircleAABB(b, a)
	if ok {
		m.a, m.b = a, b
		m.normal = m.normal.mul(-1)
	}
	return m, ok
}

func collideCircleCircle(a, b *Body) (manifold, bool) {
	diff := b.Pos.sub(a.Pos)
	rSum := a.Radius + b.Radius
	d2 := diff.lenSq()
	if d2 >= rSum*rSum {
		return manifold{}, false
	}
	d := math.Sqrt(d2)
	normal := vec2{1, 0}
	if d > 1e-9 {
		normal = diff.mul(1 / d)
	}
	return manifold{a: a, b: b, normal: normal, penetration: rSum - d}, true
}

func collideAABBAABB(a, b *Body) (manifold, bool) {
	diff := b.Pos.sub(a.Pos)
	ox := a.HalfW + b.HalfW - math.Abs(diff.x)
	if ox <= 0 {
		return manifold{}, false
	}
	oy := a.HalfH + b.HalfH - math.Abs(diff.y)
	if oy <= 0 {
		return manifold{}, false
	}
	if ox < oy {
		nx := 1.0
		if diff.x < 0 {
			nx = -1.0
		}
		return manifold{a: a, b: b, normal: vec2{nx, 0}, penetration: ox}, true
	}
	ny := 1.0
	if diff.y < 0 {
		ny = -1.0
	}
	return manifold{a: a, b: b, normal: vec2{0, ny}, penetration: oy}, true
}

func collideCircleAABB(c, box *Body) (manifold, bool) {
	diff := box.Pos.sub(c.Pos) // circle -> box
	// Closest point on box to circle center
	cx := math.Max(box.Pos.x-box.HalfW, math.Min(c.Pos.x, box.Pos.x+box.HalfW))
	cy := math.Max(box.Pos.y-box.HalfH, math.Min(c.Pos.y, box.Pos.y+box.HalfH))
	toBox := vec2{cx - c.Pos.x, cy - c.Pos.y}
	d2 := toBox.lenSq()
	if d2 >= c.Radius*c.Radius {
		return manifold{}, false
	}
	d := math.Sqrt(d2)
	if d > 1e-9 {
		return manifold{a: c, b: box, normal: toBox.mul(1 / d), penetration: c.Radius - d}, true
	}
	// Circle center inside box
	if math.Abs(diff.x) > math.Abs(diff.y) {
		nx := 1.0
		if diff.x < 0 {
			nx = -1
		}
		return manifold{a: c, b: box, normal: vec2{nx, 0}, penetration: c.Radius}, true
	}
	ny := 1.0
	if diff.y < 0 {
		ny = -1
	}
	return manifold{a: c, b: box, normal: vec2{0, ny}, penetration: c.Radius}, true
}

func resolveManifold(m manifold) {
	a, b := m.a, m.b
	invSum := a.InvMass + b.InvMass
	if invSum == 0 {
		return
	}
	rv := b.Vel.sub(a.Vel)
	velAlongNormal := rv.dot(m.normal)
	if velAlongNormal < 0 {
		e := math.Min(a.Restitution, b.Restitution)
		j := -(1 + e) * velAlongNormal / invSum
		impulse := m.normal.mul(j)
		a.Vel = a.Vel.sub(impulse.mul(a.InvMass))
		b.Vel = b.Vel.add(impulse.mul(b.InvMass))
	}
	// Positional correction to prevent sinking
	const percent = 0.8
	const slop = 1e-4
	corrMag := math.Max(m.penetration-slop, 0) / invSum * percent
	corr := m.normal.mul(corrMag)
	a.Pos = a.Pos.sub(corr.mul(a.InvMass))
	b.Pos = b.Pos.add(corr.mul(b.InvMass))
}

type World struct {
	Bodies  []*Body
	Gravity vec2
}

func (w *World) Step(dt float64) {
	for _, b := range w.Bodies {
		if b.InvMass > 0 {
			b.Vel = b.Vel.add(w.Gravity.mul(dt))
			b.Pos = b.Pos.add(b.Vel.mul(dt))
		}
	}
	for i := 0; i < len(w.Bodies); i++ {
		for j := i + 1; j < len(w.Bodies); j++ {
			if m, ok := detectCollision(w.Bodies[i], w.Bodies[j]); ok {
				resolveManifold(m)
			}
		}
	}
}

func totalMomentum(bodies []*Body) vec2 {
	var p vec2
	for _, b := range bodies {
		if b.InvMass > 0 {
			p = p.add(b.Vel.mul(b.Mass))
		}
	}
	return p
}

func totalKE(bodies []*Body) float64 {
	ke := 0.0
	for _, b := range bodies {
		if b.InvMass > 0 {
			ke += 0.5 * b.Mass * b.Vel.lenSq()
		}
	}
	return ke
}

func main() {
	// 1. Elastic circle-circle collision: verify momentum, KE, and exact 1D elastic velocities
	b1 := NewCircle(vec2{0, 0}, vec2{4, 0}, 2.0, 1.0, 1.0)
	b2 := NewCircle(vec2{5, 0}, vec2{-2, 0}, 3.0, 1.0, 1.0)
	w1 := &World{Bodies: []*Body{b1, b2}}
	p0 := totalMomentum(w1.Bodies)
	ke0 := totalKE(w1.Bodies)

	for i := 0; i < 200; i++ {
		w1.Step(0.01)
	}
	p1 := totalMomentum(w1.Bodies)
	ke1 := totalKE(w1.Bodies)
	if p1.sub(p0).len() > 1e-6 {
		panic(fmt.Sprintf("momentum not conserved: %v -> %v", p0, p1))
	}
	if math.Abs(ke1-ke0) > 1e-6 {
		panic(fmt.Sprintf("KE not conserved: %.6f -> %.6f", ke0, ke1))
	}
	// Exact elastic 1D solution: v1' = ((m1-m2)*v1 + 2*m2*v2)/(m1+m2) = (-4 - 12)/5 = -3.2
	// v2' = ((m2-m1)*v2 + 2*m1*v1)/(m1+m2) = (-2 + 16)/5 = 2.8
	if math.Abs(b1.Vel.x-(-3.2)) > 1e-5 || math.Abs(b2.Vel.x-2.8) > 1e-5 {
		panic(fmt.Sprintf("elastic velocities mismatch: got (%.4f, %.4f) want (-3.2, 2.8)", b1.Vel.x, b2.Vel.x))
	}

	// 2. Elastic AABB-AABB collision
	a1 := NewAABB(vec2{0, 0}, vec2{3, 0}, 1.0, 0.5, 0.5, 1.0)
	a2 := NewAABB(vec2{3, 0}, vec2{0, 0}, 1.0, 0.5, 0.5, 1.0)
	w2 := &World{Bodies: []*Body{a1, a2}}
	for i := 0; i < 150; i++ {
		w2.Step(0.01)
	}
	if math.Abs(a1.Vel.x) > 1e-5 || math.Abs(a2.Vel.x-3.0) > 1e-5 {
		panic(fmt.Sprintf("AABB momentum transfer failed: a1=%.4f a2=%.4f", a1.Vel.x, a2.Vel.x))
	}

	// 3. Gravity + bounce of circle on static AABB floor (e = 0.7)
	ball := NewCircle(vec2{0, 5.0}, vec2{0, 0}, 1.0, 0.5, 0.7)
	floor := NewAABB(vec2{0, -0.5}, vec2{0, 0}, 0, 10.0, 0.5, 0.7)
	w3 := &World{Bodies: []*Body{ball, floor}, Gravity: vec2{0, -9.81}}

	bounced := false
	peakAfterBounce := 0.0
	for i := 0; i < 400; i++ {
		prevVy := ball.Vel.y
		w3.Step(0.005)
		if ball.Pos.y < ball.Radius-0.05 {
			panic(fmt.Sprintf("ball tunneled through floor: y=%.4f", ball.Pos.y))
		}
		if prevVy < 0 && ball.Vel.y > 0 && !bounced {
			bounced = true
		}
		if bounced && ball.Pos.y > peakAfterBounce {
			peakAfterBounce = ball.Pos.y
		}
	}
	if !bounced {
		panic("ball never bounced off floor")
	}
	// Initial drop height = 5.0 - 0.5 = 4.5, expected bounce height ~ 0.7^2 * 4.5 + 0.5 = 2.705
	if math.Abs(peakAfterBounce-2.705) > 0.25 {
		panic(fmt.Sprintf("unexpected bounce peak: %.3f (expected ~2.705)", peakAfterBounce))
	}

	fmt.Println("OK: projects/p097_physics_2d")
}
