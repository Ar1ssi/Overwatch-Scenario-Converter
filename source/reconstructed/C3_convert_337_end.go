package main

import (
	"fmt"
	"math"
	"strings"
)

// ---------------------------------------------------------------------------
// BEGIN convert L337-end
//
// Fragment for splicing at the end of main.convert (not a standalone block).
// Outside locals read here, declared earlier in convert (slot -> guess):
//   0x158(SP) fps       float64   divisor for "/ fps" (60)
//   0x2c8(SP) f2c8      float64   ???
//   0x8f8(SP) f8f8      float64   ???
//   0x1c0(SP) f1c0      float64   ???
//   0x2d0(SP) f2d0      float64   compared to 20 at L351
//   0x388(SP) flag1     float64   compared to 1 at L345/L381/L383
//   0x3c0(SP) f3c0      float64   tested > 0 at L383
//   0x1e0(SP) f1e0      float64   tested > 0 at L381
//   0x940(SP) rb        *struct   float64 field at +0x50 (L338) ???
//   0x420(SP) rowsIn    []row     ptr 0x420, len 0x428 (rowsIn[0].Vup used)
//   0x4e8(SP) keys      []string  ptr 0x4e8, len 0x290 (keys[0] used)
//   0x530(SP) profiles  map[string]sect
//   0x4b8(SP) sec       sect      scenario section (numOr / lookups)
//   0x500(SP) root      sect      scenario root section (numOr / lookups)
//   0x528(SP) sf        *sceFile  head (+0), by (+8)
//   0x550(SP) aiSect    sect      section for UseAbility* keys
//   0x80(SP)  idx       int       index result, <0 tested at L346
//   0x438(SP) moves     []move    ptr/len/cap 0x438/0x440/0x448 (L394 append)
//   0x8d0(SP) out       []row     ptr/len/cap 0x8d0/0x8d8/0x8e0 (L411 append)
//   scen                *scenario the scenario being converted (L427 finish arg) ???
//   kills               int       ??? (L415-L416, L423)
//   prevMath            float64   last math result before L337 (0x10(SP)) ???
//
// Locals first assigned in this range: f398, f408, f318, f400, f410, f418, f390,
// useMin, useMax, useFreq, tl, timelimit, n.
// ??? marks anything not fully recovered; see the report.

	// L337
	f398 = math.Max(prevMath-f2c8-f8f8, f390+20) // dim.go:42 archMax

	// L338
	f408 := clamp(rb.f50-f1c0+f2c8-f8f8, f390, f398)

	// L341-L343 keys[0] profile
	if len(keys) > 0 {
		if ab := profiles[keys[0]]; ab != nil {
			f318 := clamp(ab.numOr("BlockedMovementPercent", 0), 0, 1) // L342
			f400 := f318
			f410 := ab.numOr("BlockedMovementReactionMin", 0) // sce.go:81
			f418 := ab.numOr("BlockedMovementReactionMax", 0) // sce.go:81
			_ = f400
		}
	}

	// L344 (merge point)
	f410 = math.Max(f410/fps, 0.03)
	f418 = math.Max(f418/fps, 0.06)

	// L345 ??? cond0 is tested in an elided part of the listing
	if cond0 && flag1 == 1 {
		// L346: idx < 0 -> L350 branch
		if idx < 0 {
			// L350
			f398 = rowsIn[0].Vup * 0.6
			// L351
			if f2d0 < 20 {
				// L352
				f390 = -rowsIn[0].Vup * 0.35
			}
		} else {
			// L347
			mh := sec.numOr("MainBBHeight", 0)
			f398 = 640 - mh*0.5
			// L348
			f390 = -f398
		}
	}

	// L357 AbilityProfileNames split on ";"
	for _, raw := range strings.Split(sec["AbilityProfileNames"], ";") {
		// L358
		t := strings.TrimSpace(raw)
		// L359-L361
		i := strings.LastIndex(t, ".")
		if i < 0 {
			continue
		}
		// L363-L365
		name := t[:i]
		ab := sf.by["Movement Ability Profile"][name]
		if ab == nil {
			ab = sf.by["Sprint Ability Profile"][name]
		}
		// L367 ??? body at L368 is elided; assumed continue
		if ab == nil || ab["AIUseInCombat"] == "false" {
			continue
		}

		// L371-L373
		endVelFactor := ab.numOr("EndVelocityFactor", 1)
		maxCharges := ab.numOr("MaxCharges", 1)
		chargeTimer := math.Max(ab.numOr("ChargeTimer", 1)/fps, 0.01)
		chargesOnSpawn := ab.numOr("ChargesOnSpawn", 0)
		delayAfterUse := ab.numOr("DelayAfterUse", 0)
		reuse := math.Max(delayAfterUse, ab.numOr("AIReuseTimer", 0))
		aiMinTargDist := ab.numOr("AIMinTargDist", 0)
		aiMaxTargDist := ab.numOr("AIMaxTargDist", 100000)
		aiMaxSelfHealth := ab.numOr("AIMaxSelfHealth", 100)
		var onGround, inAir float64
		if ab["AIUseOnGround"] != "false" { // build.go:181
			onGround = 1
		}
		if ab["AIUseInAir"] != "false" { // build.go:181
			inAir = 1
		}
		// L374-L377
		if len(ab["ChargesOnSpawn"]) == 0 {
			chargesOnSpawn = maxCharges
		}
		chargesOnSpawn = math.Min(chargesOnSpawn, maxCharges)

		// L379-L384 movement moves
		if ab.numOr("SpeedModifier", 0) > 0 {
			moves = append(moves, move{Kind: 3, Speed: ab.numOr("SpeedModifier", 0)})
		} else if mv := ab.numOr("MainVelocity", 0); mv > 0 && f1e0 > 0 && (flag1 != 1 || inAir > 0) {
			moves = append(moves, move{Kind: 1, Speed: mv * fps})
		} else {
			uv := ab.numOr("UpVelocity", 0)
			if uv > 0 && (flag1 == 0 || flag1 == 3) && f3c0 > 0 {
				moves = append(moves, move{Kind: 2, Speed: uv * fps})
			}
		}
		// L385-L387 ??? (*room).heights gate and speed formula elided in listing
		_, _, _, _ = endVelFactor, chargeTimer, reuse, onGround
		_, _, _, _ = aiMinTargDist, aiMaxTargDist, aiMaxSelfHealth, chargesOnSpawn
	}

	// L396 use-ability frequency
	useMin := aiSect.numOr("UseAbilityFreqMinTime", 0.3) / fps
	useMax := aiSect.numOr("UseAbilityFreqMaxTime", 0.6) / fps
	useFreq := aiSect.numOr("UseAbilityFrequency", 1)
	_, _, _ = useMin, useMax, useFreq

	// L398-L399 HealthRegenPerSec < 0
	if hr := root.numOr("HealthRegenPerSec", 0); hr < 0 {
		f318 := -hr
		f3e0 := root.numOr("MaxHealth", 0) / f318 / fps
		_ = f3e0
	} else {
		// L401-L407 ??? InvincibleBots == "true" gates (sce.go:94), partly elided
	}

	// L408-L409 respawn ??? UseMinimumRespawnTime gate elided
	_ = root.numOr("MinRespawnDelay", 0)

	// L411 out = append(out, row{...}) ??? row literal fields not fully recovered
	out = append(out, row{})

	// L413 Timelimit / fps * 10, floored, clamped to [5, 3600]
	tl := root.numOr("Timelimit", 60) / fps * 10
	tl = math.Floor(tl) / 10 / fps
	timelimit := clamp(tl, 5, 3600)
	_ = timelimit

	// L414 ??? map key "n" with value from list(BotMaxLives)
	n := int(clamp(0 /* ??? */, 0, 999))
	_ = n

	// L415-L416 EndChallengeAfterKills
	if k := int(root.numOr("EndChallengeAfterKills", 0)); k > 0 {
		if kills == 0 || kills > k {
			kills = k
		}
	}

	// L418-L425 ??? loop over out and ScorePerTime gate; body partly elided
	_ = root.numOr("ScorePerTime", 0) > 0

	// L427
	finish(scen)
	// END convert L337-end
	// ---------------------------------------------------------------------------

// clamp returns max(lo, min(hi, v)), i.e. math.Max(lo, math.Min(hi, v)).
// Asm: archMin(X2=hi, X0=v) then archMax(X1=lo, result).
func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// turnAcc: X0 = x, X1 = t (default 1000 when t <= 0), X2 = w.
// Returns min(2x / (log(1 + 2*x*w/t)/(2w) + x/t), 1e5), or min(t, 1e5) when
// w <= 0 or x <= 0.
// ??? parameter names are guesses; the arithmetic order is from the asm.
func turnAcc(x, t, w float64) float64 {
	if !(t > 0) {
		t = 1000
	}
	if !(w > 0 && x > 0) {
		return math.Min(t, 100000)
	}
	a := x
	c := t
	b := w
	v := math.Log(1+(2*b*a)/c)/(2*b) + a/c
	return math.Min(2*a/v, 100000)
}

// realBots returns the bot names that are NOT replaced by a character-profile
// match, plus a flag that is set when a name was dropped (??? exact meaning).
// Source: convert.go realBots, sf.head = section, sf.by = nested profile maps.
func realBots(sf *sceFile) ([]string, bool) {
	names := list(sf.head["AddedBots"])
	if len(names) == 0 {
		names = list(sf.head["BotCharacters"])
	}
	var out []string
	dropped := false // 0x47(SP) ???
	for _, name := range names {
		if strings.HasSuffix(name, ".bot") { // strings.go:21 "\x2ebot" check
			name = name[:len(name)-4]
		}
		botProf, ok := sf.by["Bot Profile"][name]
		if ok {
			charName := botProf["CharacterProfile"]
			charProf := sf.by["Character Profile"][charName]
			if charProf != nil {
				if r := charProf.numOr("MainBBRadius", 0); r > 0 && r < 3 {
					dropped = true
					continue
				}
			}
		}
		out = append(out, name)
	}
	return out, dropped
}

// finish fills scenario defaults and the derived Desc string.
// Receiver AX = *scenario (Down @0x20, Far @0x28, Desc @0x10, Rows @0x70, Room @0x88).
func finish(s *scenario) {
	s.Down = 60
	s.Far = 500
	var up, down bool // 0x2e(SP), 0x2f(SP)
	for i := 0; i < len(s.Rows); i++ {
		row := &s.Rows[i]
		if row.Vert == 1 && row.Ylo > row.Yhi {
			row.Yhi = row.Ylo + 400
		}
		if s.Room == nil {
			row.Ys = clamp(0, row.Ylo, row.Yhi)
		}
		if row.Vert == 0 || row.Vert == 3 {
			row.Ys = row.Ylo
		}
		s.Down = math.Max(s.Down, row.Rad+row.Tall-row.Ylo)
		s.Far = math.Max(s.Far, row.Spawn)
		for _, p := range row.pats {
			if p.Side == 0 && p.Fb == 0 && p.Dmin == 0 {
				continue
			}
			s.Far = math.Max(s.Far, p.Dmax)
			for _, m := range row.moves {
				if m.Kind != 1 {
					continue
				}
				// ??? 0x80(SP) source not visible in listing (elided)
				h := math.Hypot(math.Max(f80(), 0), m.Speed*m.Dur)
				s.Far = math.Max(s.Far, h)
			}
		}
		// L505 flags for the next row
		newUp := up || row.Vert == 3
		newDown := down || row.Vert == 1 || row.Vert == 2
		up, down = newUp, newDown
	}
	// L507-L519: only when Desc is empty
	if s.Desc == "" {
		s.Desc = "Strafing target"
		if down {
			s.Desc = "Flying target"
		} else if up {
			s.Desc = "Jumping target"
		}
		if len(s.Rows) > 1 {
			s.Desc = strings.TrimSuffix(s.Desc, " target") + fmt.Sprintf(" targets, %d in turn", len(s.Rows))
		}
		s.Desc += "."
	}
}

// f80 stands in for the 0x80(SP) float read in finish (see ??? note above).
func f80() float64 { return 0 } // ???

// length returns the scenario's length suffix for the UI.
func (s *scenario) length() string {
	if s.Why != "" {
		return ""
	}
	if s.Clock {
		return fmt.Sprintf(" \u00b7 take down %d bots", s.Kills)
	}
	if s.Kills > 0 {
		return fmt.Sprintf(" \u00b7 %.0f s or %d bots", s.Time, s.Kills)
	}
	return fmt.Sprintf(" \u00b7 %.0f s", s.Time)
}
