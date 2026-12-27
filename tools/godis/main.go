// godis: minimal disassembler for stripped Go PE binaries.
// Locates pclntab by magic, recovers function names/lines, decodes
// type descriptors referenced from code, annotates strings and floats.
package main

import (
	"bytes"
	"debug/gosym"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"godis/x86asm"
)

type sec struct {
	name     string
	va, end  uint64
	data     []byte
}

type bin struct {
	base       uint64
	secs       []sec
	funcs      []gosym.Func
	tab        *gosym.Table
	pclnVA     uint64
	types      uint64
	etypes     uint64
	typeCache  map[uint64]string
}

var le = binary.LittleEndian

func (b *bin) secOf(va uint64) *sec {
	for i := range b.secs {
		s := &b.secs[i]
		if va >= s.va && va < s.end {
			return s
		}
	}
	return nil
}

func (b *bin) read(va uint64, n int) []byte {
	s := b.secOf(va)
	if s == nil {
		return nil
	}
	off := va - s.va
	if off >= uint64(len(s.data)) {
		return make([]byte, n) // bss
	}
	e := off + uint64(n)
	if e > uint64(len(s.data)) {
		out := make([]byte, n)
		copy(out, s.data[off:])
		return out
	}
	return s.data[off:e]
}

func (b *bin) u64(va uint64) uint64 { d := b.read(va, 8); if d == nil { return 0 }; return le.Uint64(d) }
func (b *bin) u32(va uint64) uint32 { d := b.read(va, 4); if d == nil { return 0 }; return le.Uint32(d) }
func (b *bin) u16(va uint64) uint16 { d := b.read(va, 2); if d == nil { return 0 }; return le.Uint16(d) }
func (b *bin) u8(va uint64) uint8   { d := b.read(va, 1); if d == nil { return 0 }; return d[0] }

func load(path string) *bin {
	f, err := pe.Open(path)
	if err != nil {
		panic(err)
	}
	b := &bin{typeCache: map[uint64]string{}}
	oh := f.OptionalHeader.(*pe.OptionalHeader64)
	b.base = oh.ImageBase
	var text *sec
	for _, s := range f.Sections {
		d, _ := s.Data()
		if uint32(len(d)) > s.VirtualSize {
			d = d[:s.VirtualSize]
		}
		b.secs = append(b.secs, sec{s.Name, b.base + uint64(s.VirtualAddress), b.base + uint64(s.VirtualAddress) + uint64(s.VirtualSize), d})
	}
	for i := range b.secs {
		if b.secs[i].name == ".text" {
			text = &b.secs[i]
		}
	}
	magic := []byte{0xf1, 0xff, 0xff, 0xff, 0, 0, 1, 8}
	for i := range b.secs {
		s := &b.secs[i]
		if s.name != ".rdata" {
			continue
		}
		idx := bytes.Index(s.data, magic)
		if idx < 0 {
			panic("no pclntab")
		}
		b.pclnVA = s.va + uint64(idx)
		lt := gosym.NewLineTable(s.data[idx:], text.va)
		tab, err := gosym.NewTable(nil, lt)
		if err != nil {
			panic(err)
		}
		b.tab = tab
		b.funcs = tab.Funcs
	}
	// find moduledata: pointer to pclntab in .data/.noptrdata
	for i := range b.secs {
		s := &b.secs[i]
		if s.name != ".data" {
			continue
		}
		for off := 0; off+8 <= len(s.data); off += 8 {
			if le.Uint64(s.data[off:]) == b.pclnVA {
				md := s.va + uint64(off)
				// layout: pcHeader(8) + 5 slices(5*24) + ftab slice(24) + findfunctab(8) + minpc,maxpc(16)
				p := md + 8 + 6*24 + 8 + 16
				// text etext noptrdata enoptrdata data edata bss ebss noptrbss enoptrbss covctrs ecovctrs end gcdata gcbss types typedesclen etypes
				fields := []uint64{}
				for k := 0; k < 18; k++ {
					fields = append(fields, b.u64(p+uint64(8*k)))
				}
				if fields[0] == text.va || fields[0] == b.base+0x1000 {
					b.types = fields[15]
					b.etypes = fields[17]
					fmt.Fprintf(os.Stderr, "moduledata at %#x types=%#x etypes=%#x\n", md, b.types, b.etypes)
					break
				}
			}
		}
	}
	return b
}

func (b *bin) funcAt(pc uint64) *gosym.Func {
	i := sort.Search(len(b.funcs), func(i int) bool { return b.funcs[i].End > pc })
	if i < len(b.funcs) && b.funcs[i].Entry <= pc {
		return &b.funcs[i]
	}
	return nil
}

func (b *bin) readName(va uint64) (name, tag string, flags byte) {
	flags = b.u8(va)
	l, n := 0, 0
	for i := 0; ; i++ {
		x := b.u8(va + 1 + uint64(i))
		l += int(x&0x7f) << (7 * i)
		if x&0x80 == 0 {
			n = i + 1
			break
		}
	}
	name = string(b.read(va+1+uint64(n), l))
	if flags&2 != 0 {
		p := va + 1 + uint64(n) + uint64(l)
		l2, n2 := 0, 0
		for i := 0; ; i++ {
			x := b.u8(p + uint64(i))
			l2 += int(x&0x7f) << (7 * i)
			if x&0x80 == 0 {
				n2 = i + 1
				break
			}
		}
		tag = string(b.read(p+uint64(n2), l2))
	}
	return
}

var kinds = []string{"invalid", "bool", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "complex64", "complex128", "array", "chan", "func", "interface", "map", "ptr", "slice", "string", "struct", "unsafe.Pointer"}

func (b *bin) isType(va uint64) bool {
	return b.types != 0 && va >= b.types && va < b.etypes
}

func (b *bin) typeName(va uint64) string {
	if va == 0 {
		return "<nil>"
	}
	if n, ok := b.typeCache[va]; ok {
		return n
	}
	tflag := b.u8(va + 20)
	str := int32(b.u32(va + 40))
	name, _, _ := b.readName(b.types + uint64(str))
	if tflag&2 != 0 && len(name) > 0 {
		name = name[1:]
	}
	b.typeCache[va] = name
	return name
}

func (b *bin) kind(va uint64) int { return int(b.u8(va+23) & 0x1f) }

// dumpType prints struct layout recursively (one level for named structs).
func (b *bin) dumpType(va uint64, seen map[uint64]bool) {
	if seen[va] {
		return
	}
	seen[va] = true
	k := b.kind(va)
	size := b.u64(va)
	fmt.Printf("type %s  // kind=%s size=%d @%#x\n", b.typeName(va), kinds[k], size, va)
	switch k {
	case 25: // struct
		fp := b.u64(va + 48 + 8)
		fn := b.u64(va + 48 + 16)
		var sub []uint64
		for i := uint64(0); i < fn; i++ {
			f := fp + i*24
			nm, tag, fl := b.readName(b.u64(f))
			ft := b.u64(f + 8)
			off := b.u64(f + 16)
			emb := ""
			if fl&8 != 0 {
				emb = " (embedded)"
			}
			t := ""
			if tag != "" {
				t = " `" + tag + "`"
			}
			fmt.Printf("    +%-4d %-20s %s%s%s\n", off, nm, b.typeName(ft), t, emb)
			sub = append(sub, ft)
		}
		for _, s := range sub {
			b.dumpChildren(s, seen)
		}
	default:
		b.dumpChildren(va, seen)
	}
}

func (b *bin) dumpChildren(va uint64, seen map[uint64]bool) {
	k := b.kind(va)
	switch k {
	case 25:
		if strings.HasPrefix(b.typeName(va), "main.") || strings.HasPrefix(b.typeName(va), "struct") {
			b.dumpType(va, seen)
		}
	case 22, 23: // ptr, slice
		b.dumpChildren(b.u64(va+48), seen)
	case 17: // array
		b.dumpChildren(b.u64(va+48), seen)
	case 21: // map
		b.dumpChildren(b.u64(va+48), seen)
		b.dumpChildren(b.u64(va+56), seen)
	}
}

func (b *bin) funcSig(va uint64) string {
	if b.kind(va) != 19 {
		return b.typeName(va)
	}
	return b.typeName(va)
}

func (b *bin) methods(va uint64) {
	tflag := b.u8(va + 20)
	if tflag&1 == 0 {
		return
	}
	k := b.kind(va)
	extra := uint64(0)
	switch k {
	case 25:
		extra = 32
	case 22, 23:
		extra = 8
	case 17:
		extra = 24
	case 21:
		extra = 8 * 8
	case 20:
		extra = 32
	case 19:
		extra = 8
	case 18:
		extra = 16
	}
	u := va + 48 + extra
	mcount := b.u16(u + 4)
	moff := b.u32(u + 8)
	for i := uint64(0); i < uint64(mcount); i++ {
		m := u + uint64(moff) + i*16
		nm, _, _ := b.readName(b.types + uint64(b.u32(m)))
		mt := int32(b.u32(m + 4))
		ifn := int32(b.u32(m + 8))
		sig := "?"
		if mt > 0 {
			sig = b.typeName(b.types + uint64(mt))
		}
		tn := ""
		if ifn > 0 {
			if f := b.funcAt(b.funcs[0].Entry - 0 + 0); f != nil {
				_ = f
			}
		}
		fmt.Printf("    method %s %s %s\n", nm, sig, tn)
	}
}

func printable(d []byte) bool {
	for _, c := range d {
		if c < 0x20 && c != '\n' && c != '\t' && c != '\r' || c == 0x7f {
			return false
		}
	}
	return true
}

func (b *bin) strPreview(va uint64, n int) string {
	if n <= 0 || n > 2000 {
		n = 0
		d := b.read(va, 120)
		for n < len(d) && d[n] >= 0x20 && d[n] < 0x7f {
			n++
		}
		if n < 2 {
			return ""
		}
		return strconv.Quote(string(d[:n])) + "…?"
	}
	d := b.read(va, n)
	if d == nil || !printable(d) {
		return ""
	}
	return strconv.Quote(string(d))
}

func ripTarget(inst x86asm.Inst, pc uint64) (uint64, bool) {
	for _, a := range inst.Args {
		if m, ok := a.(x86asm.Mem); ok && m.Base == x86asm.RIP {
			return uint64(int64(pc) + int64(inst.Len) + m.Disp), true
		}
	}
	return 0, false
}

func (b *bin) disasm(fn *gosym.Func) {
	s := b.secOf(fn.Entry)
	code := s.data[fn.Entry-s.va : fn.End-s.va]
	fmt.Printf("\nTEXT %s(SB) %#x-%#x\n", fn.Name, fn.Entry, fn.End)
	type rec struct {
		pc   uint64
		inst x86asm.Inst
		err  error
	}
	var recs []rec
	for off := 0; off < len(code); {
		pc := fn.Entry + uint64(off)
		inst, err := x86asm.Decode(code[off:], 64)
		if err != nil || inst.Len == 0 {
			recs = append(recs, rec{pc, inst, fmt.Errorf("bad")})
			off++
			continue
		}
		recs = append(recs, rec{pc, inst, nil})
		off += inst.Len
	}
	sym := func(a uint64) (string, uint64) {
		if f := b.funcAt(a); f != nil {
			return f.Name, f.Entry
		}
		return "", 0
	}
	fnFile, _, _ := b.tab.PCToLine(fn.Entry)
	if i := strings.LastIndex(fnFile, "/"); i >= 0 {
		fnFile = fnFile[i+1:]
	}
	for i, r := range recs {
		file, line, _ := b.tab.PCToLine(r.pc)
		if i := strings.LastIndex(file, "/"); i >= 0 {
			file = file[i+1:]
		}
		if file == fnFile {
			file = ""
		}
		if r.err != nil {
			fmt.Printf("  %s:%-5d %#x  ?\n", file, line, r.pc)
			continue
		}
		txt := x86asm.GoSyntax(r.inst, r.pc, sym)
		ann := ""
		if t, ok := ripTarget(r.inst, r.pc); ok {
			sc := b.secOf(t)
			op := r.inst.Op.String()
			switch {
			case b.isType(t) && op == "LEA":
				ann = "type:" + b.typeName(t)
			case sc != nil && sc.name == ".rdata" && op != "LEA" && isXMM(r.inst) && !strings.Contains(op, "SS") && !strings.Contains(op, "PS"):
				ann = fmt.Sprintf("f64 %v", math.Float64frombits(b.u64(t)))
			case sc != nil && sc.name == ".rdata" && op != "LEA" && isXMM(r.inst):
				ann = fmt.Sprintf("f32 %v / f64 %v", math.Float32frombits(b.u32(t)), math.Float64frombits(b.u64(t)))
			case sc != nil && sc.name == ".rdata" && op == "LEA":
				if f := b.funcAt(b.u64(t)); f != nil {
					ann = "funcval:" + f.Name
					break
				}
				// look ahead for string length
				n := -1
				for j := i + 1; j < len(recs) && j <= i+4; j++ {
					in := recs[j].inst
					if in.Op == x86asm.MOV && len(in.Args) > 1 {
						if imm, ok := in.Args[1].(x86asm.Imm); ok && imm > 0 && imm < 2000 {
							n = int(imm)
							break
						}
					}
				}
				ann = b.strPreview(t, n)
				if ann == "" {
					ann = fmt.Sprintf("rdata+%#x", t-sc.va)
				}
			case sc != nil && (sc.name == ".data" || sc.name == ".bss" || sc.name == ".noptrdata"):
				ann = fmt.Sprintf("g_%x", t)
				if f := b.funcAt(b.u64(t)); f != nil && op == "LEA" {
					ann += " funcval:" + f.Name
				}
			case sc != nil && sc.name == ".text":
				if f := b.funcAt(t); f != nil {
					ann = f.Name
				}
			}
		}
		if ann != "" {
			ann = "\t; " + ann
		}
		fmt.Printf("  %s:%-5d %#x  %s%s\n", file, line, r.pc, txt, ann)
	}
}

func isXMM(inst x86asm.Inst) bool {
	for _, a := range inst.Args {
		if r, ok := a.(x86asm.Reg); ok && r >= x86asm.X0 && r <= x86asm.X15 {
			return true
		}
	}
	return false
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: godis <bin> funcs|dis|types|typeat|refs <regex|addr>")
		return
	}
	b := load(os.Args[1])
	mode := os.Args[2]
	arg := "^main\\."
	if len(os.Args) > 3 {
		arg = os.Args[3]
	}
	switch mode {
	case "funcs":
		re := regexp.MustCompile(arg)
		for i := range b.funcs {
			f := &b.funcs[i]
			if re.MatchString(f.Name) {
				file, l0, _ := b.tab.PCToLine(f.Entry)
				// find min/max line
				mn, mx := l0, l0
				for pc := f.Entry; pc < f.End; pc++ {
					_, l, _ := b.tab.PCToLine(pc)
					if l > 0 && l < mn {
						mn = l
					}
					if l > mx {
						mx = l
					}
				}
				fmt.Printf("%#x %5d %-40s %s:%d (lines %d-%d)\n", f.Entry, f.End-f.Entry, f.Name, file, l0, mn, mx)
			}
		}
	case "dis":
		re := regexp.MustCompile(arg)
		for i := range b.funcs {
			if re.MatchString(b.funcs[i].Name) {
				b.disasm(&b.funcs[i])
			}
		}
	case "types":
		// scan main.* code for LEA of type descriptors and dump them
		re := regexp.MustCompile(arg)
		found := map[uint64]bool{}
		var order []uint64
		for i := range b.funcs {
			fn := &b.funcs[i]
			if !re.MatchString(fn.Name) {
				continue
			}
			s := b.secOf(fn.Entry)
			code := s.data[fn.Entry-s.va : fn.End-s.va]
			for off := 0; off < len(code); {
				pc := fn.Entry + uint64(off)
				inst, err := x86asm.Decode(code[off:], 64)
				if err != nil || inst.Len == 0 {
					off++
					continue
				}
				if t, ok := ripTarget(inst, pc); ok && b.isType(t) && !found[t] {
					found[t] = true
					order = append(order, t)
				}
				off += inst.Len
			}
		}
		seen := map[uint64]bool{}
		for _, t := range order {
			nm := b.typeName(t)
			fmt.Printf("// ref %s\n", nm)
			b.dumpType(t, seen)
		}

	case "alltypes":
		seen := map[uint64]bool{}
		for va := b.types; va+64 < b.etypes; va += 8 {
			k := b.kind(va)
			if k < 1 || k > 26 {
				continue
			}
			str := int32(b.u32(va + 40))
			if str <= 0 || uint64(str) >= b.etypes-b.types {
				continue
			}
			sz := b.u64(va)
			if sz > 1<<24 {
				continue
			}
			nm := b.typeName(va)
			if !strings.Contains(nm, "main.") || !printable([]byte(nm)) {
				continue
			}
			if strings.Contains(nm, "func(") || strings.HasPrefix(nm, "*") || strings.HasPrefix(nm, "**") {
				if k != 19 && k != 22 {
					continue
				}
			}
			if k == 25 && !seen[va] {
				b.dumpType(va, seen)
				b.methods(va)
			} else if k != 25 {
				fmt.Printf("type %s // kind=%s size=%d @%#x\n", b.typeName(va), kinds[k], sz, va)
				b.methods(va)
			}
		}
	case "globals":
		re := regexp.MustCompile(arg)
		refs := map[uint64]map[string]int{}
		for i := range b.funcs {
			fn := &b.funcs[i]
			if !re.MatchString(fn.Name) {
				continue
			}
			s := b.secOf(fn.Entry)
			code := s.data[fn.Entry-s.va : fn.End-s.va]
			for off := 0; off < len(code); {
				pc := fn.Entry + uint64(off)
				inst, err := x86asm.Decode(code[off:], 64)
				if err != nil || inst.Len == 0 {
					off++
					continue
				}
				if t, ok := ripTarget(inst, pc); ok {
					if sc := b.secOf(t); sc != nil && sc.name == ".data" {
						if refs[t] == nil {
							refs[t] = map[string]int{}
						}
						refs[t][fn.Name]++
					}
				}
				off += inst.Len
			}
		}
		var keys []uint64
		for k := range refs {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		for _, k := range keys {
			var fs []string
			for f, n := range refs[k] {
				fs = append(fs, fmt.Sprintf("%s(%d)", f, n))
			}
			sort.Strings(fs)
			sc := b.secOf(k)
			init := ""
			if k-sc.va < uint64(len(sc.data)) {
				init = fmt.Sprintf(" init=% x", b.read(k, 16))
				p := b.u64(k)
				if f := b.funcAt(p); f != nil {
					init += " ->func " + f.Name
				} else if b.isType(p) {
					init += " ->type " + b.typeName(p)
				} else if ps := b.secOf(p); ps != nil && ps.name == ".rdata" {
					l := b.u64(k + 8)
					if l > 0 && l < 200 {
						init += " ->str " + b.strPreview(p, int(l))
					} else {
						init += fmt.Sprintf(" ->rdata len?=%d", l)
					}
				}
			} else {
				init = " (bss)"
			}
			fmt.Printf("g_%x%s\n    used by: %s\n", k, init, strings.Join(fs, " "))
		}
	case "typeat":
		v, _ := strconv.ParseUint(strings.TrimPrefix(arg, "0x"), 16, 64)
		b.dumpType(v, map[uint64]bool{})
	case "hex":
		v, _ := strconv.ParseUint(strings.TrimPrefix(arg, "0x"), 16, 64)
		n := 256
		if len(os.Args) > 4 {
			n, _ = strconv.Atoi(os.Args[4])
		}
		d := b.read(v, n)
		for i := 0; i < len(d); i += 16 {
			e := i + 16
			if e > len(d) {
				e = len(d)
			}
			fmt.Printf("%#x  % x  ", v+uint64(i), d[i:e])
			for _, c := range d[i:e] {
				if c >= 0x20 && c < 0x7f {
					fmt.Printf("%c", c)
				} else {
					fmt.Print(".")
				}
			}
			fmt.Println()
		}
	}
}
