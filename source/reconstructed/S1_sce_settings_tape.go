package main

// Chunk S1: sce.go (toText, stripMap, parseSce, sect.numOr, sect.axis, list,
// sect.num, sect.is), settings.go (map.init.0 literal, settings.valid,
// settings.apply), tape.go (tapes, readTapes, bare).
//
// Global mapping:
//   g_140767df0 -> option lists map[string][]string (built by map.init.0); declared below.
//   g_1407afe50 -> write-barrier-enabled flag (not declared; Go runtime detail).
//   g_140767df0 is the map used by settings.valid for bounds checks.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf16"
)

// g_140767df0 (settings.go:25, package-level initializer map.init.0).
var g_140767df0 = map[string][]string{
	"time":  {"30 s", "60 s", "120 s", "Endless", "KovaaK's"},
	"size":  {"50%", "75%", "100%", "125%", "150%", "200%"},
	"speed": {"50%", "75%", "100%", "125%", "150%", "200%"},
	"bot": {
		"Soldier: 76", "Cassidy", "Tracer", "Ana", "Genji", "Lúcio",
		"Zenyatta", "Pharah", "Echo", "Reinhardt", "Roadhog", "Winston",
	},
	"air": {"Wrecking Ball", "Zenyatta", "Echo", "Pharah", "Mercy", "Winston"},
}

// toText (sce.go:18-27). Decodes UTF-16LE text (BOM FF FE) or strips a UTF-8 BOM.
func toText(b []byte) string {
	if len(b) > 1 && b[0] == 0xff && b[1] == 0xfe { // L19
		u := make([]uint16, 0, len(b)/2) // L20
		for i := 2; i+1 < len(b); i += 2 { // L21
			u = append(u, uint16(b[i])|uint16(b[i+1])<<8) // L22
		}
		return string(utf16.Decode(u)) // L24
	}
	return strings.TrimPrefix(string(b), "\uFEFF") // L26
}

// stripMap (sce.go:30-34). Cuts everything from "[Map Data]" on.
func stripMap(s string) string {
	if i := strings.Index(s, "[Map Data]"); i >= 0 { // L31
		return s[:i] // L32
	}
	return s // L34
}

// sceFile is declared in types.go; parseSce returns *sceFile.

// parseSce (sce.go:37-78). Splits the .sce text into sections.
// sf.head holds the [Header]-less keys; sf.by[section][name] holds sub-sections.
func parseSce(text string) *sceFile {
	sf := &sceFile{head: make(sect), by: make(map[string]map[string]sect)} // L38
	cur := sf.head // L39
	var sec string // L40

	// L41-L45: flush the current section into sf.by (inlined twice in the binary).
	flush := func() {
		if sec != "" { // L41
			if sf.by[sec] == nil { // L42
				sf.by[sec] = make(map[string]sect) // L43
			}
			sf.by[sec][cur["Name"]] = cur // L45
		}
	}

	lines := strings.Split(stripMap(text), "\n") // L48
	for _, raw := range lines {                  // L48
		l := strings.TrimRight(raw, "\r") // L49
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") { // L50
			flush()                // L51
			sec = l[1 : len(l)-1]  // L52
			cur = make(sect)       // L52
			continue               // L53
		}
		if i := strings.IndexByte(l, '='); i > 0 { // L55
			cur[l[:i]] = l[i+1:] // L56
		}
	}
	flush() // L59-L61 (end of input)

	cp := sf.by["Character Profile"] // L61
	head := sf.head                  // L73 (load of sf.head)
	pcs := strings.TrimSpace(head["PlayerCharacters"]) // L63
	if _, ok := cp[pcs]; !ok && pcs != "" { // L64
		for k := range cp { // L67
			if strings.EqualFold(k, pcs) { // L68
				head["PlayerCharacters"] = k // L69
			}
		}
	}

	pp := strings.TrimSpace(head["PlayerProfile"]) // L63
	if _, ok := cp[pp]; !ok && pp != "" { // L64
		for k := range cp { // L67
			if strings.EqualFold(k, pp) { // L68
				head["PlayerProfile"] = k // L69
			}
		}
	}

	for _, bot := range sf.by["Bot Profile"] { // L75
		cpn := strings.TrimSpace(bot["CharacterProfile"]) // L63 (inlined loop body)
		if _, ok := cp[cpn]; !ok && cpn != "" { // L64
			for k := range cp { // L67
				if strings.EqualFold(k, cpn) { // L68
					bot["CharacterProfile"] = k // L69
				}
			}
		}
	}
	return sf // L78
}

// sect is map[string]string (types.go).

// num (inlined into callers; no code for it in this chunk). ??? guess.
func (s sect) num(k string) float64 {
	return s.numOr(k, 0) // ??? inferred from numOr usage
}

// is (inlined into callers; no code for it in this chunk). ??? guess.
func (s sect) is(k string) bool {
	return s[k] == "true" // ??? meaning unknown, only the signature is confirmed
}

// numOr (sce.go:82-92).
func (s sect) numOr(k string, def float64) float64 {
	v, ok := s[k] // L83
	if !ok {      // L84
		return def // L85
	}
	before, _, _ := strings.Cut(v, ";")         // L87
	f, err := strconv.ParseFloat(strings.TrimSpace(before), 64) // L88
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {        // L89
		return def // L90
	}
	return f // L92
}

// axis (sce.go:97-104). Finds "name=value" among the space-separated fields
// of s[key] and parses value as a float; 0 when absent.
func (s sect) axis(key, name string) float64 {
	for _, f := range strings.Fields(s[key]) { // L98
		k, val, found := strings.Cut(f, "=") // L99
		if found && k == name {              // L99
			x, _ := strconv.ParseFloat(val, 64) // L100
			return x                             // L101
		}
	}
	return 0 // L104
}

// list (sce.go:107-114). Semicolon-separated items, trimmed, empties dropped.
func list(s string) []string {
	parts := strings.Split(s, ";") // L108
	var out []string
	for _, p := range parts { // L109
		p = strings.TrimSpace(p) // L110
		if p == "" {             // L110
			continue
		}
		out = append(out, p) // L111
	}
	return out // L114
}

// settings is declared in types.go.

// valid (settings.go:38-53). Clamps settings to the option-list bounds.
func (s settings) valid() settings {
	if s.Time < 0 || s.Time >= len(g_140767df0["time"]) { // L40-41
		s.Time = 4 // L41
	}
	if s.Size < 0 || s.Size >= len(g_140767df0["size"]) { // L40-41
		s.Size = 2 // L41
	}
	if s.Speed < 0 || s.Speed >= len(g_140767df0["speed"]) { // L40-41
		s.Speed = 2 // L41
	}
	if s.Bot < 0 || s.Bot >= len(g_140767df0["bot"]) { // L40-41
		s.Bot = 0 // L41
	}
	if s.Air < 0 || s.Air >= len(g_140767df0["air"]) { // L40-41
		s.Air = 0 // L41
	}
	if s.TextScale < 0.5 || s.TextScale > 3 { // L49-50
		s.TextScale = 1.2 // L50
	}
	s.TextScale = math.Floor(s.TextScale*10) / 10 // L52
	return s                                      // L53
}

// boolWord renders a bool as the template expects.
func boolWord(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// apply (settings.go:64-77). Substitutes the current settings into the
// Workshop script template text.
func (s settings) apply(text string) string {
	s = s.valid() // L65

	items := []string{ // L66-68
		fmt.Sprint(s.Time),
		fmt.Sprint(s.Size),
		fmt.Sprint(s.Speed),
		boolWord(s.Sound),
		fmt.Sprint(s.Bot),
		fmt.Sprint(s.Air),
		boolWord(s.Outline),
		boolWord(s.Move),
		boolWord(s.Quick),
		boolWord(s.Roof),
	}
	arr := "Array(" + strings.Join(items, ", ") + ")" // L68

	tscale := n(s.TextScale)       // L69 (main.n, build.go:170; signature inferred)
	quick := boolWord(s.Quick)     // L70

	pairs := [3][2]string{ // L67
		{"Array(987010)", arr},
		{`Custom String("Menu text size"), 1.2,`, `Custom String("Menu text size"), ` + tscale + `,`},
		{`Custom String("Quick 1 second countdown"), False,`, `Custom String("Quick 1 second countdown"), ` + quick + `,`},
	}
	for _, p := range pairs { // L72-75
		if strings.Count(text, p[0]) == 1 { // L72
			text = strings.Replace(text, p[0], p[1], 1) // L75
		} else {
			panic("template: " + p[0]) // L73
		}
	}
	return text // L77
}

// tapes (tape.go:14-19). Reads <name-without-ext>.bin and parses it.
func tapes(name string) []tape {
	base := name // L15 ??? extension stripping inferred from path.Ext-style scan (path.go:216-218)
	for i := len(name) - 1; i >= 0; i-- {
		c := name[i]
		if c == '\\' || c == '/' {
			break
		}
		if c == '.' {
			base = name[:i]
			break
		}
	}
	data, err := os.ReadFile(base + ".bin") // L15
	if err == nil && len(data) <= 0x4000000 { // L16
		return readTapes(data) // L19
	}
	return nil // L17
}

// readTapes (tape.go:22-92). ??? PARTIAL: the frame-marker search and the
// "\n[Recorded" text assembly are decoded; the per-frame record layout
// (273-byte stride, float32 fields compared against 0.01, -2, 5 and 0.5 steps)
// is not fully recovered. The element type `tape` is not in types.go.
func readTapes(data []byte) []tape {
	var out []tape
	magic := []byte{0x45, 0xa9, 0xbe, 0x54} // L24: uint32 0x54bea945 (little endian)
	off := 0
	for {
		i := bytes.Index(data[off:], magic) // L34
		if i < 0 {                          // L35
			return out // L36
		}
		pos := off + i // L39
		_ = pos
		// ??? n := int(binary.LittleEndian.Uint32(data[pos+8:])) ; checks n-2 <= 0xc6
		// ??? record parsing (273-byte stride records, float32 reads) not recovered.
		_ = binary.LittleEndian
		off = pos + 4 // ??? continue search after the marker
	}
}

// bare (tape.go:74-76). Splits off the "[Recorded Movement]" section.
func bare(s string) (string, string, bool) {
	return strings.Cut(s, "\n[Recorded Movement]\n") // L75
}
