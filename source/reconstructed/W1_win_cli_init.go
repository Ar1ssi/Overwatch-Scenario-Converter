package main

// Chunk W1: win_windows.go (regString, steamPaths, toClipboard, openWindow,
// showError, pickFolder + closures/deferwraps), cli.go (main.cli) and the
// main.init package initializer (listed as comments at the bottom).
//
// Globals used but declared elsewhere (integrator declares them):
//   g_140754260  user32.dll   LazyDLL (static init; stored as user32)
//   g_140754268  kernel32.dll LazyDLL (static init; stored as kernel32)
//   g_140761840  json/v2 Options value passed to Marshal/Unmarshal (jsonOpts) ???
//   g_140767e08  os.Stdout (fmt.Printf/Println inlined -> written as fmt.*)
//   g_1407afe50  write-barrier flag (ignored)

import (
	"encoding/json/v2" // ??? import path per binary's json/v2 usage
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")     // g_140754260 ??? name
var kernel32 = syscall.NewLazyDLL("kernel32.dll") // g_140754268 ??? name

// BEGIN regString
// regString reads a REG_SZ value under root\path\name. Returns "" on any error.
// L20-L34
func regString(root syscall.Handle, path, name string) string {
	var key syscall.Handle // 0x840(SP)
	var valType uint32     // 0x838(SP)
	var bufLen uint32 = 0x800
	var buf [256]uint64 // 0x38(SP), 0x800 bytes

	// L22-L23: UTF16PtrFromString(path); RegOpenKeyEx(root, p, 0, KEY_READ, &key)
	p, _ := syscall.UTF16PtrFromString(path)
	if err := syscall.RegOpenKeyEx(root, p, 0, syscall.KEY_READ, &key); err != nil { // L24
		return "" // L24: returns zero string
	}
	defer syscall.RegCloseKey(key) // L26 main.regString.deferwrap1

	// L27-L28: UTF16PtrFromString(name)
	np, _ := syscall.UTF16PtrFromString(name)
	// L29-L30: buf zeroed, bufLen = 0x800, valType = 0
	// L30: RegQueryValueEx(key, np, nil, &valType, &buf[0], &bufLen)
	if err := syscall.RegQueryValueEx(key, np, nil, &valType, (*byte)(unsafe.Pointer(&buf[0])), &bufLen); err != nil { // L30-L31
		return "" // L31
	}
	// L33: UTF16ToString(buf as [1024]uint16)
	return syscall.UTF16ToString((*[1024]uint16)(unsafe.Pointer(&buf[0]))[:]) // ??? slice length 0x400
}

// END regString

// BEGIN steamPaths
// steamPaths returns candidate Steam install dirs (3 entries).
// path.go:188 = filepath.FromSlash (replaceStringByte '/'->'\\').
// L36-L40 (path.go:131 = filepath.Join).
func steamPaths() []string {
	a := filepath.FromSlash(regString(syscall.HKEY_CURRENT_USER, `Software\Valve\Steam`, "SteamPath")) // L38
	b := regString(syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath")  // L39
	c := filepath.Join(os.Getenv("ProgramFiles(x86)"), "Steam") // L40
	return []string{a, b, c}                                     // L37 (3 strings)
}

// END steamPaths

// BEGIN toClipboard
// toClipboard places s on the Windows clipboard as CF_UNICODETEXT.
// L44-L71
func toClipboard(s string) error {
	u := utf16.Encode([]rune(s)) // L45: stringtoslicerune + utf16.Encode
	u = append(u, 0)             // L45: NUL-terminated

	// L47-L54: retry OpenClipboard(0) up to 21 times, 50ms apart.
	for i := 0; ; i++ {
		r1, _, _ := user32.NewProc("OpenClipboard").Call(0) // L48
		if r1 != 0 {
			break
		}
		if i > 20 { // L51: if i > 0x14
			return errors.New("the clipboard is busy") // L52
		}
		time.Sleep(50 * time.Millisecond) // L54: 0x2faf080 ns
	}
	defer user32.NewProc("CloseClipboard").Call() // L56 main.toClipboard.deferwrap1
	user32.NewProc("EmptyClipboard").Call()       // L57

	// L58: h = GlobalAlloc(GMEM_MOVEABLE=2, len(u)*2)
	h, _, _ := kernel32.NewProc("GlobalAlloc").Call(2, uintptr(len(u)*2))
	if h == 0 { // L59
		return errors.New("out of memory") // L60
	}
	// L62: ptr = GlobalLock(h)
	ptr, _, _ := kernel32.NewProc("GlobalLock").Call(h)
	if ptr == 0 { // L63
		return errors.New("out of memory") // L64
	}
	// L66: RtlMoveMemory(ptr, &u[0], len(u)*2)
	kernel32.NewProc("RtlMoveMemory").Call(ptr, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)*2))
	// L67: GlobalUnlock(h)
	kernel32.NewProc("GlobalUnlock").Call(h)
	// L68: SetClipboardData(CF_UNICODETEXT=13, h)
	r1, _, _ := user32.NewProc("SetClipboardData").Call(13, h)
	if r1 == 0 { // L69
		return errors.New("Windows refused")
	}
	return nil // L71
}

// END toClipboard

// BEGIN openWindow
// openWindow opens url in an app-mode Edge/Chrome window, falling back to the
// default handler (rundll32), and finally shows the URL in an error box.
// L76-L88
func openWindow(url string) {
	// L76: [2]struct{rel string} browsers
	browsers := [2]string{
		`Microsoft\Edge\Application\msedge.exe`,
		`Google\Chrome\Application\chrome.exe`,
	}
	// L77: [3]string env vars searched in order
	envs := [3]string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"}
	// L76-L85: nested loops (browser x env)
	for _, rel := range browsers {
		for _, envName := range envs { // L77
			base := os.Getenv(envName) // L78
			if base == "" {           // L78-L79
				continue
			}
			p := filepath.Join(base, rel)  // L79 path.go:131
			if _, err := os.Stat(p); err != nil { // L90
				continue
			}
			// L79: exec.Command(p, "--app="+url, "--window-size=1120,820")
			cmd := exec.Command(p, "--app="+url, "--window-size=1120,820")
			if err := cmd.Start(); err == nil { // L79
				return // L80
			}
		}
	}
	// L85: rundll32 fallback
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err == nil {
		return // L88
	}
	// L86: showError
	showError("Open this address in your browser: " + url) // L86
}

// END openWindow

// BEGIN showError
// showError shows msg in a MessageBoxW (MB_ICONERROR) titled "hundred's aim trainer".
// L92-L96
func showError(msg string) {
	m, _ := syscall.UTF16PtrFromString(msg)                    // L93
	t, _ := syscall.UTF16PtrFromString("hundred's aim trainer") // L94
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10) // L95
}

// END showError

// BEGIN pickFolder
// pickFolder shows the Windows folder browser (SHBrowseForFolderW).
// title is the dialog title; dir is the initial selection (BFFM_SETSELECTIONW).
// L99-L137 (dll_windows.go:312 = NewProc)
func pickFolder(title, dir string) string {
	runtime.LockOSThread()           // L100
	defer runtime.UnlockOSThread()   // L101 (open-coded defer, flag bit 0x1)

	ole32 := syscall.NewLazyDLL("ole32.dll")   // L102 dll_windows.go:317
	shell32 := syscall.NewLazyDLL("shell32.dll") // L107 dll_windows.go:317 (later)

	// L103: hr := OleInitialize(0); if hr >= 0 { defer OleUninitialize() }
	hr, _, _ := ole32.NewProc("OleInitialize").Call(0)
	if int32(hr) >= 0 { // L103 JGE
		defer ole32.NewProc("OleUninitialize").Call() // L104 pickFolder.deferwrap1
	}

	titlePtr, _ := syscall.UTF16PtrFromString(title) // L107
	dirPtr, _ := syscall.UTF16PtrFromString(dir)     // L108

	// L109: var pathBuf [260]uint16
	var pathBuf [260]uint16 // L109 newobject [260]uint16

	// L110: hwnd := GetForegroundWindow()
	hwnd, _, _ := user32.NewProc("GetForegroundWindow").Call()

	// L111: bi := BROWSEINFO{owner: hwnd, displayName: &pathBuf[0], title: titlePtr,
	//         flags: 0x251, callback: <closure>, lParam: 0, image: 0}
	// BROWSEINFO flags 0x251 = BIF_RETURNONLYFSDIRS|BIF_NEWDIALOGSTYLE|BIF_EDITBOX|0x200 (???)
	const bifFlags = 0x251
	dirLen := len(dir) // closure captures non-zero check
	cb := func(hwnd, msg, lp, data uintptr) uintptr { // main.pickFolder.func1
		// L118-L125
		if msg == 1 && dirLen != 0 { // BFFM_INITIALIZED
			// L122: SendMessage(hwnd, BFFM_SETSELECTIONW=0x467, 1, dirPtr)
			user32.NewProc("SendMessageW").Call(hwnd, 0x467, 1, uintptr(unsafe.Pointer(dirPtr))) // ??? capture
		}
		return 0 // L125
	}
	type browseInfo struct {
		owner       uintptr
		root        uintptr
		name        *uint16
		title       *uint16
		flags       uint32
		fn          uintptr
		lp          uintptr
		image       int32
	}
	bi := &browseInfo{
		owner: hwnd,
		name:  &pathBuf[0],
		title: titlePtr,
		flags: bifFlags,
		fn:    syscallCallback(cb), // L118: syscall.compileCallback(func(...) uintptr)
	}

	// L127: pidl := SHBrowseForFolderW(bi)
	pidl, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(bi)))
	if pidl == 0 { // L129
		return "" // L130
	}
	defer ole32.NewProc("CoTaskMemFree").Call(pidl) // L132 pickFolder.deferwrap2

	// L133-L134: buf := make([]uint16, 0x400); SHGetPathFromIDListW(pidl, &buf[0])
	buf := make([]uint16, 0x400)
	ok, _, _ := shell32.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if ok == 0 { // L135
		return ""
	}
	return syscall.UTF16ToString(buf) // L137 (0x400)
}

// syscallCallback wraps a Go func as a Windows callback (syscall.NewCallback).
// Asm: syscall.compileCallback(func(uintptr,uintptr,uintptr,uintptr) uintptr). ???
func syscallCallback(f func(a, b, c, d uintptr) uintptr) uintptr {
	return syscall.NewCallback(f) // ??? stdlib: NewCallback is the public form
}

// END pickFolder

// BEGIN cli
// cli is the command-line mode. args[0] is the output path, args[1:] are .sce files.
// L13-L75
// PACK env set: pack mode (writes JSON array of items to args[0]).
// Otherwise: per-file conversion, then build() and write of the workshop script to args[0].
func cli(args []string) {
	if os.Getenv("PACK") != "" { // L14
		// L16: for _, arg := range args[1:]
		var items []item
		for _, arg := range args[1:] {
			text, rm, err := readSce(arg) // L17 (panics on err, L18-L19)
			if err != nil {
				panic(err)
			}
			name := strings.TrimSuffix(filepath.Base(arg), ".sce") // L20-L21
			items = append(items, item{Name: name, Text: text, Room: rm}) // L21 ??? other item fields unset here
		}
		// L23-L24: JSON v2 marshal with jsonOpts, then write args[0] 0644
		b, _ := json.Marshal(items, jsonOpts...) // ???
		os.WriteFile(args[0], b, 0o644)          // L24 (0x1a4)
		return                                   // L25
	}

	// L28: for _, arg := range args[1:]
	var scs []scenario
	for _, arg := range args[1:] {
		data, err := os.ReadFile(arg) // L29
		if err != nil {               // L30
			fmt.Println(err) // L31
			continue
		}

		if os.Getenv("ROOMS") != "" { // L34 (debug room mode)
			t0 := time.Now()                          // L35
			rm := findRoom(toText(data))              // L36-L37
			if rm == nil {                            // L37
				fmt.Printf("%-40.40s no room\n", filepath.Base(arg)) // L38
				continue                              // L38 / L43
			}
			name := filepath.Base(arg)                // L40
			ms := time.Since(t0).Milliseconds()       // L40 (time.Since / 1e6)
			fmt.Printf("%-40.40s dist %5.0f yaw %4.0f x %6.0f..%6.0f w %6.0f..%6.0f in %4.0f out %6.0f floor %6.0f ceil %6.0f start %5.0f plain %v %dms me %.0f turn %.0f %.0f\n",
				name,
				rm.Dist,
				rm.Yaw*57.3,
				rm.X1,
				rm.X2,
				rm.W1,
				rm.W2,
				rm.In,
				rm.Out,
				rm.Floor,
				rm.Ceil,
				rm.Start,
				rm.Plain,
				ms,
				rm.Me,
				rm.Turn[0]*57.3,
				rm.Turn[1]*57.3,
			) // L40
			// ??? L41-L42: asm prints a second Fprintln of the [Push []float64, Left int] fields
			// (args built from rm+0xd0 / rm+0xe8); exact format string not recovered.
			continue // L43
		}

		// L45-L46: non-ROOMS path
		text := stripMap(toText(data)) + tapes(arg) // L45 (tapes/stripMap/concat)
		rm := findRoom(toText(data))                // L46 ???
		sc := convert(text, rm)                     // L47 convert returns scenario by value
		sc.Name = strings.TrimSuffix(filepath.Base(arg), ".sce") // L46

		// L52: summary line
		hero := ""
		if sc.Hero > 0 && sc.Why == "" { // L49 (hero flag)
			hero = "+hero" // L49 literal len 5
		}
		label := [4]string{"NO   ", "ROUGH", "CLOSE", "GOOD "}[sc.match()] // L47
		fmt.Printf("%s %-46s %-5s %s %s%s\n",
			label, sc.Name, hero, sc.Desc, sc.Why, strings.Join(sc.Notes, " ")) // L52

		// L53-L56: ROWS debug (only when Why == "")
		if os.Getenv("ROWS") != "" && sc.Why == "" { // L53
			fmt.Printf("   time %g kills %d clock %v\n", sc.Time, sc.Kills, sc.Clock) // L54
			for _, r := range sc.Rows {                                                // L55
				fmt.Printf("   life %.1f need %.1f wait %.2f-%.2f\n", r.Life, r.Need, r.Wait, r.WaitX) // L56
			}
		}
		// L59-L60: keep only scenarios with no Why
		if sc.Why == "" { // L59
			scs = append(scs, sc) // L60
		}
	}

	// L63: ROOMS set -> room-debug mode only, nothing written
	if os.Getenv("ROOMS") != "" { // L63
		return // L64
	}

	// L66-L69: settings defaults, optionally overridden by SET (JSON v2)
	set := defaultSettings // L66 (static rdata copy, 0x48 bytes) ???
	if s := os.Getenv("SET"); s != "" { // L67-L68
		if err := json.Unmarshal([]byte(s), &set, jsonOpts...); err != nil { // L68
			fmt.Println(err) // L69
		}
	}

	// L72-L75: build the workshop script, report, write output
	out, fill := build(scs, set) // L72
	fmt.Printf("%d imported, %.0f%% full, %d bytes\n", len(scs), 100*fill, len(out)) // L73
	os.WriteFile(args[0], []byte(out), 0o644)                                     // L74 (0x1a4)
}

// END cli

// ---------------------------------------------------------------------------
// Package-level helpers referenced above but outside this chunk (integrator):
//   func toText(data []byte) string
//   func findRoom(text string) *room
//   func stripMap(s string) string
//   func tapes(name string) string
//   func convert(text string, rm *room) scenario
//   func readSce(path string) (string, *room, error)
//   func build(scs []scenario, s settings) (string, float64)
//   var defaultSettings settings  (rdata at 0x72548, settings.go:34) ???
//   var jsonOpts []json.Options   (g_140761840) ???
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// main.init (package initializer, L1 of build.go/main.go/settings.go). Order:
//   1. builtinScenarios = sync.OnceValue(init.func1)        // build.go:53  (g_140767de0)
//        type func() []scenario; closure main.init.func1 (body outside chunk)
//   2. pathRe = regexp.MustCompile(`"path"\s+"([^"]+)"`)    // main.go:135  (g_140767de8)
//   3. map.init.0()  (package map literal, e.g. a settings lookup map)  // settings.go:25
// Static (non-init) globals with addresses in the chunk: user32, kernel32
// (LazyDLLs, static rdata objects), jsonOpts (g_140761840), os.Stdout (g_140767e08).
// ---------------------------------------------------------------------------
