package main

// Chunk C1: main.convert source lines 64-199 (the function's signature and the
// opening of its body). Lines 200-end are written by C2/C3 and continue inside the
// blocks left open at the bottom of this file:
//   - for _, pn := range profileNames      (L153)
//   - for i := 0; i < n; i++              (L189, dodge profile loop)
//   - if len(dw) > i {                    (L199)
//
// Locals declared in this chunk that later lines may use (name type):
//   name        string        head["Name"] (L67)                 ??? unused so far
//   sf          *sceFile      parseSce result (L65)
//   head        sect          sf.head (L66)
//   by          map[string]map[string]sect  sf.by (L77)
//   cp          map[string]sect   by["Character Profile"]
//   dp          map[string]sect   by["Dodge Profile"]
//   bp          map[string]sect   by["Bot Profile"]
//   rot         map[string]sect   by["Bot Rotation Profile"]
//   bots        []string      realBots(sf) (L82)
//   rough       bool          realBots 4th result (L82, DI)
//   pw          []float64     slices.Clone(rm.Push) (L84)
//   helper      bool          0x918, set when helper-bots note added (L90)
//   notes       []string      note list (L69-75 dedupe-append)
//   note        func(string)  closure over notes
//   botKey      string        bot name with .tor / .bot suffix trimmed
//   tor         bool
//   profileNames []string     tor: list(sec["ProfileNames"]); else []string{botKey}
//   rnd         bool          tor: sec["Randomized"] == "true" (0x8b0)
//   pcs         []string      list(head["PlayerCharacters"]) (L110)
//   pname       string        head["PlayerProfile"] (L110)
//   playerSect  sect          cp[pname] (0x4d8)
//   eye         float64       camera Z (0x2d0)
//   capV        float64       0x8f0 (cap candidate, L116-117)
//   spawnZ      float64       0x8f8 spawn Z (L120-122)
//   spX         float64       0x168 spawn X rotated by yaw (L150-152)
//   spH         float64       0x1c0 0.5*MainBBHeight of char profile (L151)
//   mapScale    float64       head.numOr("MapScale",1) (0x170)
//   ts          float64       Timescale, clamped to 1 if <= 0 (0x158)
//   mapName     string        strings.ToLower(head["MapName"])
//   i1, i2      int           strings.Index for "boxer", "aether"
//   shotRate    float64       0x2d8 dps/tbs (0 if tbs <= 0)
//   weapon      sect          wp["Weapon Profile"][wname] (0x508)
//   unk8a8      bool          0x8a8 = 1 at L146 join; meaning unknown ???
//
// Locals declared inside the per-bot loop (L153 onward) that continue later:
//   bs          sect          bp[pn] (0x550)
//   cs          sect          cp[bs["CharacterProfile"]] (0x4b8)
//   spd         float64       cs MaxSpeed (0x120)
//   bbRad       float64       row.Rad   (0x358)
//   bbTall      float64       row.Tall  (0x360)
//   vmax        float64       ts*spd (0x370)                     -> row.Vmax
//   accG        float64       turnAcc(spd,acc,fr)*ts*ts (0x378)  -> row.Acc
//   accAir      float64       max(AirControl*Acceleration,200)*ts*ts (0x380) -> row.AccAir
//   grav        float64       980*Gravity*ts*ts (0x3c0)         -> row.Grav
//   jv          float64       JumpVelocity*ts (0x3c8)           -> row.Jv
//   dpn         []string      list(bs["DodgeProfileNames"]) (0x4e8)
//   dw          []string      strings.Split(bs["DodgeProfileWeights"], ";") (0x340)
//   dmin, dmax  float64       DodgeProfileMin/MaxChangeTime (0x2e0 / 0x2e8)
//   n           int           dodge profile count (0x290)
//   ds          sect          dp[dpn[i]] (0x520)
//   p           pat           pattern being built (0x1d0, weight=1, Left=lsm, Side=1)
//   i           int           dodge loop index (0x2b8)

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// convert ??? signature: AX/BX = src (string, passed to parseSce), CX = rm (*room).
// Early returns in this range return a single string (the reason / message), so the
// result is written as one string. Whether a *scenario is an argument or is built
// elsewhere is not visible in lines 64-199 ???.
func convert(src string, rm *room) string {
	sf := parseSce(src) // L65
	head := sf.head     // L66
	name := head["Name"] // L67
	_ = name

	by := sf.by                       // L77
	cp := by["Character Profile"]     // L77
	dp := by["Dodge Profile"]         // L77
	bp := by["Bot Profile"]           // L77
	rot := by["Bot Rotation Profile"] // L77

	if len(bp) == 0 { // L78
		return "No bots found in this file." // L79
	}

	bots, rough := realBots(sf) // L82 (rough = DI bool)

	var pw []float64 // L83-L88
	if rm != nil && rm.Push != nil { // L83-L84
		pw = slices.Clone(rm.Push) // L84 (slices.go:362 growslice+memmove)
		// L85-L86 loop (asm 0x1402d0a25..0x1402d0b03): scales odd-indexed
		// elements of pw by a running factor that is computed in elided asm.
		// ??? exact factor expression not visible in this chunk.
		for i := 1; i < len(pw); i += 2 {
			_ = i // ??? pw[i] *= factor
		}
	}
	_ = pw

	var notes []string // L69-L75 dedupe-append helper, inlined everywhere below
	note := func(s string) {
		for _, x := range notes {
			if x == s {
				return
			}
		}
		notes = append(notes, s)
	}

	helper := false // 0x918
	if rough && (rm == nil || rm.Push == nil || rm.Left > 0) { // L89-L90
		helper = true
		note("Helper bots that push the target around are left out.") // L69
	}
	_ = helper

	if len(bots) == 0 { // L93-L94
		return "No bots found in this file." // L94
	}
	if len(bots) > 1 { // L97-L98
		return fmt.Sprintf("Has %d targets at once. Only one-target tracking works so far.", len(bots)) // L98
	}

	bot0 := bots[0] // L103
	tor := strings.HasSuffix(bot0, ".tor") // L103 (inlined HasSuffix)

	var botKey string
	var profileNames []string
	var rnd bool
	if tor { // L104
		botKey = strings.TrimSuffix(bot0, ".tor") // L104
		sec := rot[botKey]                         // L104 (0x4c8)
		profileNames = list(sec["ProfileNames"])   // L105
		rnd = sec["Randomized"] == "true"          // L94/L106 (0x8b0)
	} else {
		botKey = bot0 // L108
		if strings.HasSuffix(botKey, ".bot") { // L108 (inlined)
			botKey = strings.TrimSuffix(botKey, ".bot")
		}
		profileNames = []string{botKey} // L108
	}
	_ = rnd

	pcs := list(head["PlayerCharacters"]) // L110
	_ = pcs                               // ??? used by elided L296-L299 / later lines
	pname := head["PlayerProfile"]        // L110 ??? (elided fallback)
	playerSect := cp[pname]               // L110 (0x4d8)

	playerTall := playerSect.numOr("MainBBHeight", 0)        // L305 (0x140)
	eye := playerSect.axis("CameraOffset", "Z") + 0.5*playerTall // L311-L319 (0x2d0)
	if playerSect == nil {                                  // L112-L113
		eye = 240 // L112 MOVSD 0xf5aa3 = 240
	}

	// L116-L117: capV candidate (0x8f0). The factor multiplied into X0 on L116
	// is computed in elided asm (0x1402ca85f..0x1402ca896) ???.
	var vc float64 // ??? elided factor
	spd0 := playerSect.numOr("MaxSpeed", 0) // L115-L116 (0x138)
	vc *= spd0
	var capV float64
	if !(2500 < vc) { // L116 UCOMISD: JB skips when 2500 < vc
		capV = vc // L117 (0x8f0)
	}
	_ = capV

	var spawnZ float64 // 0x8f8
	if rm != nil {     // L119 (JE skip when rm == nil)
		spawnZ = playerSect.axis("SpawnOffsetMin", "Z") + eye // L120-L121 (0x8f8)
		if rm.Drop < 99999 {                                  // L121 (JBE skip when 99999 <= Drop)
			g := playerSect.numOr("Gravity", 0) // L121 (0x7 = len "Gravity")
			var c bool
			if g > 0 {
				c = true // L122 path via R8=1
			} else {
				c = -rm.Drop > playerSect.axis("SpawnOffsetMin", "Z") // L121 SETA
			}
			if c {
				spawnZ = eye - rm.Drop // L122 (0x8f8)
			}
		}
	}

	// L125: weapon profile lookup
	wl := list(playerSect["WeaponProfileNames"]) // L125
	var wname string                              // ??? wl[0] when list non-empty, else ""
	if len(wl) > 0 {
		wname = wl[0]
	}
	weapon := by["Weapon Profile"][wname] // L125 (0x508)

	// L126-L127
	if weapon["Category"] == "SemiAuto" { // L126 (8-byte compare)
		return "Made for clicking, not tracking." // L127
	}
	// L131: tbs check (only when Category non-empty)
	if weapon["Category"] != "" && weapon.numOr("TimeBetweenShots", 0) >= 0.3 { // L126-L127
		return "Made for clicking, not tracking." // L127
	}

	// L131-L132: shot rate = DamagePerShot / TimeBetweenShots, or 0 if tbs <= 0
	var shotRate float64 // 0x2d8
	if tbs := weapon.numOr("TimeBetweenShots", 0); tbs > 0 { // L131
		dps := weapon.numOr("DamagePerShot", 0)              // L131 (0x130)
		shotRate = dps / weapon.numOr("TimeBetweenShots", 0) // L132
	}

	// L134-L136: Timescale, default 1 if not > 0
	ts := head.numOr("Timescale", 1) // L134 (0x158 after L136)
	if !(ts > 0) {                   // L135
		ts = 1 // L136
	}

	mapScale := head.numOr("MapScale", 1) // L138 (0x170)

	mapName := strings.ToLower(head["MapName"]) // L139
	i1 := strings.Index(mapName, "boxer")        // L140 (0x88)
	i2 := strings.Index(mapName, "aether")       // L140 (0x80)

	// L141-L146
	if rm != nil { // L141 (rm != nil path does not test i1/i2)
		if !rm.Plain { // L143 (CMPB Plain)
			note("The map is simplified to a plain room.") // L144
		}
	} else if i1 < 0 && i2 < 0 { // L141-L142 (rm == nil, neither name found)
		note("The map can't be read: the target circles around you instead of being held in by walls.") // L142
	}
	unk8a8 := true // L146 MOVQ $1, 0x8a8(SP) ??? meaning unknown
	_ = unk8a8
	_ = mapScale
	_ = shotRate

	// L148-L152: spawn offset of the character profile (only when bot profile and room exist)
	var spX, spH float64 // X0 -> 0x168, X1 -> 0x1c0
	if bsect := bp[botKey]; bsect != nil && rm != nil { // L148-L149
		chName := bsect["CharacterProfile"] // L149
		ps := cp[chName]                    // L149 (0x540)
		sx := ps.axis("SpawnOffsetMin", "X") // L150 (0x318)
		sy := ps.axis("SpawnOffsetMin", "Y") // L150 (0x310)
		// sin.go:122 math.cos(rm.Yaw) and sin.go:189 math.sin(rm.Yaw)
		spX = math.Cos(rm.Yaw)*sx + math.Sin(rm.Yaw)*sy // L150 (0x168)
		spH = 0.5 * ps.numOr("MainBBHeight", 0)          // L151 (0x1c0)
	}
	_ = spX
	_ = spH

	// L153-L199: per-bot loop. Blocks left open on purpose; C2/C3 continue at L200.
	for _, pn := range profileNames { // L153
		bs := bp[pn]                     // L154 (0x550)
		cs := cp[bs["CharacterProfile"]] // L155 (0x4b8)
		if bs == nil || cs == nil {      // L156
			return "The file is missing one of its bots." // L157
		}

		spd := cs.numOr("MaxSpeed", 0)                 // L160 (0x120)
		if bs["NoDodging"] == "true" || spd <= 0 {     // L161 (JNE / JAE)
			return "The target doesn't move by itself." // L162
		}

		// Bot bounding box (MainBBRadius / MainBBHeight of the character profile)
		rad := cs.numOr("MainBBRadius", 0)          // L165 (0x118)
		half := 0.5 * cs.numOr("MainBBHeight", 0)   // L165-L166 (0x140 scale 0.5, X1)
		if rad <= 0 {                               // L166 (JAE: 0 >= rad)
			return "The target has no size." // L167
		}
		h := rad            // L170-L171 (X3 = rad)
		if half > 0 {       // L170 (JB: 0 < half)
			h = half        // L171 (X3 = half) 0x2c8
		}
		d := h - rad                // L173 (X3 = h - rad)
		ratio := math.Abs(d) / rad  // L173-L174 (X1 = |d| / rad) 0x318
		ov := math.Max(d, 0)        // L173 dim.go:42 archMax(d, 0)
		bbRad, bbTall := rad, ov    // L173 -> 0x358 (Rad), 0x360 (Tall)
		if !(0.5 < ratio) {         // L174 (JB skip when 0.5 < ratio)
			bbRad = (h + rad) * 0.5 // L175 (0x358)
			bbTall = 0              // L175 (0x360)
		}

		vmax := ts * spd // L177 (0x370) -> row.Vmax

		acc := cs.numOr("Acceleration", 0) // L178 (0x110)
		fr := cs.numOr("Friction", 0)      // L178 (X0 -> X2)
		accG := turnAcc(spd, acc, fr) * ts * ts // L178 (0x378) -> row.Acc

		ac := cs.numOr("AirControl", 1)                  // L179 (X0 default 1)
		accAir := math.Max(ac*acc, 200) * ts * ts        // L179 (0x380) -> row.AccAir; 200 = 0x4069000000000000
		grav := 980 * cs.numOr("Gravity", 3) * ts * ts   // L180 (0x3c0) -> row.Grav; default 3
		jv := cs.numOr("JumpVelocity", 800) * ts         // L181 (0x3c8) -> row.Jv; default 800

		dpn := list(bs["DodgeProfileNames"])            // L183 (0x4e8)
		dw := strings.Split(bs["DodgeProfileWeights"], ";") // L183 (0x340 / 0x58)
		dmin := bs.numOr("DodgeProfileMinChangeTime", 1) // L184 (0x2e0)
		dmax := bs.numOr("DodgeProfileMaxChangeTime", 5) // L184 (0x2e8)
		n := len(dpn)                                    // L185 (0x290)
		if bs["RandomizeDodgeProfiles"] == "false" && n > 1 && !(dmin < 30) { // L185-L186
			n = 1 // L186 (0x290)
		}
		_ = dmax
		_ = accG
		_ = accAir
		_ = grav
		_ = jv
		_ = bbRad
		_ = bbTall
		_ = vmax
		_ = dw

		for i := 0; i < n; i++ { // L189
			ds := dp[dpn[i]] // L190 (0x520)
			if ds == nil {   // L191
				continue // L192
			}
			if wl := ds["WaypointLogic"]; wl != "" && wl != "Ignore" { // L194-L195
				return "The target follows a path through the map." // L196
			}
			lsm := ds.numOr("LeftStrafeTimeMult", 1) // L198 (0x1e8)
			p := pat{weight: 1, Left: lsm, Side: 1}  // L198 (0x1d0 zeroed, weight=1.0, Side=1.0)
			_ = p
			if len(dw) > i { // L199 (JLE skip when len(dw) <= i)
				// ??? L200+ : C2/C3 continue here
