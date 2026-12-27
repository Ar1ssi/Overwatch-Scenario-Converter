package main

import (
	"io"
	"os"
)

// Chunk M1b: main.go functions refresh, safeConvert (+func1), readSce, (*app).add,
// (*app).tooBig, (*app).problem, (*app).make, (*app).state.
//
// Globals used (declared by integrator):
//   g_1407afe50 -> write-barrier flag (runtime.writeBarrier), ignored
//   g_1407af9a0 -> runtime.zerobase (used as non-nil empty slice pointer), replaced by []string{} / []found{}
//   g_140767df0 -> choices (map[string][]string), package var holding the choice lists shown in the UI
//
// Functions outside this chunk (inferred signatures):
//   bare(s string) string                       // tape.go:74
//   clean(s string, q byte) string              // build.go:188 (q = '"')
//   convert(text string, room *room) scenario   // convert.go:64
//   describe(sc *scenario) (int, bool, string)  // main.go:79
//   toText(data []byte) string                  // sce.go:18
//   stripMap(text string) string                // sce.go:30
//   tapes(path string) string                   // tape.go:14
//   findRoom(text string) *room                 // room.go:404
//   builtIn() []scenario                        // build.go:22
//   build(list []scenario, baseOff [8]bool, set settings) float64 // build.go:204
//   (*app).make is also used by tooBig and state.

// refresh re-runs conversion for every item whose File equals file and whose
// bare text matches text, updating Text, Room, Match, Hero and Info.
func (a *app) refresh(file string, text string, room *room) {
	if room == nil { // L264
		return
	}
	a.Lock() // L267
	defer a.Unlock() // L268 (deferwrap1: sync.Mutex.Unlock)
	for i := range a.Items { // L269
		it := &a.Items[i] // L270
		if it.File != file {
			continue
		}
		// L270-271: re-process only when the room is missing, is an old
		// format (V < 4) or the text changed.
		if !(it.Room == nil || it.Room.V < 4 || it.Text != text) {
			continue
		}
		if bare(it.Text) != bare(text) { // L270
			continue
		}
		it.Text = text // L271
		it.Room = room // L271
		sc := safeConvert(text, room) // L272
		it.Match, it.Hero, it.Info = describe(&sc) // L273
		a.stale = true // L274
	}
}

// safeConvert calls convert and recovers from any panic, yielding a zero scenario.
func safeConvert(text string, room *room) (sc scenario) { // L280
	defer func() { // L281 (safeConvert.func1)
		if recover() != nil { // L282
			sc = scenario{} // L283
		}
	}()
	return convert(text, room) // L286
}

// readSce reads a .sce file and returns the converted text, the room and any error.
func readSce(path string) (string, *room, error) { // L290
	f, err := os.Open(path) // L290 (file.go:390 inlined os.Open)
	if err != nil { // L292
		return "", nil, err // L293
	}
	defer f.Close() // L295 (deferwrap1: os.(*file).close)
	data, err := io.ReadAll(io.LimitReader(f, 0x2000000)) // L296 (io.go:461, 32 MiB limit)
	text := toText(data) // L297
	return stripMap(text) + tapes(path), findRoom(text), err // L298
}

// add appends a new item built from file/text and returns a user-facing message
// (empty on success).
func (a *app) add(file string, text string, room *room) string { // L301
	sc := safeConvert(text, room) // L302
	if sc.Why != "" { // L303
		return sc.Why // L304
	}
	if len(a.Items) >= 1000 { // L306
		return "Your list is full. Remove a scenario first." // L307
	}
	name := clean(file, '"') // L309
	match, hero, info := describe(&sc) // L310
	a.Items = append(a.Items, item{ // L311
		Name:  name,
		File:  file,
		Text:  text,
		Match: match,
		Hero:  hero,
		Info:  info,
		Room:  room,
	})
	if a.tooBig() { // L312
		a.Items[len(a.Items)-1].Off = true // L313
		return "Added, but not ticked: the code is full. Untick another scenario first." // L314
	}
	return "" // L316
}

// tooBig reports whether the ticked items no longer fit: either the estimated
// fill (make) exceeds 0.97 or more than 90 unticked items exist.
func (a *app) tooBig() bool { // L319
	n := 0 // L321
	for _, it := range a.Items {
		if !it.Off {
			n++
		}
	}
	full := a.make(a.Items) // L326
	if full > 0.97 { // L327
		return true
	}
	return n > 90 // L327
}

// problem returns a user-facing message describing why the current selection
// cannot be built, or "" when it is fine.
func (a *app) problem() string { // L331
	n := 0 // L333
	for _, b := range a.BaseOff {
		if !b {
			n++
		}
	}
	for _, it := range a.Items { // L338
		if !it.Off {
			n++
		}
	}
	if n == 0 { // L343
		return "Tick at least one scenario first." // L344
	}
	if a.tooBig() { // L346
		return "Too many scenarios for one code. Untick some first." // L347
	}
	return "" // L349
}

// make builds the workshop code from the unticked items and returns the fill
// fraction reported by build.
func (a *app) make(items []item) float64 { // L352
	var list []scenario // nil slice (DX/SI/DI zero)
	for _, it := range items { // L354
		if it.Off { // L355
			continue
		}
		sc := safeConvert(it.Text, it.Room) // L358
		if sc.Why != "" { // L359
			continue
		}
		sc.Name = it.Name // L362
		list = append(list, sc) // L363
	}
	return build(list, a.BaseOff, a.Set) // L365
}

// state returns the JSON-ready object read by the web UI (ui_754fa0.html).
func (a *app) state() map[string]any { // L368
	items := make([]item, len(a.Items)) // L369
	for i, it := range a.Items { // L370
		items[i] = it // L372
	}
	full := a.make(a.Items) // L374

	var base []string = []string{} // L376 (zerobase: non-nil empty slice)
	for _, s := range builtIn() { // L376
		base = append(base, s.Name) // L377
	}

	fs := a.found // L379
	if fs == nil { // L380
		fs = []found{}
	}

	m := make(map[string]any, 12) // L383
	m["items"] = items
	m["found"] = fs
	m["scanned"] = a.scanned
	m["full"] = full
	m["folders"] = a.Folders
	m["game"] = a.Game
	m["guess"] = a.guess
	m["base"] = base
	m["baseOff"] = a.BaseOff
	m["set"] = a.Set
	m["standard"] = settings{ // settings.go:34 (static composite literal)
		Time:      4,
		Size:      2,
		Speed:     2,
		Sound:     true,
		Bot:       0,
		Air:       0,
		Outline:   true,
		Move:      false,
		Quick:     true,
		Roof:      true,
		TextScale: 1.2,
		Debug:     false,
	}
	m["choices"] = choices // g_140767df0
	return m // L380
}
