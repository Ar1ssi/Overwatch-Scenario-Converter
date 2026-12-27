// Reconstructed from chunk R4 (room.go). Best-effort: the register ABI for
// vec-typed (array) arguments is not fully resolved, so some signatures and
// branch semantics are marked ???.
package main

import (
	"math"
	"strconv"
	"strings"
)

// readReflexMap parses a reflex map script into a level.
// L249 signature: AX/BX = string (ptr,len). Result = *level.
func readReflexMap(s string) *level {
	lvl := &level{} // L250 mallocgc type:main.level (0x38 bytes)
	// L251-L254: if i := strings.Index(s, "\nglobal"); i >= 0 { s = s[i:] }
	if i := strings.Index(s, "\nglobal"); i >= 0 { // L251
		s = s[i:] // L252
	}
	// L271 (strings.go:342): genSplit(s, "\n", 0, -1)
	lines := strings.Split(s, "\n") // L271
	var cur []plane  // ??? per-iteration state, inferred from 0x2b0 / 0x60(SP)
	var flagA bool
	for _, raw := range lines { // L271
		t := strings.TrimSpace(raw) // L272
		switch {
		case t == "brush": // L274 (len 5, "brus"+"h")
			// L262-L263: if lvl.solid-able state present, emit solid
			if len(cur) != 0 && !flagA {
				lvl.solid(cur) // ??? remaining args unresolved args: (AX=lvl, BX,CX,DI,SI,R8,R9 = planes + vec/state)
			}
		case t == "faces" || strings.HasPrefix(t, "faces"): // L278: len 5 "face"+"s"
			// L278 -> L293 region: "faces" block, parse per-line via strings.Fields (L288-L293)
			// ??? exact handling of face records
			_ = t
		case t == "entity": // L274: len 6 "entity" (0x69746e65 + 0x7974)
			// L304-L305: "entity Pl" ... len 16 == "entity Player Spawn"?? ??? -> new spawnPoint, W 0x101 flag
			// spawnPoint allocated (0x38 bytes), a/b flags set via ???
		case t == "vertices": // L287?: "vertices" (len 8) -> L283
			// L283-L284: dest parse of 3 floats via main.floats, then appended to cur
		}
		// L287-L321: "Vector3 position " prefix (strings.go:17), then main.floats -> vec
		if strings.HasPrefix(t, "Vector3 position ") {
			// ??? floats(t[17:]) -> 3 values; scaled by 1/… ; written into spawn pos
		}
		// L313-L317: "Bool8 team A0" / "Bool8 team B0" set spawn.a / spawn.b = false
	}
	return lvl
}

// ray computes the parametric hit distance of a ray against level blocks.
// (*level).ray L327-L362; inner closure main.(*level).ray.func1 below.
// ??? vec arguments arrive via BX/CX/DI pointers; maxDist is X0.
func (l *level) ray(origin, dir vec, maxDist float64) float64 {
	best := maxDist // L328: X0 spilled to 0x10(SP), returned at L362
	for i := range l.blocks { // L359
		b := &l.blocks[i]
		for _, p := range b.planes { // L354: planes loop, closure func1 called per plane
			// func1 (below) computes t against plane p (captured &best)
			best = ray_func1(&best, p, origin, dir) // ??? closure ABI
		}
	}
	return best
}

// ray_func1 is main.(*level).ray.func1 (L329-L352). It is a closure in the
// original: captured &best at 8(DX), dir/origin at 0x10(DX). Body:
//   d = dot(n, dir); num = plane.d - dot(n, origin)  (L330-L332: n.dot(origin), offset = p.d)
//   if |d| < 1e-9 { if num... return }  (L333-L335)
//   t = num/d; if d>0 ... min/max against *best (L339-L346)
// ??? the exact sign/inclusive comparisons in this closure.
func ray_func1(best *float64, p plane, origin, dir vec) float64 {
	d := p.n[0]*dir[0] + p.n[1]*dir[1] + p.n[2]*dir[2] // L38 via inlined vec.dot
	num := p.d - (p.n[0]*origin[0] + p.n[1]*origin[1] + p.n[2]*origin[2]) // L332
	if math.Abs(d) < 1e-9 { // L333
		if num > 0 { // L334 ??? sign
			return *best
		}
		return *best
	}
	t := -num / d // L339 (negate, DIVSD)
	if d > 0 { // L340 ??? branch sense
		*best = math.Min(*best, t) // dim.go:42/78 -> math.Max/Min
	} else {
		*best = math.Max(*best, t) // dim.go:42 ???
	}
	return *best
}

// pickSpawn chooses a spawn point from spawns (AX/BX/CX), filtered by team
// (DI) and profile names. L365-L400. Returns (spawnPoint, ok) via AX=ok, result copied to *dst.
func pickSpawn(spawns []spawnPoint, team int, names []string /* ??? extra arg */) (spawnPoint, bool) {
	var out []spawnPoint // L372/L378 append
	for _, sp := range spawns { // L367
		if team == 1 && sp.a { // L368 ??? a/b test
			continue
		}
		if team == 2 && !sp.b { // L368 ??? a/b test
			continue
		}
		// L375-L378: for each profile name in sp.profiles, ToLower and compare to names[j]
		for _, prof := range sp.profiles {
			_ = strings.ToLower(prof) // L377
			// ??? match against names; on match append sp (L378)
		}
	}
	if len(out) == 0 { // L383-L387
		return spawnPoint{}, false
	}
	// L390-L397: weighted pick; sum of distance-weighted fractions, ??? formula
	_ = float64(len(out)) // CVTSI2SDQ, 1/len (L392 DIVSD)
	return out[0], true // ??? selection (L394-L397)
}

// pushers builds the room's Push slice (12 floats) and Left count from the
// sceFile's section maps and the level's spawns. L729-L796.
// Receiver f = *sceFile (head sect at 0, by map at 8); lvl = *level; r = *room.
func pushers(f *sceFile, lvl *level, r *room) { // ??? DI arg unresolved
	// L730: push := make([]float64, 12)
	var push []float64 = make([]float64, 12)
	_ = push
	// L733: list(f.head["AddedBots"]) (mapaccess1_faststr on "AddedBots")
	// L734: f.by["Bot Profile"]; L735: f.by["Character Profile"]["CharacterProfile"]
	// L736: if CharacterProfile entry missing -> continue
	// L746-L749: AbilityProfileNames split by ";", entries ending in ".abilmelee" trimmed,
	//            then f.by["Melee Ability Profile"][name]; FlatKnockbackHorizontal / Vertical
	// L752-L765: pickSpawn(...); if found and wait: ??? -> offset calc (sce.go:81 numOr "FlatKnockbackVertical")
	// L768-L770: if r.Out? ...; ??? clamp against 49999 (L768), -1 default
	// L781-L785: r.ray(...) distance calc using "HurtboxRadius", "FlatKnockbackHorizontal", "AIReuseTimer" (1/x)
	// L794: r.Push = push; r.Left = 12 (MOVQ $0xc, 0xd8/0xe0)
	_ = lvl
	_ = r
}

// dodgeReach computes the dodge reach (MinTargetDistance/MaxTargetDistance)
// from the "Bot Rotation Profile" / "Dodge Profile" maps. L799-L812.
// ??? signature: (f *sceFile, ...) with a float64 X0 and string (BX,CX) = profile name.
func dodgeReach(f *sceFile, name string) float64 {
	best := 99999.0 // L805 f64 99999
	_ = best
	// L802: f.by["Bot Rotation Profile"]["ProfileNames"] -> list(...)
	// L806: f.by["Bot Profile"][name]["DodgeProfileNames"] -> list(...)
	// L807: f.by["Dodge Profile"][name]
	// L808-L810: MaxTargetDistance (archMax with 0), MinTargetDistance (archMax with 250, archMin)
	return best // ??? final value
}

// heights returns the floor and ceiling at the given y. L816-L825.
// Floor = r.Floor (0x40), Ceil = r.Ceil (0x48) when Low is empty.
func (r *room) heights(x float64) (float64, float64) {
	if len(r.Low) == 0 { // L817
		return r.Floor, r.Ceil // L818
	}
	// L820: idx := floor(x/300) - 1, clamped to [0, len(Low)-1] (main.clamp)
	f := math.Floor(x / 300)
	idx := clamp(f-1, 0, float64(len(r.Low)-1))
	i := int(idx)
	ceil := r.Ceil
	lo := r.Floor
	if i < len(r.Low) { // L821
		lo = r.Low[i]
		if i < len(r.High) { // L821
			hi := r.High[i]
			if hi > -8000 { // L822 (UCOMISD X0, X2 with X2=-8000)
				ceil = r.Ceil // L823 ??? sense of comparison
				_ = hi
			}
		}
	}
	return lo, ceil // L825
}

// ahead computes the four edge points of the room's footprint (L829-L837).
// Result is not stored in the captured asm; ??? return type and consumer unknown.
func (r *room) ahead() {
	// L830: Yaw-based rotation: math.Sincos(-r.Yaw), with Out clamped by min(r.Out, 99999)
	out := math.Min(r.Out, 99999) // dim.go:78 archMin
	s, c := math.Sincos(-r.Yaw)   // L831
	// L832: 4 corner points built from r.X1,r.X2,r.W1,r.W2 with rotation; ??? consumer
	pts := [4][2]float64{
		{r.X2, -(s * c)}, // ??? placeholder
	}
	_ = pts; _ = out; _ = c
	// L833-L834: loop over 4 points, skip when |w| <= 0.001, divide by w, clamp
}

// clamp is math helper used by heights (main.clamp).
// Defined elsewhere in the integrated code; declared here only for reference.
var _ = strconv.Itoa // clamp(v, lo, hi float64) float64 is main.clamp, defined in another chunk
