// The browser demo traces analytic versions of the SDK room and lighting
// examples. All geometry, sampling and shading runs in Go, including on wasm.
package main

import "math"

type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) sub(b vec) vec       { return vec{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec) mul(b vec) vec       { return vec{a.x * b.x, a.y * b.y, a.z * b.z} }
func (a vec) scale(t float64) vec { return vec{a.x * t, a.y * t, a.z * t} }
func (a vec) dot(b vec) float64   { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) unit() vec           { return a.scale(1 / math.Sqrt(a.dot(a))) }
func (a vec) cross(b vec) vec     { return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x} }

var up = vec{0, 1, 0}
var white = vec{1, 1, 1}

type sampler uint32

func (s *sampler) next() float64 {
	*s ^= *s << 13
	*s ^= *s >> 17
	*s ^= *s << 5
	return float64(*s) / 4294967296
}

// Uniform area on a disk, avoiding a square penumbra.
func (s *sampler) disk() (float64, float64) {
	for {
		x, y := 2*s.next()-1, 2*s.next()-1
		if x*x+y*y < 1 {
			return x, y
		}
	}
}
func (s *sampler) diffuse(n vec) vec {
	x, y := s.disk()
	z := math.Sqrt(1 - x*x - y*y)
	return n.diskOffset(x, y).add(n.scale(z))
}

func (n vec) diskOffset(x, y float64) vec {
	// Duff et al., Building an Orthonormal Basis, Revisited. The
	// signed denominator avoids cancellation near either pole.
	sign := math.Copysign(1, n.z)
	a := -1 / (sign + n.z)
	b := n.x * n.y * a
	return vec{
		x*(1+sign*n.x*n.x*a) + y*b,
		x*sign*b + y*(sign+n.y*n.y*a),
		-x*sign*n.x - y*n.y,
	}
}

type material struct {
	color    vec
	mirror   float64
	emission bool
}
type ball struct {
	center vec
	radius float64
	mat    material
}
type box struct {
	lo, hi vec
	mat    material
}
type lamp struct {
	pos, color vec
	radius     float64
}

// The decorative bulbs are a contiguous tail of both the geometry and
// light lists. Bound the whole strip once for camera and bounce rays.
type lightStrip struct {
	firstBall, firstLight int
	lo, hi                vec
}

func (s lightStrip) missed(o, inv vec, limit float64) bool {
	a, b := s.lo.sub(o).mul(inv), s.hi.sub(o).mul(inv)
	// Strict separation keeps grazing rays. A NaN on a parallel slab
	// conservatively falls through to the sphere tests.
	return max(0, min(a.x, b.x), min(a.y, b.y), min(a.z, b.z)) > min(limit, max(a.x, b.x), max(a.y, b.y), max(a.z, b.z))
}

type scene struct {
	strip                         lightStrip
	solids                        int
	room                          bool
	eye, forward, right, vertical vec
	balls                         []ball
	blocks                        []box
	lights                        []lamp
	softness                      float64
}

var floor = material{vec{.58, .56, .52}, .13, false}
var plaster = material{vec{.82, .78, .68}, 0, false}
var chrome = material{vec{.98, .99, 1}, 1, false}

func makeScene(room bool, angle, softness float64) *scene {
	s := &scene{room: room, softness: softness}
	target := vec{0, .80, -2.6}
	fov := 46.
	s.eye = vec{0, 2.45, 4.6}
	addBox := func(c, h vec, m material) { s.blocks = append(s.blocks, box{c.sub(h), c.add(h), m}) }
	if room {
		s.eye = vec{1.05, 1.28, 2.78}
		target = vec{-.2, .79, -.7}
		fov = 45
		s.balls = []ball{{vec{-1, .8, -.5}, .8, chrome}}
		addBox(vec{1, .5, -1}, vec{.5, .5, .5}, plaster)
	} else {
		s.balls = []ball{{vec{-2.6, .55, -1.5}, .55, chrome}, {vec{-.2, .35, -.5}, .35, plaster}}
		for _, l := range []lamp{{vec{2, 1.2, -4}, vec{15, 6.2, 1.7}, .17}, {vec{-1.2, .9, -2.5}, vec{.16, 2.6, 6.5}, .3}} {
			s.lights = append(s.lights, l)
			s.balls = append(s.balls, ball{l.pos, l.radius, material{l.color.scale(2), 0, true}})
		}
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			addBox(vec{2 + 1.1*math.Cos(a), .6, -4 + 1.1*math.Sin(a)}, vec{.10, .60, .10}, plaster)
		}
		addBox(vec{-4.5, 2.5, -6}, vec{.15, 2.5, .15}, plaster)
		s.strip = lightStrip{firstBall: len(s.balls), firstLight: len(s.lights)}
		for i := range 32 {
			x := float64(i)*.5 - 7.75
			a := float64(i) * math.Pi / 16
			pos := vec{x, .27 + .15*math.Sin(float64(i)), -9 + .04*x*x}
			color := vec{.51 + .49*math.Cos(a), .51 + .49*math.Cos(a-2.1), .51 + .49*math.Cos(a+2.1)}
			const radius = .058
			if i == 0 {
				s.strip.lo, s.strip.hi = pos, pos
			}
			lo, hi := s.strip.lo, s.strip.hi
			s.strip.lo = vec{min(lo.x, pos.x-radius), min(lo.y, pos.y-radius), min(lo.z, pos.z-radius)}
			s.strip.hi = vec{max(hi.x, pos.x+radius), max(hi.y, pos.y+radius), max(hi.z, pos.z+radius)}
			s.balls = append(s.balls, ball{pos, radius, material{color.scale(9), 0, true}})
			s.lights = append(s.lights, lamp{pos, color.scale(.78), radius})
		}
	}
	s.eye.x += angle
	s.forward = target.sub(s.eye).unit()
	k := math.Tan(fov * math.Pi / 360)
	s.right = s.forward.cross(up).unit().scale(k)
	s.vertical = s.right.cross(s.forward)
	// Each lamp appends one emissive sphere after the solid geometry.
	s.solids = len(s.balls) - len(s.lights)
	return s
}

const eps = .00001

type hit struct {
	t      float64
	normal vec
	mat    material
}

func (s *scene) intersect(o, d vec, limit float64, shadow bool) hit {
	h := hit{t: limit}
	inv := vec{1 / d.x, 1 / d.y, 1 / d.z}
	if d.y < 0 {
		if t := -o.y * inv.y; t > eps && t < h.t {
			h = hit{t, up, floor}
		}
	}
	// Intersect the inside of the room analytically. The open skylight
	// admits both direct sunlight and the sky seen by secondary rays.
	if s.room {
		if d.y > 0 {
			t := (3 - o.y) * inv.y
			x := o.x + d.x*t
			if t > eps && t < h.t && (x < 0 || x > 1.2) {
				h = hit{t, vec{0, -1, 0}, plaster}
				// A shadow ray only needs one blocker.
				if shadow {
					return h
				}
			}
		}
		x := math.Copysign(1, d.x)
		if t := (3*x - o.x) * inv.x; t > eps && t < h.t && o.y+t*d.y <= 3 {
			h = hit{t, vec{-x, 0, 0}, plaster}
			if x < 0 {
				h.mat.color = vec{.74, .058, .032}
			}
		}
		z := math.Copysign(1, d.z)
		if t := (3*z - o.z) * inv.z; t > eps && t < h.t && o.y+t*d.y <= 3 {
			h = hit{t, vec{0, 0, -z}, plaster}
		}
	}
	if shadow && h.t < limit {
		return h
	}
	for i := range s.blocks {
		b := &s.blocks[i]
		a, c := b.lo.sub(o).mul(inv), b.hi.sub(o).mul(inv)
		x, y, z := min(a.x, c.x), min(a.y, c.y), min(a.z, c.z)
		t := max(x, y, z)
		if t <= eps || t >= h.t || t > min(max(a.x, c.x), max(a.y, c.y), max(a.z, c.z)) {
			continue
		}
		n := vec{0, 0, -math.Copysign(1, d.z)}
		if t == x {
			n = vec{-math.Copysign(1, d.x), 0, 0}
		} else if t == y {
			n = vec{0, -math.Copysign(1, d.y), 0}
		}
		h = hit{t, n, b.mat}
		if shadow {
			return h
		}
	}
	balls := s.balls
	if shadow {
		balls = balls[:s.solids]
	} else if !s.room && s.strip.missed(o, inv, h.t) {
		balls = balls[:s.strip.firstBall]
	}
	for i := range balls {
		b := &balls[i]
		v := b.center.sub(o)
		t := v.dot(d)
		if t <= 0 || t-b.radius >= h.t {
			continue
		}
		disc := t*t - v.dot(v) + b.radius*b.radius
		if disc < 0 {
			continue
		}
		t -= math.Sqrt(disc)
		if t > eps && t < h.t {
			h = hit{t, d.scale(t).sub(v).scale(1 / b.radius), b.mat}
			if shadow {
				return h
			}
		}
	}
	return h
}

const far = 1e6

// Sample the apparent disk of a spherical light around its direction
// from the shaded point. A fixed world-space disk collapses to a line when
// viewed edge-on, leaving hard shadows even for a large source.
func (r *sampler) sphereLight(axis vec, dist, radius float64) (wi vec, limit, projection float64) {
	if radius == 0 {
		return axis, dist, 1
	}
	x, y := r.disk()
	radius = min(radius, dist)
	sine := radius / dist
	rho2 := x*x + y*y
	projection = math.Sqrt(1 - sine*sine*rho2)
	wi = axis.scale(projection).add(axis.diskOffset(x*sine, y*sine))
	// Only obstacles before the first intersection with the emitter block it.
	limit = dist*projection - radius*math.Sqrt(1-rho2)
	return
}

func (s *scene) direct(p, n vec, r *sampler) vec {
	var light vec
	if s.room {
		x, y := r.disk()
		sun := vec{.35 + x*s.softness, 1, .25 + y*s.softness}.unit()
		if cos := n.dot(sun); cos > 0 && s.intersect(p, sun, far, true).t == far {
			light = vec{6.6, 5.5, 4.1}.scale(cos)
		}
		// Next-event estimation of the rectangular sky opening. Convert
		// its uniformly sampled area to solid angle at the shading point.
		q := vec{1.2 * r.next(), 3, 6*r.next() - 3}.sub(p)
		dist := math.Sqrt(q.dot(q))
		wi := q.scale(1 / dist)
		if cos := n.dot(wi); cos > 0 && s.intersect(p, wi, dist-eps, true).t >= dist-eps {
			light = light.add(vec{.82, 1.24, 2.04}.scale(min(4., cos*wi.y*7.2/(math.Pi*dist*dist))))
		}
	} else {
		light = vec{.082, .115, .23}.scale(.5 + .5*n.y)
		lights := s.lights
		// Decorative lights have a two-unit reach.
		if p.z > s.strip.hi.z+2 || p.z < s.strip.lo.z-2 || p.y > s.strip.hi.y+2 || p.y < s.strip.lo.y-2 {
			lights = lights[:s.strip.firstLight]
		}
		for i := range lights {
			l := &lights[i]
			v := l.pos.sub(p)
			d2 := v.dot(v)
			if i >= s.strip.firstLight {
				if d2 > 4 {
					continue
				}
				if cosineTimesDistance := n.dot(v); cosineTimesDistance > 0 {
					light = light.add(l.color.scale(cosineTimesDistance / (math.Sqrt(d2) * (.04 + d2))))
				}
				continue
			}
			radius := l.radius * s.softness * 10
			if n.dot(v) <= -radius {
				continue
			}
			dist := math.Sqrt(d2)
			wi, limit, projection := r.sphereLight(v.scale(1/dist), dist, radius)
			// Convert projected disk area to solid angle. The lamp's power stays
			// constant as its apparent radius changes.
			if cos := n.dot(wi); cos > 0 && s.intersect(p, wi, limit, true).t >= limit {
				light = light.add(l.color.scale(cos / (projection * (.04 + d2))))
			}
		}
	}
	return light
}

func (s *scene) trace(o, d vec, r *sampler, bounces int) vec {
	weight := white
	var sum vec
	specular := true
	for depth := 0; depth <= bounces; depth++ {
		h := s.intersect(o, d, far, false)
		if h.t == far {
			if specular {
				sky := vec{.82, 1.24, 2.04}
				if !s.room {
					sky = vec{.11, .16, .32}.add(vec{.69, .18, .07}.scale(math.Exp(-math.Abs(d.y) * 8)))
				}
				sum = sum.add(weight.mul(sky))
			}
			break
		}
		m, n := h.mat, h.normal
		if m.emission {
			if specular {
				sum = sum.add(weight.mul(m.color))
			}
			break
		}
		o = o.add(d.scale(h.t)).add(n.scale(eps))
		if m.mirror != 1 {
			sum = sum.add(weight.mul(m.color).mul(s.direct(o, n, r)).scale(1 - m.mirror))
		}
		if depth == bounces {
			break
		}
		specular = m.mirror > 0 && r.next() < m.mirror
		if specular {
			d = d.sub(n.scale(2 * d.dot(n)))
			if m.mirror < 1 {
				x, y := r.disk()
				d = d.add(vec{x, 0, y}.scale(.05)).unit()
			}
		} else {
			weight = weight.mul(m.color)
			d = r.diffuse(n)
		}
	}
	return sum
}

type film struct {
	scene                           *scene
	width, height, bounces, samples int

	top, fullHeight          int
	sums                     []vec
	squares, variance        []float32
	pixels                   []byte
	normals, buffer, scratch []vec
}

func newFilm(s *scene, w, h, bounces int) *film {
	return newBand(s, w, h, bounces, 0, h)
}

// Filters read up to one step on either side of each pixel. Trace enough
// overlap for all passes so a band resolves exactly like a full film.
var filterSteps = [...]int{1, 2, 4, 1}

func newBand(s *scene, w, h, bounces, start, end int) *film {
	padding := 0
	for _, step := range filterSteps {
		padding += step
	}
	top := max(0, start-padding)
	rows := min(h, end+padding) - top
	size := w * rows
	f := &film{
		scene: s, width: w, height: rows, top: top, fullHeight: h, bounces: bounces,
		sums: make([]vec, size), squares: make([]float32, size), variance: make([]float32, size),
		pixels: make([]byte, size*4), normals: make([]vec, size),
		buffer: make([]vec, size), scratch: make([]vec, size),
	}
	for i := range f.normals {
		x := (float64(i%w) + .5 - float64(w)/2) * 2 / float64(h)
		y := 1 - (float64(top+i/w)+.5)*2/float64(h)
		d := s.forward.add(s.right.scale(x)).add(s.vertical.scale(y)).unit()
		hit := s.intersect(s.eye, d, far, false)
		// On a mirror, guide the filter with the reflected surface. This
		// preserves reflected edges even across a single smooth sphere.
		if hit.mat.mirror == 1 && bounces > 0 {
			n := hit.normal
			o := s.eye.add(d.scale(hit.t)).add(n.scale(eps))
			d = d.sub(n.scale(2 * d.dot(n)))
			hit = s.intersect(o, d, far, false)
			hit.normal = hit.normal.sub(n.scale(2 * hit.normal.dot(n)))
		}
		f.normals[i] = hit.normal
		if hit.mat.emission {
			f.normals[i] = vec{}
		}
	}
	return f
}
func channel(c float64) byte {
	// Filmic highlight rolloff followed by gamma correction.
	return byte(255*math.Sqrt(min(1., c*(2.51*c+.03)/(c*(2.43*c+.59)+.14))) + .5)
}
func (f *film) pass() {
	f.samples++
	f.rows(0, f.height)
}
func (f *film) rows(start, end int) {
	s := f.scene
	k := 2 / float64(f.fullHeight)
	// Match the guide rays in newFilm even when a dimension is odd.
	cx, cy := float64(f.width)/2, float64(f.fullHeight)/2
	for y := start; y < end; y++ {
		row := f.top + y
		rng := sampler(uint32(row+1)*0x9e3779b9^uint32(f.samples)*0x85ebca6b) | 1
		for x := range f.width {
			i := y*f.width + x
			dx := (float64(x) - cx + rng.next()) * k
			dy := (cy - float64(row) - rng.next()) * k
			d := s.forward.add(s.right.scale(dx)).add(s.vertical.scale(dy)).unit()
			c := s.trace(s.eye, d, &rng, f.bounces)
			f.sums[i] = f.sums[i].add(c)
			f.squares[i] += float32(c.dot(c))
		}
	}
}

// Filter a copy of the linear accumulation buffer. The surface normals
// prevent light leaking across corners. Later passes preserve high contrast.
func (f *film) resolve() {
	exposure := .50 / float64(f.samples)
	noise := 1 / float64(f.samples)
	// The room has broad, noisy indirect illumination. Outside, narrow
	// highlights need a tighter filter to keep their shape.
	contrast := max(.015, min(1., 2*noise))
	strength := .6
	if f.scene.room {
		contrast = max(.0625, min(1., 14*noise))
		strength = 1.1
	}
	for i, v := range f.sums {
		c := v.scale(exposure)
		f.buffer[i] = c
		// E[|L|²] - |E[L]|², in the same exposure as the filter buffer.
		// Scale by 1/N to estimate the variance of the mean. Compute this
		// once per resolve, keeping the progressive moments untouched.
		variance := max(0., float64(f.squares[i])*.25*noise-c.dot(c))
		f.variance[i] = float32(variance * noise * strength)
	}
	for _, step := range filterSteps {
		// The room needs the widest pass for indirect light on its walls.
		// In the outdoor scene it blurs the narrow reflections of the bulbs.
		if step == 4 && f.samples >= 64 && !f.scene.room {
			continue
		}

		for i, c := range f.buffer {
			n := f.normals[i]
			if n == (vec{}) {
				f.scratch[i] = c
				continue
			}
			sum, weight := c.scale(4), 4.
			cx, cy := i%f.width, i/f.width
			threshold := (.035+c.dot(c)*.07)*contrast + float64(f.variance[i])
			for dy := -step; dy <= step; dy += step {
				y := cy + dy
				if y < 0 || y >= f.height {
					continue
				}
				for dx := -step; dx <= step; dx += step {
					x := cx + dx
					if x < 0 || x >= f.width || (dx == 0 && dy == 0) {
						continue
					}
					j := y*f.width + x
					if n.dot(f.normals[j]) < .955 {
						continue
					}
					v := f.buffer[j]
					w := 1.
					if dx == 0 || dy == 0 {
						w = 2
					}
					// Average noisy neighbours more freely than stable edges.
					diff := c.sub(v)
					w /= 1 + float64(step)*diff.dot(diff)/(threshold+float64(f.variance[j]))
					sum = sum.add(v.scale(w))
					weight += w
				}
			}
			f.scratch[i] = sum.scale(1 / weight)
		}
		f.buffer, f.scratch = f.scratch, f.buffer
	}
	for i, c := range f.buffer {
		f.pixels[i*4] = channel(c.x)
		f.pixels[i*4+1] = channel(c.y)
		f.pixels[i*4+2] = channel(c.z)
		f.pixels[i*4+3] = 255
	}
}
