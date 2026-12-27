package main

// Part R1 of main.findRoom: source lines L404-L505 (opening of the function).
// Written by the R1 agent. The R2 agent continues at L506 inside the BFS `for k` loop.
//
// Locals used from outside this range (none are needed before L506 except the
// ones declared here); the second half needs the ones listed in the final report.

import (
	"math"
	"sort"
	"strings"
)

// findRoom L404: signature. Returns the simplified box room or nil.
func findRoom(s string) (ret *room) { // L404
	defer func() { // L405 main.findRoom.func1
		if recover() != nil { // L406
			ret = nil // L407
		}
	}() // L409

	idx := strings.Index(s, "[Map Data]") // L411  (0x218)
	if idx < 0 {                          // L411
		return nil // L412
	}
	sf := parseSce(s)                        // L414  *sceFile (0xf88)
	mapScale := sf.head.numOr("MapScale", 1) // L415  float64 (0x2d8)
	body := strings.TrimSpace(strings.Replace(s[idx+len("[Map Data]"):], "\r", "", -1)) // L416

	var lv *level // (0xf68)
	if len(body) > 0 && body[0] == '{' { // L418
		lv = readJSONMap(body, mapScale) // L419
	} else {
		lv = readReflexMap(body, mapScale) // L421
	}
	if lv == nil || len(lv.blocks) == 0 || len(lv.blocks) > 20000 { // L423
		return nil // L424
	}

	bots := realBots(sf) // L426 ??? returns []string (ptr,len,cap) (0xf90)
	if len(bots) == 0 { // L427
		return nil // L428
	}
	name := bots[0] // L430 ??? first entry
	if strings.HasSuffix(name, ".bot") || strings.HasSuffix(name, ".rot") { // L430-431
		name = name[:len(name)-4] // L432 ??? (0xf18 ptr, 0x820 len)
		var prof string           // (0xf80 ptr, 0x708 len)
		if pl := list(sf.by["Bot Rotation Profile"][name]["ProfileNames"]); len(pl) > 0 { // L432
			prof = pl[0]
		}
		botSect := sf.by["Bot Profile"][prof]                            // L434 sect (0xf98)
		botChar := botSect["CharacterProfile"]                           // L435 string (0x12f0/0x12f8 in later use)
		charSect := sf.by["Character Profile"][botChar]                  // L435 sect (0xf20)
		pcs := list(sf.head["PlayerCharacters"])                         // L436 []string (0xf60, 0x550)
		playerProf := sf.head["PlayerProfile"]                           // L436 string (0xee8 ptr, 0x68 len)
		if len(pcs) > 0 {                                                // L436-437
			playerProf = pcs[0]
		}
		playerTeam := int(sf.head.numOr("PlayerTeam", 1)) // L437 (0x370)
		botTeams := int(sf.head.numOr("BotTeams", 2))     // L437 (0x810)

		p1, ok1 := pickSpawn(lv.spawns, playerTeam, playerProf) // L438 vec (0x390), bool (0x59)
		p2, ok2 := pickSpawn(lv.spawns, botTeams, prof, botChar) // L439 vec (0x2b8), bool (AL, 0x5a)
		if !ok1 || !ok2 {                                        // L440-441
			return nil // L441
		}

		p2[0] += charSect.axis("SpawnOffsetMin", "X") // L443 (0x2b8)
		p2[1] += charSect.axis("SpawnOffsetMin", "Y") // L444 (0x2c0)
		zOff := charSect.axis("SpawnOffsetMin", "Z")  // L447 (0xac8) ??? line attr L447
		halfBB := 0.5 * charSect.numOr("MainBBHeight", 0) // L445 (0x6f0)

		// L446 delta from p1 to p2 (0x7f8, 0x800, 0x808)
		dx := p2[0] - p1[0]
		dy := p2[1] - p1[1]
		dz := p2[2] - p1[2]
		hyp := math.Hypot(dx, dy)  // L446-447 (0x210)
		yaw := math.Atan2(dy, dx)  // L447 (0x208)

		r := &room{ // L447 (0xf38) ; V = 4 (0xf0)
			Dist:  hyp,
			Yaw:   yaw,
			X1:    -99999,
			X2:    99999,
			W1:    -99999,
			W2:    99999,
			Out:   99999,
			Floor: -99999,
			Ceil:  99999,
			Start: dz + halfBB + zOff, // L447
			Drop:  99999,              // L447 (0x58)
			V:     4,                  // L447
		}
		if r.Dist < 150 { // L448
			return nil // L449
		}

		up := vec{0, 0, 1}  // L451 (0x290)
		dn := vec{0, 0, -1} // L453 (0x1d8)
		origin := vec{p2[0], p2[1], p2[2] + 2} // L452 (0x8d0) = p2 + 2*up
		down := lv.ray(origin, dn, 9000)       // L453 ??? ray(origin, dir vec, maxT float64, 0, 0, 0)
		if 9000 > down {                       // L454
			r.Floor = dz + 2 - down // L454
		}
		upd := lv.ray(origin, up, 9000) // L456 ??? same ray signature
		if 9000 > upd {                 // L457
			r.Ceil = dz + 2 + upd // L457
		}

		origin2 := vec{p1[0], p1[1], p1[2] + 2} // L459 (0x1a8) = p1 + 2*up
		if d := lv.ray(origin2, vec{0, 0, -1}, 9000); 9000 > d { // L459
			r.Drop = math.Max(d-2, 0) // L460 (dim.go archMax)
		}

		// L463: rings of radius 300..3600, five angles each (a = -2..2)
		for rad := 300.0; rad <= 3600; rad += 300 { // L463
			var lows, highs []float64 // L468 (0xf58 / 0xf78; reset each ring)
			hz := math.Max(halfBB, 2) // L468 (dim.go)
			for a := -2.0; a <= 2; a++ { // L465
				sn, cs := math.Sincos(0.3*a + r.Yaw) // L466-467 (sin, cos)
				ox := cs*rad + p1[0]                 // L467 (0x358)
				oy := sn*rad + p1[1]                 // L467 (0x360)
				oz := hz + p2[2]                     // L468 (0x368)
				o := vec{ox, oy, oz}                 // L468
				lowH := oz - lv.ray(o, dn, 9000) - p1[2] // L468 ??? ray(o, -up, 9000) - p1.z
				lows = append(lows, lowH)                // L469 ??? growslice
				highH := lv.ray(o, up, 9000) + oz - p1[2] // L469
				highs = append(highs, highH)              // L469
			}
			sort.Float64s(lows)  // L471
			sort.Float64s(highs) // L472
			r.Low = append(r.Low, lows[2])   // L473 (lows[2], 0x60/0x68/0x70)
			r.High = append(r.High, highs[2]) // L473 (highs[2], 0x78/0x80/0x88)
		}

		// L476-478 floor level (0x228)
		zc := p2[2] + halfBB // L476
		if -99999 < r.Floor { // L477
			zc = p1[2] + r.Floor + halfBB // L478
		}

		// L479-483 flyer / jetpack adjust
		if charSect["IsFlyer"] == "true" || charSect["HasJetpack"] == "true" { // L479-480 ??? is()
			lo := r.Floor - dz + halfBB // L481 (X2)
			hi := r.Ceil - dz - halfBB  // L481 (X4)
			zc = clamp(zOff+halfBB, lo, hi) + p2[2] // L481 (clamp at convert.go? main.clamp(v, lo, hi))
		}

		// L484-485
		step := math.Max(1.5*r.Dist/57, 75) // L484 (0x170) dim.go max
		span57 := 57 * step                 // L485 (0x318) ??? used later

		// L487-489: blocks whose z-range contains zc
		var hits []int // L489 (0x5b8 ...)
		for bi := range lv.blocks {                 // L487
			b := lv.blocks[bi]                      // L488
			if b.min[2] <= zc && zc <= b.max[2] {  // L488
				hits = append(hits, bi)             // L489
			}
		}
		_ = hits   // ??? consumed by the R2 part
		_ = span57 // ??? consumed by the R2 part

		// L495 func2 : grid cell centre (closure captures p1, step, zc)
		grid := func(i, j int) vec { // L495 main.findRoom.func2
			return vec{p1[0] + float64(i)*step, p1[1] + float64(j)*step, zc}
		}
		_ = grid // used by R2 part

		// L497-498 cell of p2 and BFS seed
		ix := int(math.Floor(dx / step)) // L497 (0x2e0)
		iy := int(math.Floor(dy / step)) // L497 (0x2e8)
		seen := map[ij]bool{}            // L498 map[ij]bool
		seen[ij{ix, iy}] = true          // L498
		queue := []ij{{ix, iy}}          // L499

		// L500-501 (second map with rand seed at L500 not used in this range: ???)
		dirs := [4]vec{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}} // L501 ??? constants read from stores 0xd68..0xdc0

		for len(queue) > 0 { // L502
			cur := queue[len(queue)-1]     // L503 (0x348)
			queue = queue[:len(queue)-1]   // L503
			for k := 0; k < 4; k++ {       // L505
				// L506.. continues in R2 part (neighbour test, seen/queue update)
				_ = cur
				_ = dirs[k]
				_ = seen
				_ = queue
				// --- R2 continues here ---
			}
		}
	}
	return nil // ??? unreachable in this part; R2 supplies the real tail (L506-L1288)
}
