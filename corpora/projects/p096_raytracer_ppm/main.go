package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
)

type vec3 struct{ x, y, z float64 }

func (a vec3) add(b vec3) vec3  { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec3) sub(b vec3) vec3  { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec3) mul(s float64) vec3 { return vec3{a.x * s, a.y * s, a.z * s} }
func (a vec3) had(b vec3) vec3  { return vec3{a.x * b.x, a.y * b.y, a.z * b.z} }
func (a vec3) dot(b vec3) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec3) len() float64     { return math.Sqrt(a.dot(a)) }
func (a vec3) norm() vec3 {
	l := a.len()
	if l == 0 {
		return vec3{}
	}
	return a.mul(1 / l)
}
func (a vec3) reflect(n vec3) vec3 { return a.sub(n.mul(2 * a.dot(n))) }

type ray struct {
	orig, dir vec3
}

type material struct {
	albedo vec3
	spec   float64
	shine  float64
	refl   float64
}

type sphere struct {
	center vec3
	radius float64
	mat    material
}

type hitRecord struct {
	t      float64
	point  vec3
	normal vec3
	mat    material
}

type scene struct {
	spheres []sphere
	floorY  float64
	light   vec3
}

func (sc *scene) intersect(r ray, tMin, tMax float64) (hitRecord, bool) {
	bestT := tMax
	var rec hitRecord
	hit := false

	for _, sp := range sc.spheres {
		oc := r.orig.sub(sp.center)
		b := oc.dot(r.dir)
		c := oc.dot(oc) - sp.radius*sp.radius
		disc := b*b - c
		if disc < 0 {
			continue
		}
		sq := math.Sqrt(disc)
		t := -b - sq
		if t < tMin || t > bestT {
			t = -b + sq
		}
		if t >= tMin && t < bestT {
			bestT = t
			p := r.orig.add(r.dir.mul(t))
			rec = hitRecord{
				t:      t,
				point:  p,
				normal: p.sub(sp.center).norm(),
				mat:    sp.mat,
			}
			hit = true
		}
	}

	// Checkerboard floor plane y = floorY
	if math.Abs(r.dir.y) > 1e-6 {
		t := (sc.floorY - r.orig.y) / r.dir.y
		if t >= tMin && t < bestT {
			p := r.orig.add(r.dir.mul(t))
			if p.z < 5 && p.z > -40 && math.Abs(p.x) < 40 {
				bestT = t
				cx := int(math.Floor(p.x))
				cz := int(math.Floor(p.z))
				col := vec3{0.85, 0.85, 0.85}
				if (cx+cz)&1 != 0 {
					col = vec3{0.2, 0.25, 0.3}
				}
				rec = hitRecord{
					t:      t,
					point:  p,
					normal: vec3{0, 1, 0},
					mat:    material{albedo: col, spec: 0.25, shine: 16, refl: 0.2},
				}
				hit = true
			}
		}
	}
	return rec, hit
}

func (sc *scene) trace(r ray, depth int) vec3 {
	rec, ok := sc.intersect(r, 1e-4, 1e9)
	if !ok {
		t := 0.5 * (r.dir.y + 1.0)
		return vec3{1, 1, 1}.mul(1 - t).add(vec3{0.45, 0.7, 1.0}.mul(t))
	}

	// Ambient term
	color := rec.mat.albedo.mul(0.15)

	// Shadow ray toward point light
	toLight := sc.light.sub(rec.point)
	lightDist := toLight.len()
	lightDir := toLight.mul(1 / lightDist)
	_, shadowed := sc.intersect(ray{orig: rec.point.add(rec.normal.mul(1e-3)), dir: lightDir}, 1e-4, lightDist)

	if !shadowed {
		diff := math.Max(0, rec.normal.dot(lightDir))
		color = color.add(rec.mat.albedo.mul(diff * 0.85))
		viewDir := r.dir.mul(-1)
		reflDir := lightDir.mul(-1).reflect(rec.normal)
		spec := math.Pow(math.Max(0, viewDir.dot(reflDir)), rec.mat.shine) * rec.mat.spec
		color = color.add(vec3{spec, spec, spec})
	}

	if depth > 0 && rec.mat.refl > 0 {
		rDir := r.dir.reflect(rec.normal).norm()
		rCol := sc.trace(ray{orig: rec.point.add(rec.normal.mul(1e-3)), dir: rDir}, depth-1)
		color = color.mul(1 - rec.mat.refl).add(rCol.mul(rec.mat.refl))
	}
	return color
}

func toByte(v float64) uint8 {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return uint8(math.Sqrt(v)*255 + 0.5)
}

func main() {
	sc := &scene{
		floorY: -1.0,
		light:  vec3{4, 7, 2},
		spheres: []sphere{
			{center: vec3{0, 0, -4}, radius: 1.0, mat: material{albedo: vec3{0.9, 0.2, 0.2}, spec: 0.7, shine: 48, refl: 0.3}},
			{center: vec3{-2.1, -0.2, -5.2}, radius: 0.8, mat: material{albedo: vec3{0.2, 0.8, 0.3}, spec: 0.5, shine: 32, refl: 0.45}},
			{center: vec3{2.0, 0.1, -4.8}, radius: 0.9, mat: material{albedo: vec3{0.2, 0.4, 0.95}, spec: 0.8, shine: 64, refl: 0.5}},
		},
	}

	const width, height = 64, 48
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var ppm bytes.Buffer
	fmt.Fprintf(&ppm, "P6\n%d %d\n255\n", width, height)

	aspect := float64(width) / float64(height)
	fovScale := math.Tan(math.Pi / 6.0)

	var sumLuma float64
	distinctColors := make(map[uint32]struct{})
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			ndcX := (2*(float64(x)+0.5)/float64(width) - 1) * aspect * fovScale
			ndcY := (1 - 2*(float64(y)+0.5)/float64(height)) * fovScale
			r := ray{orig: vec3{0, 0.5, 1.5}, dir: vec3{ndcX, ndcY, -1}.norm()}
			c := sc.trace(r, 3)
			rb, gb, bb := toByte(c.x), toByte(c.y), toByte(c.z)
			img.SetRGBA(x, y, color.RGBA{R: rb, G: gb, B: bb, A: 255})
			ppm.WriteByte(rb)
			ppm.WriteByte(gb)
			ppm.WriteByte(bb)
			sumLuma += 0.299*float64(rb) + 0.587*float64(gb) + 0.114*float64(bb)
			distinctColors[uint32(rb)<<16|uint32(gb)<<8|uint32(bb)] = struct{}{}
		}
	}

	// Verify PPM buffer header + payload length
	ppmBytes := ppm.Bytes()
	header := fmt.Sprintf("P6\n%d %d\n255\n", width, height)
	if len(ppmBytes) != len(header)+width*height*3 {
		panic("PPM byte length mismatch")
	}

	// Encode and decode PNG in memory
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		panic(err)
	}
	decoded, err := png.Decode(&pngBuf)
	if err != nil {
		panic(err)
	}
	if decoded.Bounds().Dx() != width || decoded.Bounds().Dy() != height {
		panic("decoded PNG dimensions mismatch")
	}

	// Verify non-trivial scene rendering (sky, spheres, shadows, reflections)
	avgLuma := sumLuma / float64(width*height)
	if avgLuma < 40 || avgLuma > 220 {
		panic(fmt.Sprintf("unexpected average luminance: %.2f", avgLuma))
	}
	if len(distinctColors) < 400 {
		panic(fmt.Sprintf("too few distinct colors rendered: %d", len(distinctColors)))
	}
	// Center pixel hits the red sphere
	cRed := img.RGBAAt(width/2, height/2)
	if cRed.R <= cRed.G || cRed.R <= cRed.B {
		panic(fmt.Sprintf("expected center pixel to be reddish, got %+v", cRed))
	}

	fmt.Println("OK: projects/p096_raytracer_ppm")
}
