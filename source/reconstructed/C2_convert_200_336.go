// Fragment for main.convert, source lines L200-L336 (statements only, to be spliced
// into the body of convert). Not a standalone file.
//
// Locals used here but declared outside this range (best guesses):
//   s        sect (map[string]string)  stack 0x520(SP): the scenario-level sect ("ToggleLeftRight", "StrafeSwapMinPause", ...)
//   p        sect                      stack 0x4b8(SP): the player/hero sect ("Friction", "IsFlyer", "HasJetpack", "Gravity", "FlightVelocityUp", ...)
//   sf       *sceFile                  stack 0x528(SP): parsed .sce file ("Recorded Movement" map)
//   r        *room                     stack 0x940(SP): current room (r.Dist, r.Yaw, r.Floor, r.Ceil, ...)
//   unit     float64                   stack 0x158(SP): time/speed divisor (all "...Time"/"...Pause" values are divided by it)
//   eye      float64                   stack 0x2d0(SP): eye height
//   pats     []pat                     stack 0x420/0x428/0x430(SP): ptr/len/cap of the pattern slice
//   ch0,ch1  float64                   stack 0x2e0/0x2e8(SP): base profile-change values (pre-range)
//   base0,base1 float64                stack 0x360/0x358(SP): base position terms (pre-range) ??? meaning unknown
//   opts     []string                  stack 0x340(SP) with index i at 0x2b8(SP): candidate values ??? (rand-driven pick, L200)
//   pt       pat                       stack 0x1d0..0x280(SP): the pattern literal being built (fields offsets match pat in types.go)
//   pos      vec                       spawn position ??? (0x390(SP), 0x398(SP))
//   fly      float64                   stack 0x388(SP): movement mode (0,1,2,3,...) ??? meaning
//   spawnY   float64                   stack 0x368(SP): spawn offset accumulator ???
//   ok       bool                      stack 0x918(SP) ???
//   keyed    bool                      stack 0x208/0x918 region ??? (see L203)
//   keep     bool                      set in L230-L232 (elided in disassembly) ???
//   flyVelUp, flyAccelUp, flyVelDown, flyAccelDown float64   stack 0x3a0/0x3a8/0x3b0/0x3b8(SP) (flight/jetpack speeds)
//   v168     float64                   stack 0x168(SP) ??? (subtracted from spawn Y)
//   speedScale float64                 stack 0x170(SP) ???
//   fly, ok, spawnY, base0, base1, ch0, ch1, opts, i, pats: see above
//   Unresolved bare-???-markers are placeholders; grep the file for "???".
//   sect/pat/vec/room/sceFile types are as in types.go.

// BEGIN convert L200-L336

	// L200 ??? sub-map built from a rand-driven pick (rand result 0x808 not used in this range)
	sub := sect{"w": opts[i]}
	pt.weight = sub.numOr("w", 1)

	// L202
	pt.LrMin = s.numOr("MinLRTimeChange", 0) / unit
	pt.LrMax = s.numOr("MaxLRTimeChange", 0) / unit

	// L203-L204
	if s["ToggleLeftRight"] == "false" {
		pt.Side = 0
	}

	// L206
	pt.PMin = s.numOr("StrafeSwapMinPause", 0) / unit
	pt.PMax = s.numOr("StrafeSwapMaxPause", 0) / unit

	// L207-L208
	if pt.PMax > 0.03 {
		if p.numOr("Friction", 0) > 1 {
			pt.Stop = 1
		}
	}

	// L210
	pt.Dmin = s.numOr("MinTargetDistance", 0)
	pt.Dmax = s.numOr("MaxTargetDistance", 1000)

	// L211
	pt.FbMin = s.numOr("MinFBTimeChange", 0) / unit
	pt.FbMax = s.numOr("MaxFBTimeChange", 0) / unit

	// L212-L213
	if s["ToggleForwardBack"] == "true" && pt.FbMin < 30 {
		pt.Fb = 1
	}

	// L215-L216
	if s["DamageReactionChangesDirection"] == "true" {
		pt.React = 1 - s.numOr("DamageReactionChanceToIgnore", 0.5)
	}

	// L218
	pt.ChMin = ch0 / unit
	pt.ChMax = ch1 / unit

	// L219-L220
	if s.numOr("MaxProfileChangeTime", 0) > 0 {
		pt.ChMin = s.numOr("MinProfileChangeTime", 0) / unit
		pt.ChMax = s.numOr("MaxProfileChangeTime", 0) / unit
	}

	// L222
	jf := clamp(s.numOr("JumpFrequency", 0), 0, 1)
	jmin := s.numOr("MinJumpTime", 0.3)
	jmax := s.numOr("MaxJumpTime", 0.6)
	pt.Jf = jf
	pt.JMin = jmin / unit
	pt.JMax = jmax / unit

	// L223
	pt.UdMin = s.numOr("ToggleUpDownMinTime", 0.2) / unit
	pt.UdMax = s.numOr("ToggleUpDownMaxTime", 0.5) / unit

	// L224
	pt.UpMin = s.numOr("UpDownSwapPauseMinTime", 0) / unit
	pt.UpMax = s.numOr("UpDownSwapPauseMaxTime", 0) / unit

	// L225-L226: "PlaybackProfile" selects a recorded-movement profile. Lookup details
	// (the repeated rec[profile]["Keys"] byte compares) are summarised; ??? exact nesting.
	profile := s["PlaybackProfile"]
	playback := profile != ""
	if playback {
		override := s["PlaybackOptions.OverrideMovement"] != "false"
		if override {
			rec := sf.by["Recorded Movement"]
			keys := rec[profile]
			// L226 ??? inner checks on keys["Keys"] (len 5 == "still", "tilt"-style text) elided
			if keys["Keys"] == "still" {
				// L227-L228: fixed "still" pattern
				pt.LrMin = 0.2
				pt.LrMax = 0.2
				pt.PMin = 0
				pt.PMax = 0
				pt.Stop = 0
				pt.Side = 0
				pt.Dmin = 0
				pt.Dmax = -1
				pt.Fb = 0
				pt.React = 0
				pt.Jf = 0
			}
			// ??? L229-L232 (elided in disassembly) decide whether the pattern is kept
		}
	}

	// L233: ??? keep = <flag from L230-232> || pt.Jf > 0
	if keep || pt.Jf > 0 {
		// L234: pats = append(pats, pt)
		pats = append(pats, pt)
	}

	// L236-L243: post-pass over pats; ??? exact sub-loop semantics
	// (for j: if Dmax < 0 then Dmax = 1000; for k back from end: Dmax *= 1.5 on
	// a value taken from the previous element; then per-element Dmax/Dmin clamps)
	for j := range pats {
		if pats[j].Dmax < 0 {
			pats[j].Dmax = 1000
		}
	}
	for k := len(pats) - 1; k >= 0; k-- {
		pats[k].Dmax *= 1.5
	}

	// L245-L246
	if len(pats) == 0 {
		return "", "The file has no movement for this target." // ??? first result type/zero value
	}

	// L250: spawn position. pos[1] = 4000 (0x398).
	pos := vec{}
	pos[0] = base0 + base1 - eye // ??? which vec index (0x390)
	pos[1] = 4000               // 0x398 = 0x40af400000000000

	// L251-L254: flight (IsFlyer == "true")
	if p["IsFlyer"] == "true" {
		fly = 1
		flightVelUp := p.numOr("FlightVelocityUp", 0)
		flightAccelUp := p.numOr("FlightAccelUp", 2000)
		flyVelUp = flightVelUp * unit          // 0x3a0
		flyAccelUp = flightAccelUp * unit * unit // 0x3a8
		flightVelDown := p.numOr("FlightVelocityDown", 0)
		flightAccelDown := p.numOr("FlightAccelDown", 2000)
		flyVelDown = flightVelDown * unit          // 0x3b0
		flyAccelDown = flightAccelDown * unit * unit // 0x3b8
	} else if p["HasJetpack"] == "true" {
		// L256-L258 ??? jetpack branch (fly = 2 or 0 depending on a ??? condition)
		fly = 2
		jpMaxZ := p.numOr("JetpackMaxZVelocity", 0) * unit // 0x3d0
		_ = jpMaxZ
	}

	// L257-L264 (jetpack / gravity / thrust)
	// L261: 0x3c0 = Gravity * 800 * unit * unit (only in ??? sub-branch)
	// L263: 0x3d8 = max(JetpackThrust*unit*unit - 0x3c0, 300)
	jetThrust := p.numOr("JetpackThrust", 0) * unit * unit
	_ = jetThrust
	// L264: 0x378 = min(Acceleration, 100000) * unit * unit
	accel := math.Min(p.numOr("Acceleration", 0), 100000)
	accelScaled := accel * unit * unit
	_ = accelScaled

	// L265-L266: TerminalVelocity
	termV := p.numOr("TerminalVelocity", 0) * unit
	if termV <= 0 {
		termV = 10000
	}

	// L268-L269 ??? if (fly-related float 0x3c8 > 0 && 0x3c0 > 0 && Gravity > 50) { fly = 3 }
	if false { // ??? real condition (L268-L269)
		fly = 3
	}

	// L271-L275: ??? checks on room/p fields, sets ok (0x918) and fly
	// L276: kind = 2 (0x8a8)
	// L277-L284: ??? sign tests on 0x428/strings.go:63 (min/max of len) elided

	// L280-L281 ??? if 20 > ??? && fly == 1 { zero 0x390 }

	// L284: 0x368 = 480 * ??? (0x170 is a per-frame scale; ??? name)
	spawnY = 480 * speedScale // speedScale = 0x170(SP) ???

	// L285-L292: spawn offset from SpawnOffsetMin axes
	if ok {
		// L290 (ok && flyer): spawnY += p.axis("SpawnOffsetMin", "Y")
		spawnY += p.axis("SpawnOffsetMin", "Y")
	} else {
		// L288: spawnY = p.axis("SpawnOffsetMin","X") + 512*speedScale
		spawnY = p.axis("SpawnOffsetMin", "X") + 512*speedScale
	}
	// L286 (else of L285): rotated offset using room yaw
	//   x := p.axis("SpawnOffsetMin", "X")
	//   y := p.axis("SpawnOffsetMin", "Y")
	//   spawnY = x*math.Cos(r.Yaw)*?? + r.Dist + math.Sin(r.Yaw)*y - ???168
	// (exact operand grouping per asm: t = x*cos(yaw); t = t + r.Dist + sin(yaw)*y - v168)
	{
		x := p.axis("SpawnOffsetMin", "X")
		cy := math.Cos(r.Yaw)
		y := p.axis("SpawnOffsetMin", "Y")
		sn := math.Sin(r.Yaw)
		spawnY = x*cy + r.Dist + sn*y - v168 // ??? v168 = 0x168(SP), outside range
	}

	// L292-L300: loop over pats (n = len(pats), index jj)
	for jj := 0; jj < len(pats); jj++ {
		// L294-L297: clamp pats[jj].Dmin / Dmax against room.? (0x30(AX)= In) ???
		if p2 := pats[jj].Dmin; p2 < 0 {
			// ??? elided
		}
		// L298: pats[jj].Dmax = max(pats[jj].Dmin?, ???) (math.Max with a ??? value)
		// L300: pats[jj].Dmax = min(room.ahead(...) - ... - 40, ...) via math.Max/Min pairs
	}

	// L301-L307: ??? per-pattern speed-ish adjustments (0.7071 = 1/sqrt2 diagonal factor,
	// 1216 offset, 450 cap)
	// L302: if 1216+base > pats[k].Dmax { pats[k].Dmax = 1216 + base }  (0x118(SP) = base)
	// L303-L304: scale 0x378 by 0.7071 when raised
	// L307-L308: if pats[k].Dmax > 450 { pats[k].Dmax = 0x407c200000000000 (= 450?) }

	// L311-L312: if pats[k].Dmax > 3600 { spawn term = 1.25 * spawnY; ... }
	// L316-L320: min/max clamp of Dmin/Dmax against 3600 and room.(Dmax) ???
	// L321: if pats[k].Dmax... (see asm)

	// L324-L327: clamp spawn term with clamp(spawnY, lo, hi) and max(.., 0x4079000000000000 = 400)
	// L328-L336: room.heights() comparison (-8000) -> spawn.Y = r.Ceil - v1c0 (if heights > -8000)
	//             and final spawn Z = r.? + v2c8 - 0x8f8  (stored 0x390)

// END convert L200-L336
