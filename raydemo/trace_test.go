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
