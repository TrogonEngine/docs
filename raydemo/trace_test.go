package main

import (
	"bytes"
	"math"
	"testing"
)

func TestRoomReflection(t *testing.T) {
	s := makeScene(true, 0, .09)
	d := s.balls[0].center.sub(s.eye).unit()
	rng := sampler(7)
	if c := s.trace(s.eye, d, &rng, 0); c != (vec{}) {
		t.Fatal("mirror returned light without a secondary ray")
	}
	var sum vec
	for range 128 {
		sum = sum.add(s.trace(s.eye, d, &rng, 4))
	}
	if !(sum.dot(sum) > 0) {
		t.Fatal("no reflected radiance")
	}
}

func TestProgressiveRender(t *testing.T) {
	for _, room := range []bool{false, true} {
		scene := makeScene(room, 0, .09)
		full, progressive := newFilm(scene, 64, 36, 4), newFilm(scene, 64, 36, 4)
		for range 4 {
			full.pass()
			progressive.pass()
			progressive.resolve()
		}
		full.resolve()
		if !bytes.Equal(full.pixels, progressive.pixels) {
			t.Fatal("preview filtering changed later samples")
		}
		for i, p := range full.sums {
			if !(p.x >= 0 && p.y >= 0 && p.z >= 0 && p.dot(p) < 1e9) {
				t.Fatalf("invalid light at pixel %d: %v", i, p)
			}
		}
	}
}

func BenchmarkTracePass(b *testing.B) {
	for _, name := range []string{"room", "lighting"} {
		b.Run(name, func(b *testing.B) {
			f := newFilm(makeScene(name == "room", 0, .09), 160, 90, 4)
			b.ReportAllocs()
			for b.Loop() {
				f.pass()
			}
		})
	}
}

// Compare with a strip covering the entire scene, which forces every bulb
// through the individual visibility and lighting tests.
func TestLightStripBounds(t *testing.T) {
	for _, angle := range []float64{-.55, 0, .55} {
		s := makeScene(false, angle, .09)
		full := *s
		full.strip.lo = vec{-1e6, -1e6, -1e6}
		full.strip.hi = vec{1e6, 1e6, 1e6}
		a, b := newFilm(s, 96, 54, 4), newFilm(&full, 96, 54, 4)
		for range 3 {
			a.pass()
			b.pass()
		}
		for i, v := range a.sums {
			if v != b.sums[i] {
				t.Fatalf("angle %g pixel %d lost a light: %v vs %v", angle, i, v, b.sums[i])
			}
		}
	}
}

// A horizontal receiver under a spherical lamp gets the same penumbra
// when the occluder turns a quarter turn around the vertical axis.
func TestSphericalPenumbra(t *testing.T) {
	s := scene{lights: []lamp{{vec{0, 2, 0}, white, .5}}, strip: lightStrip{firstLight: 1}}
	receiver := vec{0, eps, 0}
	rng := sampler(123)
	point := s.direct(receiver, up, &rng).x
	s.softness = .1
	s.lights[0].color = vec{}
	ambient := s.direct(receiver, up, &rng).x
	s.lights[0].color = white
	visibility := func(lo, hi vec) float64 {
		s.blocks = []box{{lo, hi, plaster}}
		const samples = 4096
		sum := 0.
		for range samples {
			sum += s.direct(receiver, up, &rng).x
		}
		return (sum/samples - ambient) / (point - ambient)
	}
	a := visibility(vec{.08, .95, -1}, vec{1, 1.05, 1})
	b := visibility(vec{-1, .95, .08}, vec{1, 1.05, 1})
	if !(a >= .6 && a <= .8 && math.Abs(a-b) <= .04) {
		t.Fatalf("expected matching partial visibility across axes, got %g and %g", a, b)
	}
	t.Logf("partial visibility %.4f and %.4f", a, b)
}

func TestSphereLightRays(t *testing.T) {
	rng := sampler(88)
	const dist, radius = 2., .5
	for _, axis := range []vec{up, {0, 0, 1}, {0, 0, -1}, vec{1, -2, -3}.unit()} {
		for range 128 {
			wi, limit, projection := rng.sphereLight(axis, dist, radius)
			offset := wi.scale(limit).sub(axis.scale(dist))
			if !(math.Abs(wi.dot(wi)-1) < 1e-12 && math.Abs(wi.dot(axis)-projection) < 1e-12 && math.Abs(offset.dot(offset)-radius*radius) < 1e-12 && offset.dot(wi) <= 0) {
				t.Fatalf("ray %v did not reach the near surface around %v at distance %g", wi, axis, limit)
			}
		}
	}
}

// An emitter seen in the mirror should bypass denoising just as it would
// when viewed directly. Its radiance must not spread to its neighbours.
func TestReflectedEmitter(t *testing.T) {
	s := &scene{
		eye: vec{0, 1, 3}, forward: vec{0, 0, -1}, right: vec{.007, 0, 0},
		strip:  lightStrip{firstBall: 2},
		blocks: []box{{vec{-1, 0, 5}, vec{1, 2, 5.1}, plaster}},
		balls: []ball{
			{vec{0, 1, 0}, 1, chrome},
			{vec{0, 1, 4}, .05, material{white, 0, true}},
		},
	}
	f := newFilm(s, 3, 1, 1)
	f.samples = 16
	f.sums[1] = white.scale(16)
	f.resolve()
	if f.pixels[0] != 0 || f.pixels[4] != channel(.5) || f.pixels[8] != 0 {
		t.Fatalf("reflected lamp bled across the mirror: %v", f.pixels)
	}
}

// On an odd-sized film the optical axis must pass through the centre
// of the middle pixel. The guide and every jittered ray should hit this
// emitter, whose radius just covers that pixel's corners.
func TestOddFilmCenter(t *testing.T) {
	s := &scene{
		eye: vec{0, 1, 0}, forward: vec{0, 0, -1}, right: vec{.25, 0, 0}, vertical: vec{0, .25, 0},
		balls: []ball{{vec{0, 1, -1}, .08, material{white, 0, true}}},
		strip: lightStrip{firstBall: 1},
	}
	f := newFilm(s, 7, 5, 1)
	for range 64 {
		f.pass()
	}
	if got := f.sums[2*7+3]; got != white.scale(64) {
		t.Fatalf("middle pixel saw background: %v", got)
	}
}

func BenchmarkResolveHD(b *testing.B) {
	f := newFilm(makeScene(false, 0, .09), 1280, 720, 4)
	f.pass()
	for i := range f.sums {
		f.sums[i] = f.sums[i].scale(96)
		f.squares[i] *= 96
	}
	f.samples = 96
	b.ReportAllocs()
	for b.Loop() {
		f.resolve()
	}
}

// Equal means with different noise levels should produce different
// weights, even when both pixels have the same surface normal.
func TestVarianceFilter(t *testing.T) {
	f := newFilm(makeScene(false, 0, .09), 2, 1, 1)
	f.normals[0], f.normals[1] = up, up
	f.samples = 16
	f.sums[1] = white.scale(16)
	// A stable light next to a dark pixel must preserve its edge.
	f.squares[1] = 16 * 3
	f.resolve()
	stable := f.pixels[0]
	// One bright sample among fifteen dark samples has the same mean
	// but needs more smoothing. Both pixels should benefit.
	f.squares[1] = 16 * 16 * 3
	f.resolve()
	if noisy := f.pixels[0]; noisy <= stable || noisy >= f.pixels[4] {
		t.Fatalf("dark neighbour after smoothing: stable=%d noisy=%d light=%d", stable, noisy, f.pixels[4])
	}
}

func TestParallelBands(t *testing.T) {
	const w, h = 81, 47
	for _, room := range []bool{false, true} {
		s := makeScene(room, .3, .1)
		full := newFilm(s, w, h, 4)
		for range 65 {
			full.pass()
		}
		full.resolve()
		for i := range 4 {
			start, end := i*h/4, (i+1)*h/4
			part := newBand(s, w, h, 4, start, end)
			for range 65 {
				part.pass()
			}
			part.resolve()
			if !bytes.Equal(part.pixels[(start-part.top)*w*4:(end-part.top)*w*4], full.pixels[start*w*4:end*w*4]) {
				t.Fatalf("room=%t rows %d..%d differ from full render", room, start, end)
			}
		}
	}
}
