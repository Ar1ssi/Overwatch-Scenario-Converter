// Chunk R3: room.go functions (*level).solid, prism, floats (+func1), readJSONMap (+func1).
// Partial reconstruction from disassembly. Items marked ??? are best guesses.
//
// Globals used:
//   g_1407567c0  [][]int  static face table for the "Cube" mesh (???: name/meaning inferred)
//   g_140761840  json options passed to encoding/json/v2.Unmarshal (???)
//
// vec methods (sub, add, mul, dot, cross) were inlined in the binary; they are
// recovered here from room.go lines 35, 36, 37, 38, 40.
package main

import (
	json "encoding/json/v2"
	"math"
	"strconv"
	"strings"
)

// L35
func (a vec) sub(b vec) vec { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

// L36
func (a vec) add(b vec) vec { return vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }

// L37
func (a vec) mul(s float64) vec { return vec{a[0] * s, a[1] * s, a[2] * s} }

// L38
func (a vec) dot(b vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// L40
func (a vec) cross(b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// solid adds a convex block (planes + AABB) built from a point cloud and
// index faces to l.blocks. Callers: readJSONMap.func1.
func (l *level) solid(pts []vec, faces [][]int) { // L67
	if len(pts) < 4 { // L68
		return // L69
	}
	var planes []plane // L71
	lo, hi := pts[0], pts[0]
	var c vec // L72 centroid accumulator
	inv := 1 / float64(len(pts))
	for _, p := range pts { // L73
		c = c.add(p.mul(inv)) // L74
		for j := 0; j < 3; j++ { // L75
			lo[j] = math.Min(lo[j], p[j]) // L76
			hi[j] = math.Max(hi[j], p[j]) // L76
		}
	}
	for _, f := range faces { // L79
		if len(f) < 3 { // L80
			continue // L81
		}
		for _, x := range f { // L83
			if x < 0 || x >= len(pts) { // L84
				return // L85
			}
		}
		e1 := pts[f[1]].sub(pts[f[0]]) // L88
		e2 := pts[f[2]].sub(pts[f[0]]) // L88
		n := e1.cross(e2)              // L89
		ln := math.Sqrt(n.dot(n))      // L90
		if ln < 1e-6 {                 // L90
			continue
		}
		n = n.mul(1 / ln) // L93
		d := n.dot(pts[f[0]]) // L94
		if n.dot(c) > d { // L95 ??? orientation: centroid must be on the inside (n.x <= d)
			n = n.mul(-1) // L96
			d = -d        // L96
		}
		planes = append(planes, plane{n: n, d: d}) // L98
	}
	if len(planes) < 4 { // L100
		return
	}
	l.blocks = append(l.blocks, block{planes: planes, min: lo, max: hi}) // L101
} // L103

// prism extrudes a closed 2D ring between heights z0 and z1.
// Returns the 2n vertices (z0 ring then z1 ring) and the faces.
// ??? Only one side triangle per ring edge is visible in the asm, and the cap
// faces are fixed to {0,1,2} and {n,n+1,n+2}.
func prism(ring [][2]float64, z0, z1 float64) ([]vec, [][]int) { // L108
	var verts []vec // L119
	for _, z := range [2]float64{z0, z1} { // L111
		for _, p := range ring { // L112
			verts = append(verts, vec{p[0], p[1], z}) // L113
		}
	}
	n := len(ring)                                // L116
	faces := [][]int{{0, 1, 2}, {n, n + 1, n + 2}} // L116 ???
	for i := 0; i < n; i++ {                       // L117
		j := (i + 1) % n                  // L118
		faces = append(faces, []int{i, j, j + n}) // L119
	}
	return verts, faces // L121
}

// floats parses whitespace/comma separated numbers, skipping unparsable fields.
func floats(s string) []float64 { // L124
	var out []float64
	fields := strings.FieldsFunc(s, func(r rune) bool { // L126
		return r == ' ' || r == ',' || r == '\t' // floats.func1
	})
	for _, f := range fields { // L126
		v, err := strconv.ParseFloat(f, 64) // L127
		if err == nil {                     // L127
			out = append(out, v) // L128
		}
	}
	return out // L131
}

// readJSONMap parses a scene JSON export into a level. scale multiplies positions.
// Returns the level and a flag that is never set in the visible code (???).
func readJSONMap(s string, scale float64) (*level, bool) { // L140
	var doc struct { // L141
		Objects []struct {
			Type       string
			Name       string
			Mesh       string
			Location   string
			Rotation   string
			Scale      string
			Properties []struct {
				Name  string
				Value any
			}
			Procedural []struct {
				Vertices []struct {
					Location string
					Normal   string
				}
			}
		}
	}
	if err := json.Unmarshal([]byte(s), &doc, g_140761840); err != nil { // L153-154 ???
		return nil, false // L155
	}
	l := &level{} // L157
	var f1 bool   // ??? loop-carried flag (stack slot 0x47)
	for _, o := range doc.Objects { // L158
		var loc [3]float64 // L134
		copy(loc[:], floats(o.Location)) // L135
		pos := vec(loc).mul(scale)       // L159 (position, scaled)

		if o.Name == "SpawnPoint" { // L160
			sp := spawnPoint{pos: pos, a: true, b: true} // L161
			for _, pr := range o.Properties {            // L162
				if pr.Value == nil { // L163
					continue
				}
				if v, ok := pr.Value.(float64); ok && pr.Name == "TeamMask" { // L164-165
					x := int(v)           // L166
					sp.a = x&1 != 0       // L166
					sp.b = x&2 != 0       // L166
				} else if sv, ok := pr.Value.(string); ok && pr.Name == "PermittedCharacterProfiles" { // L168-169
					for _, part := range strings.Split(sv, ",") { // L170
						t := strings.ToLower(strings.TrimSpace(part)) // L171
						if t == "" {                                  // L171
							continue
						}
						sp.profiles = append(sp.profiles, t) // L172
					}
				}
			}
			l.spawns = append(l.spawns, sp) // L178
			continue                        // L179
		}

		if o.Type != "brush" || o.Name == "DefaultNoCollision" || o.Name == "WeaponClip" { // L181
			continue // L182
		}

		var rot, scl [3]float64 // L184
		copy(rot[:], floats(o.Rotation)) // L184 (degrees)
		copy(scl[:], floats(o.Scale))    // L184

		sx, cx := math.Sincos(rot[0] * math.Pi / 180) // L185
		sy, cy := math.Sincos(rot[1] * math.Pi / 180) // L186
		sz, cz := math.Sincos(rot[2] * math.Pi / 180) // L187
		// ??? rotation matrix columns; col0 and col1 match the asm, col2 is a guess.
		m := [3]vec{
			{cz * cy, sz * cy, sy},                             // L188
			{cz*sy*sx - sz*cx, sz*sy*sx + cz*cx, -(cy * sx)},   // L188
			{cz*sy*cx + sz*sx, sz*sy*cx - cz*sx, cy * cx},      // L188 ???
		}

		// readJSONMap.func1: captures pos, m, scl, scale and l.
		emit := func(pts []vec, faces [][]int) { // L189-194
			out := make([]vec, len(pts)) // L191
			for i, p := range pts {      // L191-192
				kx := scl[0] * p[0] * scale // L192
				ky := scl[1] * p[1] * scale // L192
				kz := scl[2] * p[2] * scale // L192
				out[i] = pos.add(m[0].mul(kx)).add(m[1].mul(ky)).add(m[2].mul(kz)) // L192 ???
			}
			l.solid(out, faces) // L194
		}

		if len(o.Procedural) != 0 { // L196
			var verts []vec                 // L198
			grid := map[[3]int][]int{}      // L198
			for _, pr := range o.Procedural { // L199
				for _, vx := range pr.Vertices { // L200
					var raw [3]float64                // L201
					copy(raw[:], floats(vx.Location)) // L201
					verts = append(verts, vec(raw).mul(scale)) // L204
					k := [3]int{
						int(math.Floor(raw[0] * 50)), // L202
						int(math.Floor(raw[1] * 50)), // L202
						int(math.Floor(raw[2] * 50)), // L202
					}
					grid[k] = append(grid[k], len(verts)-1) // L203
				}
			}
			var faces [][]int // L208
			for _, idx := range grid { // L208-209
				faces = append(faces, idx)
			}
			emit(verts, faces) // L211
			continue           // L212
		}

		switch o.Mesh { // L219-240
		case "Cube": // L221
			verts, _ := prism([][2]float64{{0, 0}, {100, 0}, {100, 100}, {0, 100}}, 0, 100) // L221-222
			emit(verts, g_1407567c0)                                                         // L222 static cube faces
		case "Tube": // L229
			for i := 0; i < 24; i++ { // L229
				th0 := float64(i) * 2 * math.Pi / 24   // L216
				th1 := float64(i+1) * 2 * math.Pi / 24 // L216
				s0, c0 := math.Sincos(th0)             // L216
				s1, c1 := math.Sincos(th1)             // L216
				quad := [4][2]float64{
					{c0 * 25, s0 * 25}, // inner_i   L217
					{c0 * 50, s0 * 50}, // outer_i   L217
					{c1 * 50, s1 * 50}, // outer_i+1 L217
					{c1 * 25, s1 * 25}, // inner_i+1 L217
				}
				verts, faces := prism(quad[:], 0, 100) // L231
				emit(verts, faces)                     // L231
			}
		case "Concave": // L233-237
			for i := 0; i < 8; i++ { // L234
				t0 := float64(i) * math.Pi * 0.0625     // L235
				t1 := float64(i+1) * math.Pi * 0.0625   // L236
				s0, c0 := math.Sincos(t0)               // L235
				s1, c1 := math.Sincos(t1)               // L236
				tri := [][2]float64{
					{0, 0},                             // L237
					{100 - c0*100, 100 - s0*100},       // L237
					{100 - c1*100, 100 - s1*100},       // L237
				}
				verts, faces := prism(tri, 0, 100) // L237
				emit(verts, faces)                 // L237
			}
		case "Cylinder": // L223-228
			var ring [][2]float64 // L223
			for i := 0; i < 24; i++ { // L224
				th := float64(i) * 2 * math.Pi / 24 // L216
				s, c := math.Sincos(th)             // L216
				ring = append(ring, [2]float64{c * 50, s * 50}) // L217, L226
			}
			verts, faces := prism(ring, 0, 100) // L228
			emit(verts, faces)                  // L228
		default: // L240
			if math.Max(math.Max(scl[0], scl[1]), scl[2]) > 1 { // L240 ???
				l.partly = true // L241
			}
		}
	}
	return l, f1 // L245
}
