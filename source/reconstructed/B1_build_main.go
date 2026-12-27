package main

// Reconstructed from chunk B1_build_main.asm (main.build, build.go:204, and its
// closures func2..func8 + func8.func1). Best-effort: control flow and every
// literal/format string was taken from the machine code and the rodata it points to;
// the per-scenario numeric mapping (the 13/23/32-element arr(...) calls) is only
// partly recovered and is marked ???.

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Globals used (integrator declares them):
//   g_140754f80 = tmpl       (release template, embedded tmpl_754f80.txt)
//   g_140754f90 = tmplDebug  (debug template, embedded tmpl_754f90.txt)
//   g_1407af9b1 = CPU has SSE4.1 flag (math.Ceil fast path; semantically math.Ceil)
//   g_1407afe50 = GC write-barrier flag (ignored)

// subEntry is the table of template subroutines (rodata at 0x1402c7f9x..0x1402c80ed).
// Each entry: name (len 8 or 7), float id (958, 249, 700, 201, 191, 901), keep predicate
// (funcs at main.build.func2..func7).
type subEntry struct {
	name string
	id   float64
	keep func(r row) bool
}

// build (build.go:204, lines 31-1264).
// Arguments: extra custom scenarios (AX,BX = slice ptr,len), off = BaseOff [8]bool
// (stack arg at 0xf50), set = settings (stack arg at 0xf58, 72 bytes; set.Debug at +0x40).
// Returns the final Workshop script text (result of settings.apply).
func build(extra []scenario, off [8]bool, set settings) string {
	// L207: base scenarios
	base := builtIn()

	// L209-L216: base loop. Disabled defaults (off[i]) contribute -1.0 to the id list,
	// enabled ones contribute their running index and are copied into scs.
	var ids []float64
	var scs []scenario
	for i := range base { // ??? loop index bound 8 via off[i]
		if off[i] {
			ids = append(ids, -1) // L211: bits 0xbff0000000000000 == -1.0
		} else {
			ids = append(ids, float64(len(scs))) // L215-216: CVTSI2SDQ of running count
			scs = append(scs, base[i])           // L216
		}
	}

	// L221-L226: custom scenarios passed in
	for _, s := range extra {
		ids = append(ids, float64(len(scs))) // ??? L222 index
		scs = append(scs, s)                 // L223
	}

	// L233-L234: names and descs, "Custom String(\"" + clean(x, n) + "\")" (15 and 2 byte literals)
	var names, descs []string
	for _, s := range scs {
		names = append(names, "Custom String(\""+clean(s.Name, 34)+"\")") // L233, clean n=0x22
		descs = append(descs, "Custom String(\""+clean(s.Desc, 100)+"\")") // L234, clean n=0x64
	}

	// L237: float accumulator (sum of per-scenario weights; /32768 scale, see L264)
	var total float64
	for range scs {
		total += 0 // ??? L237-L245 accumulate per-scenario value (ADDSD 0(AX)); exact field unknown
	}
	_ = total

	// L248-L253: per-scenario number arrays; each arr(...) result is one row of
	// the rows table (23 numbers, L253). ??? field mapping not recovered.
	var rowsOut []string
	var pats []string
	var abil []string
	for i := range scs {
		_ = i
		rowsOut = append(rowsOut, arr([]float64{ // ??? 23 values
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		}))
	}
	_ = pats
	_ = abil

	// L256-L258: walls / space / me. Scalar parts go through n(math.Ceil(x)).
	var wallsA, wallsB, wallsC string
	for i := range scs {
		_ = i
		w := scs[i].walls() // L256 (*scenario).walls(); return type ??? []float64
		_ = w
	}
	_ = wallsA
	_ = wallsB
	_ = wallsC

	// L258: Array(...) of 13 entries built with fmt.Sprintf (format length 0x39)
	var f13 [13]string
	// ??? each of f13[k] = n(...) or arr(...) result, filled in L258 order
	_ = f13
	sp := fmt.Sprintf("Array(%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
		f13[0], f13[1], f13[2], f13[3], f13[4], f13[5], f13[6], f13[7], f13[8], f13[9], f13[10], f13[11], f13[12])
	_ = sp

	// L261-L264: id list default "A" (single-element array when no ids)
	var idList string
	if len(ids) == 0 {
		idList = "A" // L261 literal "A" length 1
	} else {
		idList = arr(ids) // L263-L264 ??? formatting of per-id numbers
	}
	_ = idList

	// L263-L267: template choice and scale. 2^-15 scale on float ids,
	// Debug adds 0.005950927734375 (= 195/32768) to the offset.
	tp := tmpl
	scale := 3.0517578125e-05 // 1/32768
	var off0 float64 = 0
	if set.Debug {
		tp = tmplDebug
		off0 = 0.005950927734375
	}
	_ = scale
	_ = off0

	// L275-L280: subroutine table (names, ids, keep predicates)
	subs := []subEntry{
		{"walkHero", 958, func(r row) bool { return keepHero(r, 1) }},     // func2: hero == 1
		{"flyHero", 249, func(r row) bool { return keepHero(r, 2) }},      // func3: hero == 2
		{"pushMove", 700, keepPush},                                       // func4
		{"jetMove", 201, func(r row) bool { return keepVert(r, 2) }},      // func5: == 2
		{"jumpMove", 191, func(r row) bool { return keepVert(r, 3) }},     // func6: == 3
		{"useMove", 901, func(r row) bool { return keepUse(r) }},          // func7
	}

	// L282-L298: keep only subroutines used by some row (slices.IndexFunc over rows, L282)
	var sEnd []string
	var kept []string
	var used []float64
	for _, e := range subs {
		if slices.IndexFunc(rowsAll(scs), e.keep) < 0 {
			continue
		}
		// L285-L288: extract "rule (\"Subroutine <name>\")" ... "\n}\n" from tp.
		key := "rule (\"Subroutine " + e.name + "\")"
		start := strings.Index(tp, key)
		if start < 0 {
			panic("subroutine not found")
		}
		rest := tp[start:]
		end := strings.Index(rest, "\n}\n")
		body := rest[:end+3]
		kept = append(kept, strings.TrimLeft(body, "\n"))
		used = append(used, e.id)
		sEnd = append(sEnd, e.name)
	}
	_ = used
	_ = sEnd

	// L291-L301: join the lists and replace the template placeholders.
	joinedNames := strings.Join(names, ", ")
	joinedDescs := strings.Join(descs, ", ")
	joinedIDs := strings.Join(rowsOut, ", ")
	joinedSub := strings.Join(kept, "\n")
	_ = joinedSub

	type repl struct{ old, new string }
	repls := []repl{
		{"Array(Custom String(\"@NAMES@\"))", "Array(" + joinedNames + ")"},
		{"Array(Custom String(\"@DESCS@\"))", "Array(" + joinedDescs + ")"},
		{"Array(Array(987001))", "Array(" + joinedIDs + ")"}, // ??? rows
		{"Array(Array(987002))", "Array(" + joinedIDs + ")"}, // ??? pats
		{"Array(Array(987003))", "Array(" + joinedIDs + ")"}, // ??? scen
		{"Array(987004)", "Array(" + joinedIDs + ")"},        // ??? spot
		{"Array(Array(987006))", "Array(" + joinedIDs + ")"}, // ??? abil
		{"Array(987005)", arr(ids)},                          // ??? front
	}
	out := tp
	for _, r := range repls {
		out = strings.Replace(out, r.old, r.new, 1) // L301
	}

	// L303: final settings apply
	return set.apply(out)
}

// clean is main.clean (build.go:188); truncates/sanitizes a label to n characters.
// ??? body is in another chunk; signature only.
func clean(s string, n int) string

// arr is main.arr (build.go:173): "Array(" + comma-joined numbers + ")". ??? signature.
func arr(v []float64) string

// n is main.n (build.go:170): number formatting of a float64. ??? signature.
func n(x float64) string

// round up helper used at L258 (math.Ceil; the CPU-flag branch is equivalent).
func ceilN(x float64) string { return n(math.Ceil(x)) }

// keepHero, keepVert, keepUse, keepPush implement the predicates of main.build.func2..func7.
func keepHero(r row, h int) bool { return int(r.Spawn) == h } // ??? field mapping (func2/func3 compare an int)

func keepVert(r row, v float64) bool { return r.Vert == v } // func5/func6: float compare

func keepPush(r row) bool { return r.Vert == 1 || r.Vert == 2 } // func4: 0x30 field == 1 or == 2

func keepUse(r row) bool { return r.Ach != 0 } // func7: flag != 0 (field ??? Ach)

// rowsAll flattens scenario rows for the IndexFunc at L282 (??? original iterates the rows of each scenario).
func rowsAll(scs []scenario) []row {
	var all []row
	for _, s := range scs {
		all = append(all, s.Rows...)
	}
	return all
}

// builtIn, walls, settings.apply are defined in other chunks.
// func8.func1 (build.go:283): wrapper `func(r row) bool { return pred(r) }` that calls
// the captured predicate; it is the closure passed to slices.IndexFunc at L282.
// Written as a function literal in build above via keepX.
