package main

// Chunk B2: build.go functions other than the ones in B1.
// Source: build.go:22-46 builtIn (+ nested func1 L25-27, func2 L26-36),
// build.go:53-111 init_func1 (package var initializer), build.go:67-93 walls,
// build.go:97-181 box, build.go:106-139 space, build.go:156-167 me,
// build.go:170 n, build.go:173-178 arr, build.go:188-449 clean (only the
// lines reflected in the disassembly are reproduced here).
//
// Globals used but declared by the integrator:
//   g_1407567a0 []byte      embedded JSON item list (ptr,len,cap words at 0x...a0/a8/b0)
//   g_140761840 json.Options (interface) passed as the single variadic option to json.Unmarshal ???
//   g_140767de0 func() []scenario   hook, nil at init; its result is appended after the 4 built-ins
//
// Functions used but declared elsewhere:
//   convert(text string, room *room) scenario   (convert.go:64)  ??? params inferred
//   finish(s *scenario)                          (convert.go:477) ??? pointer arg inferred from asm

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	json "encoding/json/v2"
)

// builtIn builds the four built-in scenarios and appends the scenarios from g_140767de0.
// L22-46.
func builtIn() []scenario {
	// L25-27 main.builtIn.func1: room geometry for a given x.
	func1 := func(x float64) *room {
		t := 64*x - 58
		return &room{
			Dist:  480 * x,
			Yaw:   math.Pi / 2,
			X1:    -512 * x,
			X2:    512 * x,
			W1:    -512 * x,
			W2:    512 * x,
			Out:   100000,
			Ceil:  704 * x,
			Start: 160,
			Me:    [5]float64{-t, t, -t, t, 100000},
			Plain: true,
		}
	}

	// L26-36 main.builtIn.func2 (captures func1). pats are {weight, LrMin, LrMax, React, ChMin, ChMax}
	// raw values; LrMin/LrMax/ChMin/ChMax are divided by scale (L32-35).
	func2 := func(name, desc string, a0, a1, a2, a3, a4, dmin, dmax, scale float64, pats [][6]float64) scenario {
		var ps []pat
		for _, p := range pats { // L31-34
			ps = append(ps, pat{
				weight: p[0],
				LrMin:  p[1] / scale,
				LrMax:  p[2] / scale,
				Left:   1,    // rdata default pat (rdata+0x73d28)
				Side:   1,    // rdata default pat
				Dmin:   dmin, // L35
				Dmax:   dmax, // L35
				React:  p[3],
				ChMin:  p[4] / scale,
				ChMax:  p[5] / scale,
				JMin:   0.3, // rdata default pat
				JMax:   0.6, // rdata default pat
			})
		}
		s := scenario{ // rdata default scenario (rdata+0x74a50): Hero=1, Time=60, Eye=240
			Name: name,
			Desc: desc,
			Hero: 1,
			Time: 60,
			Eye:  240,
		}
		r := row{ // rdata default row (rdata+0x758e0): Ylo=-80, Yhi=4000, Block=0.5, Bmin=0.125, Bmax=0.2
			Rad:    a0, // L30
			Tall:   a1,
			Spawn:  a2,
			Vmax:   a3,
			Acc:    a4,
			AccAir: a4,
			Ylo:    -80,
			Yhi:    4000,
			Block:  0.5,
			Bmin:   0.125,
			Bmax:   0.2,
			pats:   ps,
		}
		s.Rows = []row{r}          // L32-36 region
		s.Room = func1(a2 / 480)   // func1 inlined in asm: x = a2/480
		s.Walk = a3
		finish(&s)                 // L35
		return s                   // L36
	}

	pa := [][6]float64{ // 0x1e8 array
		{3, 0.2, 0.5, 0, 1, 2.5},
		{1, 0.5, 1, 0, 1, 2.5},
		{1, 0.1, 0.2, 0, 0.5, 0.9},
	}
	pb := [][6]float64{ // 0x158 array
		{3, 0.2, 0.5, 0, 1, 1.5},
		{0.5, 0.7, 1, 0, 1, 1.5},
		{0.8, 0.4, 0.2, 0.5, 1, 1.5},
	}

	s0 := func2("CFSI", "A target strafing fast right in front of you.", 58, 102, 960, 1300, 10800, 0, 700, 1, pa) // L42
	s1 := func2("CFSI OW", "Overwatch movement: normal hero speed and instant turns.", 58, 102, 960, 900, 100000, 0, 700, 1, pa) // L43
	s2 := func2("MFSI", "Three times the distance. Smaller target, precise tracking.", 58, 102, 2400, 1300, 10800, 2000, 2100, 1, pb) // L44
	s3 := func2("MFSI OW", "Overwatch movement: normal hero speed and instant turns.", 58, 102, 2400, 900, 100000, 2000, 2100, 1, pb) // L45

	extra := g_140767de0() // L46 ??? hook returning []scenario (ptr,len used; cap dead)
	return append([]scenario{s0, s1, s2, s3}, extra...) // L41 (growslice/typedslicecopy)
}

// init_func1 is the initializer of a package-level var (build.go:53-111):
//   var <name> = init_func1()
// It decodes the embedded JSON item list and converts every item to a scenario.
func init_func1() []scenario {
	var items []item // L54
	if err := json.Unmarshal(g_1407567a0, &items, g_140761840); err != nil { // L55 ??? option value
		panic(err) // L56
	}
	var out []scenario
	for _, it := range items { // L58
		s := convert(it.Text, it.Room) // L59 ??? convert signature inferred (AX,BX=Text, CX=Room)
		s.Name = it.Name               // L60
		out = append(out, s)           // L61
	}
	return out // L63
}

// walls (build.go:67-93). Returns the 11-value wall descriptor and the index list.
func (s *scenario) walls() ([]float64, []float64) {
	r := s.Room // L68
	if r == nil { // L69-70
		return []float64{0}, nil
	}
	floor := r.Floor                // L72
	lo := floor - s.Eye             // L72
	hi := r.Ceil - s.Eye            // L72
	if floor < -8000 {              // L73
		lo = -s.Down                // L74
	}
	// L76: flags for the four sides
	ok := [4]bool{
		r.W1 > -49999,
		49999 > r.X2,
		49999 > r.W2,
		r.X1 > -49999,
	}
	b := s.box() // L77
	w := make([]float64, 11) // L78 newobject([11]float64)
	w[0] = 1
	w[1] = r.Yaw
	w[2] = b[0]
	w[3] = b[1]
	w[4] = b[2]
	w[5] = b[3]
	w[6] = r.Out
	w[7] = lo
	w[8] = hi
	w[9] = 99
	w[10] = -99
	if r.Turn[0] > 0 { // L79
		w[9] = r.Turn[0] // L80
	}
	if r.Turn[1] > 0 { // L82
		w[10] = -r.Turn[1] // L83
	}
	// L85-93: index list. ??? exact pairing rule of the second slice inferred from the asm
	var pts []float64
	for i := 0; i < 4; i++ {
		if !ok[i] {
			continue
		}
		pts = append(pts, float64(i), float64(i+4)) // L87
		if j := (i + 1) % 4; ok[j] {                 // L88-89
			pts = append(pts, float64(j+8)) // L89
		}
	}
	return w, pts // L93
}

// box (build.go:97-181). Returns {q1, mn2, q3, mn4}.
func (s *scenario) box() [4]float64 {
	r := s.Room // L98-99
	a := r.Out  // L99
	if 49999 <= r.Out { // L99 (JA skips the override when 49999 > Out)
		a = 1.05 * s.Far // L102
	}
	var t1 float64
	if r.X1 > -49999 { // L102
		t1 = 1
	}
	m1 := math.Max(a, t1*(-r.X1)) // dim.go:42
	q1 := math.Max(r.X1, -m1)     // dim.go:42  (L102)

	var t2 float64
	if 49999 > r.X2 { // L102
		t2 = 1
	}
	m2 := math.Max(a, t2*r.X2) // dim.go:42
	mn2 := math.Min(r.X2, m2)  // dim.go:78

	var t3 float64
	if r.W1 > -49999 { // L102
		t3 = 1
	}
	m3 := math.Max(a, t3*(-r.W1)) // dim.go:42
	q3 := math.Max(r.W1, -m3)     // dim.go:42

	var t4 float64
	if 49999 > r.W2 { // L102
		t4 = 1
	}
	m4 := math.Max(a, t4*r.W2) // dim.go:42
	mn4 := math.Min(r.W2, m4)  // dim.go:78

	return [4]float64{q1, mn2, q3, mn4}
}

// space (build.go:106-139). Returns {minX, maxX, minY, maxY, best} of the rotated box,
// or {-Far, Far, -Far, Far, best} when there is no room.
func (s *scenario) space() []float64 {
	best := 300.0 // L108
	for _, r := range s.Rows { // L108-121 (row is 0x110 bytes)
		v := r.Rad + r.Ys + r.Tall // L109
		for _, m := range r.moves { // L110
			if m.Kind == 2 && r.Grav > 0 { // L111
				// L112: jump height from this move
				jh := m.Speed*m.Speed/(2*r.Grav) + r.Ylo + r.Rad + r.Tall
				v = math.Max(v, jh) // L112 dim.go:42
			}
		}
		switch r.Vert { // L115-119
		case 1, 2: // L117
			w := math.Min(r.Yhi, 1700) // dim.go:78
			best = math.Max(best, w+r.Rad+r.Tall)
		case 3: // L119
			g := math.Max(r.Grav, 1)                              // dim.go:42
			w := math.Min(r.Yhi, r.Jv*r.Jv/(2*g)+r.Ylo)          // dim.go:78
			best = math.Max(best, w+r.Rad+r.Tall)
		default: // L121
			best = math.Max(best, v) // dim.go:42
		}
	}

	r := s.Room // L123
	if r == nil {
		f := s.Far // L125
		return []float64{-f, f, -f, f, best} // L125-128 (newobject [5]float64)
	}
	res := []float64{-150, 150, -150, 150, best} // L128 newobject [5]float64 (+ best)
	b := s.box()                                  // L127
	sin, cos := math.Sincos(r.Yaw)                // L129
	if 49999 > r.Out {                            // L130
		sin, cos = 0, 1 // L130-131
	}
	for j := 0; j < 2; j++ { // L133
		bj := b[j]         // L133
		sb := sin * bj     // L135
		bc := bj * cos     // L135
		for k := 2; k < 4; k++ { // L134
			bk := b[k]           // L136
			px := bk*cos + sb    // L135 (X1 = cos*bk + sin*bj)
			py := bc - bk*sin    // L135 (X2 = bj*cos - sin*bk)
			res[0] = math.Min(res[0], px) // L136
			res[1] = math.Max(res[1], px) // L136
			res[2] = math.Min(res[2], py) // L136
			res[3] = math.Max(res[3], py) // L136
		}
	}
	return res // L139
}

// me (build.go:156-167). Returns the 6-value descriptor, or nil.
func (s *scenario) me() []float64 {
	r := s.Room // L157
	if r == nil || r.Me[1] == 0 { // L157
		return nil
	}
	b := s.box() // L160
	m := r.Me    // L160 copy of Room.Me
	if m[0] > 1 || -1 > m[1] || m[2] > 1 || -1 > m[3] { // L161
		return nil // L162
	}
	if b[0] > 0 || b[1] < 0 || b[2] > 0 || b[3] < 0 { // L164
		b = [4]float64{-100000, 100000, -100000, 100000} // L165
	}
	v0 := math.Max(m[0], b[0]) // L167 dim.go:42
	v1 := math.Min(m[1], b[1]) // L167 dim.go:78
	v2 := math.Max(m[2], b[2]) // L167 dim.go:42
	v3 := math.Min(m[3], b[3]) // L167 dim.go:78
	v4 := math.Min(m[4], r.Out) // L167 dim.go:78
	return []float64{v0, v1, v2, v3, v4, s.Walk} // L167
}

// n formats x floored to 3 decimals, 'f' format, shortest representation (build.go:170).
func n(x float64) string {
	return strconv.FormatFloat(math.Floor(x*1000)/1000, 'f', -1, 64)
}

// arr formats a float slice as "Array(a, b, ...)" (build.go:173-178).
func arr(a []float64) string {
	parts := make([]string, len(a)) // L175
	for i := range a {              // L175
		parts[i] = n(a[i]) // L176
	}
	return "Array(" + strings.Join(parts, ", ") + ")" // L178
}

// clean collapses the text (replacements, whitespace) and truncates to lim runes,
// preferring a cut at a space (build.go:188-198).
func clean(s string, lim int) string {
	s = strings.Join(strings.Fields(strings.NewReplacer(
		"\"", "'",
		"\\", "/",
		"{", "(",
		"}", ")",
		"<", "(",
		">", ")",
		"\n", " ",
		"\r", " ",
		"\t", " ",
	).Replace(s)), " ") // L189-190
	if lim < utf8.RuneCountInString(s) { // L191
		t := string([]rune(s)[:lim]) // L192
		if i := strings.LastIndexByte(t, ' '); i > lim/2 { // L193
			if []rune(s)[lim] != ' ' { // L194
				return strings.TrimSpace(t[:i]) // L194-196
			}
		}
		return strings.TrimSpace(t) // L196
	}
	return s // L198
}
