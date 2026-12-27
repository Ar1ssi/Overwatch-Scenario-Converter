package main

// Chunk M1a: main.describe, (*app).load, (*app).upgrade, (*app).save,
// detectGame, isDir, gameFolder, scenarioFolders, (*app).scan and its
// closures (scan.func1 WalkDir callback, scan.func2 per-file goroutine,
// scan.func2.1 / func2.deferwrap1 defer helpers, scan.func3 dedupe
// predicate, scan.func4 sort comparator).
//
// Persistent state file: <a.dir>\scenarios.json  (literal "scenarios.json",
// 14 bytes, at 0x140359dd3). Temp file: <that>.tmp, corrupt copy: <that>.broken.
// Default settings literal (72 bytes at rdata 0x1403c8548) decoded below.
//
// Layout notes (app): Mutex@0, saved@8 {Version@8, Game@16, BaseOff@32,
// Items@40, Folders@64, Set@88}, found@160, scanned@184, stale@185,
// dir@192, guess@208.
// Layout notes (item, 0x60 bytes): Name@0, File@16, Text@32, Match@48,
// Hero@56, Info@64, Room@80, Off@88.
// Layout notes (found, 0x70 bytes): ID@0, Name@16, Folder@32, Match@48,
// Hero@56, Kind@64, Info@80, sum@96.

import (
	"crypto/sha256"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
)

// g_140761840: json v2 option value passed (variadic) to Marshal/Unmarshal.
// g_140767de8: *regexp.Regexp matching "path" entries in libraryfolders.vdf.
// g_1407afe50: GC write-barrier flag (ignored).
var (
	g_140761840 jsonv2.Options // ??? exact options value unknown
	g_140767de8 *regexp.Regexp // ??? libraryfolders.vdf path regexp
)

// file is inlined at every call site as filepath.Join(a.dir, "scenarios.json").
func (a *app) file() string {
	return filepath.Join(a.dir, "scenarios.json")
}

// describe: receiver layout does not match the scenario field names
// (only offsets were recovered). Returns (kind code, flag, text, raw).
// ??? field names; offsets given in comments.
func describe(s *scenario) (kind int, hero bool, text string, raw string) {
	// ??? s.Desc=+0x10/+0x18 (prefix source), s.L=+0xa0 []string,
	// ??? s.S=+0xc0/+0xc8 string, s.K=+0x48 len, s.B=+0xb8 bool, s.L2=+0xa8 len
	var str string
	if len(s.S) == 0 { // L7-L9: 0xc8 == 0 -> join list
		str = strings.Join(s.L, " ") // L82
	} else {
		str = s.S
	}
	// L22-L36: kind selection
	switch {
	case len(s.S) != 0:
		kind = 0
	case s.B:
		kind = 1
	case len(s.L) != 0:
		kind = 2
	default:
		kind = 3
	}
	hero = len(s.K) > 0 && len(s.S) == 0 // L36-L41
	// L42-L58: prefix = Desc with one trailing '.' removed, then + s.length()
	prefix := s.Desc // L46-L50
	if len(prefix) > 0 && prefix[len(prefix)-1] == '.' { // strings.go:21, L53-L55
		prefix = prefix[:len(prefix)-1]
	}
	text = prefix + s.length() // L58 concatstring2
	raw = str
	return // L84
}

// load reads <dir>\scenarios.json into a.saved.
func (a *app) load() { // L89
	b, err := os.ReadFile(a.file()) // L90
	if err != nil {
		// L100: no file yet -> saved{Version: 2, Set: defaults}
		a.saved = saved{Version: 2, Set: settingsDefaults()}
		return // L101
	}
	a.Set = settingsDefaults() // L91
	if err := jsonv2.Unmarshal(b, &a.saved, g_140761840); err != nil { // L92
		p := a.file()                  // L93
		os.Rename(p, p+".broken")      // L93 (.broken = 7 bytes)
		a.saved = saved{Set: settingsDefaults()} // L94
	}
	a.upgrade()            // L96
	a.Set = a.Set.valid()  // L97
}

// settingsDefaults returns the 72-byte default settings literal stored in
// rdata at 0x1403c8548:
// Time=4 Size=2 Speed=2 Sound=true Bot=0 Air=0 Outline=true Move=false
// Quick=true Roof=true TextScale=1.2 Debug=false.
func settingsDefaults() settings {
	return settings{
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
}

// upgrade migrates old saves to Version 2.
func (a *app) upgrade() { // L104
	if a.Version >= 2 { // L105-L106
		return
	}
	a.Version = 2          // L108
	if a.Set.Time == 0 {   // L109-L110
		a.Set.Time = 4
	}
	a.Set.Quick = true     // L112 (byte at Set+50)
	// L113-L120: for each builtIn entry k, mark matching items Off.
	for _, k := range builtIn() { // ??? builtIn element type (0x40 bytes, first string = key)
		for i := range a.Items { // L114-L116
			if a.Items[i].File == k.File { // ??? key field
				a.Items[i].Off = true // L116
			}
		}
	}
}

// save writes a.saved to <dir>\scenarios.json via a .tmp file and rename.
func (a *app) save() error { // L122
	os.MkdirAll(a.dir, 0755) // L123
	b, err := jsonv2.Marshal(a.saved, g_140761840) // L124-L125
	if err != nil {
		return err // L126
	}
	p := a.file()          // L128
	tmp := p + ".tmp"      // L128 (.tmp = 4 bytes)
	if err := os.WriteFile(tmp, b, 0644); err != nil { // L129 (0x1a4)
		return err // L130
	}
	return os.Rename(tmp, p) // L132
}

// detectGame looks for the FPSAimTrainer install among library roots.
func detectGame(libs []string) string { // L138
	seen := map[string]bool{} // L139
	for _, lib := range libs { // L140
		if lib == "" { // L141
			continue
		}
		seen[filepath.Clean(lib)] = true // L144
		// L145: libraryfolders.vdf (18 bytes) under steamapps
		data, err := os.ReadFile(filepath.Join(lib, "steamapps", "libraryfolders.vdf"))
		if err == nil { // L145-L146
			text := string(data)                                   // L146
			for _, m := range g_140767de8.FindAllStringSubmatch(text, -1) { // L146
				if len(m) > 1 { // L147
					seen[filepath.Clean(strings.Replace(m[1], "\\\\", "\\", -1))] = true // L147
				}
			}
		}
	}
	for k := range seen { // L151
		folder := filepath.Join(k, "steamapps", "common", "FPSAimTrainer") // L152
		if isDir(folder) { // L152
			return folder // L153
		}
	}
	return "" // L156
}

// isDir reports whether p exists and is a directory.
func isDir(p string) bool { // L161
	fi, err := os.Stat(p) // L161
	if err != nil {
		return false
	}
	return fi.IsDir()
}

// gameFolder normalises a user-supplied path and locates the FPSAimTrainer folder.
func gameFolder(p string) string { // L164
	p = filepath.Clean(strings.Trim(strings.TrimSpace(p), "\"")) // L165
	if !(filepath.IsAbs(p) && isDir(p)) { // L166
		return "" // L167
	}
	// L170-L174: walk up from p; remember the outermost dir named FPSAimTrainer.
	var found string
	d := p
	for {
		parent := filepath.Dir(d)
		if strings.EqualFold(filepath.Base(d), "FPSAimTrainer") { // L171
			found = d // L174
		}
		if parent == d { // L171 (path.go:471 loop)
			break
		}
		d = parent
	}
	if found != "" { // L178
		return found
	}
	// L181-L183: try common relative locations below p.
	rels := []string{
		"FPSAimTrainer",                                              // ???
		filepath.Join("common", "FPSAimTrainer"),                     // ???
		filepath.Join("steamapps", "common", "FPSAimTrainer"),        // ???
	}
	for _, rel := range rels {
		q := filepath.Join(p, rel) // L182
		if isDir(q) {              // L182
			return q // L183
		}
	}
	return "" // L186
}

// scenarioFolders returns the directories that may contain .sce files for a game folder.
func scenarioFolders(game string) []string { // L190
	if game == "" { // L191
		return nil // L192
	}
	sc := filepath.Join(game, "FPSAimTrainer", "Saved", "SaveGames", "Scenarios") // L194 ("Scenarios" len 9)
	base := game
	if isDir(sc) { // L195
		base = sc // L198 (CMOV)
	}
	up := filepath.Dir(filepath.Dir(game))                     // L198
	wk := filepath.Join(up, "workshop", "content", "824270")   // L198
	var out []string
	for _, c := range []string{base, wk} { // L199
		if isDir(c) { // L199
			out = append(out, c) // L200
		}
	}
	return out // L203
}

// scan enumerates .sce files under the game's scenario folders, reads and
// describes each one concurrently, then sorts and dedupes the results.
func (a *app) scan() { // L206
	a.Lock()                                                // L207
	a.Folders = append(a.Folders, scenarioFolders(a.Game)...) // L208
	folders := a.Folders                                    // L208 (locals reused below)
	a.Unlock()                                              // L209

	var files []string // L210
	// L211: seen map used by func1
	seen := map[string]bool{}
	for _, folder := range folders { // L212
		// L213: WalkDir callback (scan.func1)
		filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
			// scan.func1 body, closure over seen and &files
			if err == nil && !d.IsDir() { // L214 (CL = !IsDir when err==nil)
				if strings.EqualFold(filepath.Ext(path), ".sce") { // L214
					if !seen[strings.ToLower(path)] { // L214
						seen[strings.ToLower(path)] = true // L215
						files = append(files, path)        // L216
					}
				}
			}
			return nil // L218
		})
	}

	res := make([]found, len(files)) // L221

	var wg sync.WaitGroup // L222
	done := make(chan bool, 8) // L223
	for i, file := range files { // L224
		wg.Add(1) // L225
		// L226: scan.func2 goroutine
		go func(i int, path string) {
			defer wg.Done()         // L227 (deferwrap1: wg.Add(-1))
			done <- true            // L228
			defer func() { <-done }() // L229 (func2.1)

			stem := filepath.Base(path) // L230 ??? (Ext/Dir helpers inlined)
			dir := filepath.Dir(path)   // L230 ???
			sc, text, bad := readSce(path, dir, stem) // L231 ??? signature
			_ = sc
			msg := ""
			if bad != nil { // L231
				msg = "Can't read this file." // L232 (21 bytes)
			}
			a.refresh(stem, dir, text, msg) // L235 ??? (*app).refresh args
			match, hero, kind, info := describe(sc) // L236 ??? sc is *scenario
			sum := sha256.Sum256([]byte(text))      // L237
			hash := string(sum[:])                  // L238
			res[i] = found{                         // L240 ??? field mapping
				ID:     path,
				Name:   stem,
				Folder: dir,
				Match:  match,
				Hero:   hero,
				Kind:   kind,
				Info:   info,
				sum:    hash,
			}
		}(i, file) // L226/L213 arg order ??? (file = files[i])
	}
	wg.Wait() // L243

	// L245-L246: dedupe by Name + "\n" + sum
	dup := map[string]bool{} // L245
	res = slices.DeleteFunc(res, func(f found) bool { // L246 (scan.func3)
		key := f.Name + "\n" + f.sum // L247
		seenBefore := dup[key]       // L248
		dup[key] = true              // L249
		return seenBefore            // L250
	})

	sort.Slice(res, func(i, j int) bool { // L252 (scan.func4)
		return strings.ToLower(res[i].Name) < strings.ToLower(res[j].Name) // L252
	})

	a.Lock()                 // L254
	a.found = res            // L254
	a.scanned = true         // L254
	if a.stale {             // L255
		a.stale = false      // L256
		a.save()             // L257
	}
	a.Unlock()               // L259
}
