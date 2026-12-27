package main

import (
	"math"
	"sort"
)

// Chunk R2: main.findRoom source lines 506-end. Statements are meant to be spliced
// into findRoom (after the 404-505 chunk). Declared outside this range (guessed):
//   seen     map[ij]bool        stack 0x1240(SP)  visited cells
//   queue    []ij               stack 0x2a8(len) 0x2b0(cap) 0xf10(ptr)  BFS queue
//   lv       *level             stack 0xf68(SP)   receiver of level.ray
//   rm       *room              stack 0xf38(SP)   room being filled
//   sc       ??? *sceFile       stack 0xf88(SP)   .by["Character Profile"] lookups
//   ht       float64            stack 0x170(SP)   cell size used as ray threshold
//   ox, oy   int                stack 0x348/0x350 cell offsets
//   fx, fy   float64            stack 0x7c0/0x7c8 start point (cell units)
//   origin   vec                stack 0x390/0x398/0x228 start position
//   dodge    float64            stack 0x318(SP)   clamp bound value
//   rowSpan  map[int]span       stack 0x10d8(SP)  per-y x-extent of visited cells
//   colSpan  map[int]span       stack 0x10a8(SP)  per-x y-extent of visited cells
//   groups   map[int][]float64  stack 0x1210(SP)  value groups 0..3
//   ray-based lists: sub-maps are re-created by the 404-505 chunk
//
// BEGIN findRoom L506-end

	// L506 cell of the current position
	cur := ij{int(fx) + ox, int(fy) + oy}

	// L507 skip visited cells (continue)
	if seen[cur] {
		continue
	}
	// L510 grid bounds: x,y must be in [-57,57]; otherwise continue
	if uint(cur[0]+57) > 114 || uint(cur[1]+57) > 114 {
		continue
	}
	// L513 ray test; expand only when the ray length is >= ht
	// ??? vec arguments of lv.ray are a guess: origin = (X1, X2, 0x228), dir = cell vec
	if lv.ray(vec{}, vec{}) < ht {
		continue
	}
	// L516 mark visited
	seen[cur] = true
	// L517 enqueue
	queue = append(queue, cur)
	// L524 ... L530: the enqueue loop above is the BFS body; once the queue is empty:
	// L530 build row/column spans of every visited cell
	for c := range seen {
		// L524-527 row map keyed by y, extent over x
		if s, ok := rowSpan[c[1]]; ok {
			rowSpan[c[1]] = span{lo: min(s.lo, c[0]), hi: max(s.hi, c[0])} // L525
		} else {
			rowSpan[c[1]] = span{lo: c[0], hi: c[0]} // L527
		}
		// L524-527 column map keyed by x, extent over y (same pattern)
		if s, ok := colSpan[c[0]]; ok {
			colSpan[c[0]] = span{lo: min(s.lo, c[1]), hi: max(s.hi, c[1])} // L525
		} else {
			colSpan[c[0]] = span{lo: c[1], hi: c[1]} // L527
		}
	}

	// L534 closure func4(x, y int) float64: ray length from origin toward cell (x,y)
	// ??? captured: posFn (funcval, returns vec), origin, lv and a float; body approximate
	func4 := func(x, y int) float64 {
		if uint(x+56) >= 113 || uint(y+56) >= 113 {
			return 99999
		}
		p := posFn(x, y) // L538 ??? posFn is the captured funcval at 0x8(DX)
		d := vec{p[0] - origin[0], p[1] - origin[1], p[2] - origin[2]} // L539
		return lv.ray(origin, d) + extra // L539 ??? extra = captured float
	}

	// L542-547 fill groups: group 0 and 1 from row spans, 2 and 3 from column spans
	for k, s := range rowSpan {
		groups[0] = append(groups[0], func4(s.hi, 0)) // L542
		groups[1] = append(groups[1], func4(k, 1))    // L543 ??? arg order approximate
		groups[2] = append(groups[2], func4(s.lo, 2)) // L546 ???
		groups[3] = append(groups[3], func4(k, 3))    // L547 ???
	}

	// L549 closure func5(i int) float64: 90th percentile of group i
	func5 := func(i int) float64 {
		v := groups[i] // L550
		sort.Float64s(v) // L551
		return v[int(float64(len(v)-1)*0.9)] // L552
	}

	// L555-560: fixed 4-element arrays (zeroed), then iterate over seen
	var arr1 [4][1]float64 // ??? L555 zeroed working arrays (0x420, 0x5d0); shape guessed
	_ = arr1
	for i := 0; i < 36; i++ { // L557-558 ??? 36 (0x24) entries set to 0xf869f000...
		_ = i
	}
	for c := range seen { // L560
		// L562-568 radial sample: angle = c.index * 10deg, value = ray length
		// ??? this loop is unreadable from the disassembly alone; see asm L560-591
		_ = c
	}

	// L592-608: sample percentiles and set room fields
	rm.Me[0] = 0 // ??? placeholder for L592 (value from 0x1240 times 0x170 squared)
	// L608 room-level calls (main.dodgeReach) - ??? result stored to 0x3f0 / 0x548
	dodgeReachVal, _ := dodgeReach(lv) // ??? signature guessed

	// L609 closure func6(): 0x... computes the swept value for the room ray.
	func6 := func() float64 {
		return 0 // ??? body not recovered in detail, see asm L609-L683
	}
	_ = func6

	// L683-685 room field stores (exact by offset): Plain (0xc8) and In/Out
	rm.Plain = false
	rm.Out = 0
	rm.In = 0

	// L688-697: section numeric lookups from sc["Character Profile"]
	rm.X1 = 0 // ??? placeholder
	_ = dodgeReachVal

	// L708-L724: final ray probes and return. Probes with radius 9000 and 99999 sentinel.
	// ??? the function ends with `return ...` built from the room; remaining details see asm
}
// END
