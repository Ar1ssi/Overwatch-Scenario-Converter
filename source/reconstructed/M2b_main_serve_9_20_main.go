// Chunk M2b: main.main and the web-UI route closures main.(*app).serve.func9..func20
// (plus main.main.gowrap1 / gowrap2 and the (*app).serve.funcN.gowrapM / deferwrap
// helpers, which are folded into the parent bodies as go/defer statements).
//
// Closure context notes (DX captures, from the asm):
//   func9  : a = 8(DX)                      -> captured a *app, arg r req (on stack)
//   func10 : f = 8(DX), a = 0x10(DX)        -> f func(int) bool
//   func11 : f = 8(DX), a = 0x10(DX)
//   func12 : f = 8(DX), a = 0x10(DX)
//   func13 : a = 8(DX), f = 0x10(DX)
//   func14 : a = 8(DX)
//   func15 : a = 8(DX)
//   func16 : a = 8(DX)                      -> HTTP handler (w http.ResponseWriter, r *http.Request)
//   func17 : a = 8(DX)
//   func18 : a = 8(DX)
//   func19 : a = 8(DX)
//   func20 : mux = 8(DX)                    -> HTTP handler (w, r), localhost guard then mux.ServeHTTP
// Captured variables are turned into leading parameters of serve_funcN.
// The original closures received their request arguments on the stack because
// `req` (96 bytes) does not fit in registers; here they are ordinary parameters.
//
// Field offsets used by the asm (type layout in types.go):
//   app: saved @8 (Version@8, Game@16, BaseOff@32, Items@40, Folders@64, Set@88),
//        found@160, scanned@184, stale@185, dir@192, guess@208, picking@224,
//        live@228, lastOff@232.
//   item: Name@0, File@16, Text@32, Match@48, Hero@56, Info@64, Room@80, Off@88 (size 96).
//   req : ID, Name@16, Text@32, Folder@48, Index@64, To@72, On@80, Base@81, Set@88 (size 96).

package main

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// main.main (L601-L637)
func main() {
	// L602: if len(os.Args) > 2 && os.Args[1] == "--make" { cli(os.Args[2:]); return }
	if len(os.Args) > 2 && os.Args[1] == "--make" {
		cli(os.Args[2:]) // L603
		return           // L604
	}

	// L606: dir, err := os.UserConfigDir()
	base, err := os.UserConfigDir()
	if err != nil { // L610 (CMOVNE: fallback to "." — confirmed by rodata string)
		base = "." // ???
	}
	// L610: a := &app{dir: filepath.Join(base, "hundreds aim trainer")}
	a := &app{dir: filepath.Join(base, "hundreds aim trainer")} // L610 (path.go:131)
	a.load()                                                    // L611
	a.guess = detectGame(steamPaths())                          // L612
	if a.Game != "" && !isDir(a.Game) {                         // L613
		a.Game = "" // L614
	}

	// L616: ln, err := net.Listen("tcp", "127.0.0.1:0")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { // L617
		// L618: showError("The app couldn't start: " + err.Error()); return
		showError("The app couldn't start: " + err.Error())
		return
	}

	// L621-L623: var tok [12]byte; rand.Read(tok[:]); tok := hex.EncodeToString(tok[:])
	var tok [12]byte
	rand.Read(tok[:])
	token := hex.EncodeToString(tok[:]) // L624 (hex.go inlined)

	// L624: url := "http://" + ln.Addr().String() + "/" + token + "/"
	url := "http://" + ln.Addr().String() + "/" + token + "/"

	// L625-L628
	if p := os.Getenv("IMPORTER_URL_FILE"); p != "" { // L625
		os.WriteFile(p, []byte(url), 0600) // L626 (0x180 = 0600)
	} else {
		openWindow(url) // L628
	}

	go a.scan() // L630 (main.main.gowrap1)

	h := a.serve(token) // L631

	// L631 (main.main.gowrap2): go (&http.Server{Handler: h}).Serve(ln)
	go func(ln net.Listener, h http.Handler) {
		srv := &http.Server{Handler: h}
		srv.Serve(ln)
	}(ln, h)

	t0 := time.Now() // L632
	for {            // L634-L636
		time.Sleep(1000000000) // L634 (1s)
		if a.live.Load() != 0 {
			continue
		}
		if lo := a.lastOff.Load(); lo > 0 {
			// ??? constant/units of the idle test not fully certain; asm computes
			// (now - lo) > 4 with now taken as time.Now().Unix().
			if time.Now().Unix()-lo > 4 {
				break
			}
			continue
		}
		if time.Since(t0) > 30*time.Minute { // 0x1bf08eb000 ns = 30min
			break
		}
	}
	// L637: return
}

// main.(*app).serve.func9 (L480-L484)
// settings handler: a.Set = r.Set.valid() if r.Set != nil.
func serve_func9(a *app, r req) string {
	if r.Set == nil { // L481
		return ""
	}
	// L482: *a.Set = (*r.Set).valid()  (settings.valid is by-value; result copied to a.Set)
	a.Set = r.Set.valid()
	return ""
}

// main.(*app).serve.func10 (L486-L490)
// remove item r.Index from a.Items if f(r.Index).
func serve_func10(f func(int) bool, a *app, r req) string {
	if !f(r.Index) { // L487
		return ""
	}
	// L488: a.Items = append(a.Items[:r.Index], a.Items[r.Index+1:]...)
	a.Items = append(a.Items[:r.Index], a.Items[r.Index+1:]...)
	return ""
}

// main.(*app).serve.func11 (L492-L498)
// move item r.Index to position r.To, if f(r.Index) && f(r.To).
func serve_func11(f func(int) bool, a *app, r req) string {
	if f(r.Index) && f(r.To) { // L493
		it := a.Items[r.Index] // L494 (copy of 96-byte item)
		// L495: remove r.Index
		a.Items = append(a.Items[:r.Index], a.Items[r.Index+1:]...)
		// L496: insert it at r.To
		a.Items = append(a.Items[:r.To], append([]item{it}, a.Items[r.To:]...)...)
	}
	return "" // L498
}

// main.(*app).serve.func12 (L500-L504)
// rename item r.Index to clean(r.Name, '"') if f(r.Index) and the cleaned name is non-empty.
func serve_func12(f func(int) bool, a *app, r req) string {
	name := clean(r.Name, '"') // L501 (0x22 = '"')
	if f(r.Index) && name != "" {
		a.Items[r.Index].Name = name // L502
	}
	return "" // L504
}

// main.(*app).serve.func13 (L507-L525)
// tick/untick one scenario (r.Base => base/default toggle, else Items[r.Index].Off).
func serve_func13(a *app, f func(int) bool, r req) string {
	if r.Base { // L508
		if r.Index < 8 { // L509 (BaseOff is [8]bool)
			a.BaseOff[r.Index] = !r.On // L510
			if r.On && a.tooBig() {    // L511
				a.BaseOff[r.Index] = true // L512
				return "The code is full. Untick another scenario first." // L513
			}
		}
		return "" // L516
	}
	if !f(r.Index) { // L518
		return "" // L525
	}
	a.Items[r.Index].Off = !r.On // L519
	if r.On && a.tooBig() {      // L520
		a.Items[r.Index].Off = true                              // L521
		return "The code is full. Untick another scenario first." // L522
	}
	return "" // L525
}

// main.(*app).serve.func14 (L528-L548)
// tick/untick all: Base => all BaseOff; else all Items.
func serve_func14(a *app, r req) string {
	if r.Base { // L529
		saved := a.BaseOff // L530 (8-byte copy)
		for i := 0; i < 8; i++ { // L531
			a.BaseOff[i] = !r.On // L532
		}
		if r.On && a.tooBig() { // L534
			a.BaseOff = saved                                                // L535
			return "They don't all fit. Untick some imported scenarios first." // L536
		}
		return "" // L538
	}
	for i := range a.Items { // L540
		old := a.Items[i].Off // L541
		a.Items[i].Off = !r.On // L542
		if r.On && old && a.tooBig() { // L543
			a.Items[i].Off = true                                // L544
			return "They don't all fit, so only the first ones are ticked." // L545
		}
	}
	return "" // L548
}

// main.(*app).serve.func15 (L550-L558)
// choose game folder r.Folder; start a rescan.
func serve_func15(a *app, r req) string {
	g := gameFolder(r.Folder) // L551
	if g == "" {              // L552
		return "That isn't the FPSAimTrainer folder. It's usually in Steam, then steamapps, then common." // L553
	}
	a.Game = g          // L555
	a.scanned = false   // L556
	go a.scan()         // L557 (gowrap1)
	return ""           // L558
}

// main.(*app).serve.func16 (L561-L569)
// browse: native folder picker (only one at a time, guarded by picking), returns JSON map.
func serve_func16(a *app, w http.ResponseWriter, r *http.Request) {
	m := map[string]string{} // L562
	if a.picking.CompareAndSwap(false, true) { // L563
		defer a.picking.Store(false) // L564
		// L565: m["picked"] = pickFolder("Choose your FPSAimTrainer folder", cmp.Or(a.Game, a.guess))
		m["picked"] = pickFolder("Choose your FPSAimTrainer folder", cmp.Or(a.Game, a.guess))
	}
	w.Header().Set("Content-Type", "application/json") // L567/header.go:22
	json.NewEncoder(w).Encode(m)                        // L568 (v2 stream encoder)
	// L569
}

// main.(*app).serve.func17 (L570-L578)
// add folder r.Folder to a.Folders.
func serve_func17(a *app, r req) string {
	dir := strings.Trim(strings.TrimSpace(r.Folder), "\"") // L571
	dir = filepath.Clean(dir)                              // L571 (path.go:56)
	info, err := os.Stat(dir)                              // L572
	if err != nil || !info.IsDir() || !filepath.IsAbs(dir) { // L572
		return "That folder doesn't exist." // L573
	}
	a.Folders = append(a.Folders, dir) // L575
	a.scanned = false                  // L576
	go a.scan()                        // L577 (gowrap1)
	return ""                          // L578
}

// main.(*app).serve.func18 (L580)  — rescan
func serve_func18(a *app) string {
	a.scanned = false // L580
	go a.scan()       // L580 (gowrap1)
	return ""
}

// main.(*app).serve.func19 (L581-L589) — copy the generated script to the clipboard
func serve_func19(a *app) string {
	if msg := a.problem(); msg != "" { // L582
		return msg // L583
	}
	s := a.make(a.Items) // L585
	if err := toClipboard(s); err != nil { // L586
		return "Couldn't copy: " + err.Error() + ". Use Save as file instead." // L587
	}
	return "" // L589
}

// main.(*app).serve.func20 (L591-L598) — localhost guard then mux dispatch.
// mux is the captured *http.ServeMux (8(DX)).
func serve_func20(mux *http.ServeMux, w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr) // L592 (err ignored in asm)
	if len(host) != 9 || host != "127.0.0.1" {    // L593 (9 bytes: "127.0.0.1")
		http.Error(w, "no", 403) // L594 (0x193 = 403)
		return                   // L595
	}
	mux.ServeHTTP(w, r) // L597
}
