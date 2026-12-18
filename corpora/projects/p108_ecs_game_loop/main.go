package main

import (
	"fmt"
	"math"
	"math/rand"
)

type Entity uint32
type CompMask uint64

const (
	CompPos CompMask = 1 << iota
	CompVel
	CompCollider
	CompHealth
)

type Position struct{ X, Y float64 }
type Velocity struct{ VX, VY float64 }
type Collider struct{ Radius float64 }
type Health struct{ HP int }

// Archetype stores dense Structure-of-Arrays (SoA) columns for entities sharing an exact CompMask.
type Archetype struct {
	Mask      CompMask
	Entities  []Entity
	Positions []Position
	Velocities []Velocity
	Colliders []Collider
	Healths   []Health
}

func (a *Archetype) Len() int { return len(a.Entities) }

type entityLoc struct {
	arch  *Archetype
	row   int
	alive bool
}

type World struct {
	nextID     Entity
	locs       []entityLoc
	archetypes map[CompMask]*Archetype
	arenaW     float64
	arenaH     float64
	collisions int
	destroyed  int
}

func NewWorld(w, h float64) *World {
	return &World{
		archetypes: make(map[CompMask]*Archetype),
		arenaW:     w,
		arenaH:     h,
	}
}

func (w *World) getOrCreateArchetype(mask CompMask) *Archetype {
	if a, ok := w.archetypes[mask]; ok {
		return a
	}
	a := &Archetype{Mask: mask}
	w.archetypes[mask] = a
	return a
}

func (w *World) Spawn(mask CompMask, pos Position, vel Velocity, col Collider, hp Health) Entity {
	id := w.nextID
	w.nextID++
	a := w.getOrCreateArchetype(mask)
	row := len(a.Entities)
	a.Entities = append(a.Entities, id)
	if mask&CompPos != 0 {
		a.Positions = append(a.Positions, pos)
	}
	if mask&CompVel != 0 {
		a.Velocities = append(a.Velocities, vel)
	}
	if mask&CompCollider != 0 {
		a.Colliders = append(a.Colliders, col)
	}
	if mask&CompHealth != 0 {
		a.Healths = append(a.Healths, hp)
	}
	w.locs = append(w.locs, entityLoc{arch: a, row: row, alive: true})
	return id
}

// Destroy performs O(1) swap-remove inside the entity's archetype.
func (w *World) Destroy(e Entity) {
	loc := w.locs[e]
	if !loc.alive {
		return
	}
	a := loc.arch
	row := loc.row
	last := len(a.Entities) - 1
	if row != last {
		moved := a.Entities[last]
		a.Entities[row] = moved
		if a.Mask&CompPos != 0 {
			a.Positions[row] = a.Positions[last]
		}
		if a.Mask&CompVel != 0 {
			a.Velocities[row] = a.Velocities[last]
		}
		if a.Mask&CompCollider != 0 {
			a.Colliders[row] = a.Colliders[last]
		}
		if a.Mask&CompHealth != 0 {
			a.Healths[row] = a.Healths[last]
		}
		w.locs[moved].row = row
	}
	a.Entities = a.Entities[:last]
	if a.Mask&CompPos != 0 {
		a.Positions = a.Positions[:last]
	}
	if a.Mask&CompVel != 0 {
		a.Velocities = a.Velocities[:last]
	}
	if a.Mask&CompCollider != 0 {
		a.Colliders = a.Colliders[:last]
	}
	if a.Mask&CompHealth != 0 {
		a.Healths = a.Healths[:last]
	}
	w.locs[e] = entityLoc{}
	w.destroyed++
}

func (w *World) AddVelocity(e Entity, vel Velocity) {
	loc := w.locs[e]
	if !loc.alive || loc.arch.Mask&CompVel != 0 {
		return
	}
	oldA := loc.arch
	r := loc.row
	var pos Position
	var col Collider
	var hp Health
	if oldA.Mask&CompPos != 0 {
		pos = oldA.Positions[r]
	}
	if oldA.Mask&CompCollider != 0 {
		col = oldA.Colliders[r]
	}
	if oldA.Mask&CompHealth != 0 {
		hp = oldA.Healths[r]
	}
	newMask := oldA.Mask | CompVel
	w.Destroy(e)
	w.destroyed-- // migration is not destruction
	newA := w.getOrCreateArchetype(newMask)
	newRow := len(newA.Entities)
	newA.Entities = append(newA.Entities, e)
	if newMask&CompPos != 0 {
		newA.Positions = append(newA.Positions, pos)
	}
	newA.Velocities = append(newA.Velocities, vel)
	if newMask&CompCollider != 0 {
		newA.Colliders = append(newA.Colliders, col)
	}
	if newMask&CompHealth != 0 {
		newA.Healths = append(newA.Healths, hp)
	}
	w.locs[e] = entityLoc{arch: newA, row: newRow, alive: true}
}

func (w *World) Query(required CompMask) []*Archetype {
	// Collect in deterministic mask order
	var out []*Archetype
	for mask := CompMask(1); mask < 16; mask++ {
		if mask&required == required {
			if a, ok := w.archetypes[mask]; ok && a.Len() > 0 {
				out = append(out, a)
			}
		}
	}
	return out
}

func (w *World) MovementSystem(dt float64) {
	for _, a := range w.Query(CompPos | CompVel) {
		hasCol := a.Mask&CompCollider != 0
		for i := range a.Entities {
			p := &a.Positions[i]
			v := &a.Velocities[i]
			p.X += v.VX * dt
			p.Y += v.VY * dt
			r := 0.0
			if hasCol {
				r = a.Colliders[i].Radius
			}
			if p.X < r {
				p.X = r
				v.VX = math.Abs(v.VX)
			} else if p.X > w.arenaW-r {
				p.X = w.arenaW - r
				v.VX = -math.Abs(v.VX)
			}
			if p.Y < r {
				p.Y = r
				v.VY = math.Abs(v.VY)
			} else if p.Y > w.arenaH-r {
				p.Y = w.arenaH - r
				v.VY = -math.Abs(v.VY)
			}
		}
	}
}

func (w *World) CollisionSystem() {
	archs := w.Query(CompPos | CompVel | CompCollider)
	type ref struct {
		a   *Archetype
		row int
	}
	var bodies []ref
	for _, a := range archs {
		for i := range a.Entities {
			bodies = append(bodies, ref{a: a, row: i})
		}
	}
	for i := 0; i < len(bodies); i++ {
		for j := i + 1; j < len(bodies); j++ {
			bi, bj := bodies[i], bodies[j]
			pi := &bi.a.Positions[bi.row]
			pj := &bj.a.Positions[bj.row]
			ri := bi.a.Colliders[bi.row].Radius
			rj := bj.a.Colliders[bj.row].Radius
			dx := pj.X - pi.X
			dy := pj.Y - pi.Y
			rSum := ri + rj
			d2 := dx*dx + dy*dy
			if d2 < rSum*rSum && d2 > 1e-12 {
				d := math.Sqrt(d2)
				nx, ny := dx/d, dy/d
				vi := &bi.a.Velocities[bi.row]
				vj := &bj.a.Velocities[bj.row]
				rvn := (vj.VX-vi.VX)*nx + (vj.VY-vi.VY)*ny
				if rvn < 0 {
					vi.VX += rvn * nx
					vi.VY += rvn * ny
					vj.VX -= rvn * nx
					vj.VY -= rvn * ny
					w.collisions++
					if bi.a.Mask&CompHealth != 0 {
						bi.a.Healths[bi.row].HP--
					}
					if bj.a.Mask&CompHealth != 0 {
						bj.a.Healths[bj.row].HP--
					}
				}
				overlap := (rSum - d) * 0.5
				pi.X -= nx * overlap
				pi.Y -= ny * overlap
				pj.X += nx * overlap
				pj.Y += ny * overlap
			}
		}
	}
}

func (w *World) CleanupSystem() {
	var toKill []Entity
	for _, a := range w.Query(CompHealth) {
		for i, e := range a.Entities {
			if a.Healths[i].HP <= 0 {
				toKill = append(toKill, e)
			}
		}
	}
	for _, e := range toKill {
		w.Destroy(e)
	}
}

func runSimulation(seed int64) (int, int, float64) {
	rng := rand.New(rand.NewSource(seed))
	w := NewWorld(40, 40)

	// Spawn 20 dynamic combat entities (Pos + Vel + Collider + Health)
	for i := 0; i < 20; i++ {
		w.Spawn(
			CompPos|CompVel|CompCollider|CompHealth,
			Position{X: 3 + rng.Float64()*34, Y: 3 + rng.Float64()*34},
			Velocity{VX: (rng.Float64()*2 - 1) * 14, VY: (rng.Float64()*2 - 1) * 14},
			Collider{Radius: 1.5},
			Health{HP: 3},
		)
	}
	// Spawn 10 immortal movers (Pos + Vel + Collider)
	for i := 0; i < 10; i++ {
		w.Spawn(
			CompPos|CompVel|CompCollider,
			Position{X: 3 + rng.Float64()*34, Y: 3 + rng.Float64()*34},
			Velocity{VX: (rng.Float64()*2 - 1) * 12, VY: (rng.Float64()*2 - 1) * 12},
			Collider{Radius: 1.8},
			Health{},
		)
	}
	// Spawn 5 initially static entities and migrate them to moving via AddVelocity
	for i := 0; i < 5; i++ {
		e := w.Spawn(
			CompPos|CompCollider,
			Position{X: 5 + float64(i)*6, Y: 20},
			Velocity{},
			Collider{Radius: 1.2},
			Health{},
		)
		w.AddVelocity(e, Velocity{VX: 5, VY: -4})
	}

	for tick := 0; tick < 250; tick++ {
		w.MovementSystem(0.05)
		w.CollisionSystem()
		w.CleanupSystem()
	}

	// Verify archetype integrity & compute state checksum
	checksum := 0.0
	aliveCount := 0
	for _, a := range w.Query(CompPos) {
		for i, e := range a.Entities {
			loc := w.locs[e]
			if !loc.alive || loc.arch != a || loc.row != i {
				panic("corrupt entity location index")
			}
			p := a.Positions[i]
			if p.X < -0.5 || p.X > w.arenaW+0.5 || p.Y < -0.5 || p.Y > w.arenaH+0.5 {
				panic("entity escaped arena")
			}
			checksum += p.X*1.3 + p.Y*2.7
			aliveCount++
		}
	}
	if w.collisions == 0 {
		panic("expected collisions in simulation")
	}
	if w.destroyed == 0 {
		panic("expected some destructible entities to be eliminated")
	}
	if aliveCount+w.destroyed != 35 {
		panic("entity conservation violated")
	}
	return w.collisions, w.destroyed, checksum
}

func main() {
	c1, d1, h1 := runSimulation(108)
	c2, d2, h2 := runSimulation(108)
	if c1 != c2 || d1 != d2 || math.Abs(h1-h2) > 1e-12 {
		panic(fmt.Sprintf("non-deterministic ECS simulation: (%d,%d,%.6f) vs (%d,%d,%.6f)", c1, d1, h1, c2, d2, h2))
	}

	fmt.Println("OK: projects/p108_ecs_game_loop")
}
