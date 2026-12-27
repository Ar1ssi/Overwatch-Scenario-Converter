package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
)

func readVA(f *pe.File, base, va uint64, n int) []byte {
	for _, s := range f.Sections {
		lo := base + uint64(s.VirtualAddress)
		if va >= lo && va+uint64(n) <= lo+uint64(s.VirtualSize) {
			d, _ := s.Data()
			return d[va-lo : va-lo+uint64(n)]
		}
	}
	return nil
}

func main() {
	f, err := pe.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	base := f.OptionalHeader.(*pe.OptionalHeader64).ImageBase
	for _, s := range f.Sections {
		fmt.Printf("%-9s va=%#x vsz=%#x raw=%#x\n", s.Name, s.VirtualAddress, s.VirtualSize, s.Offset)
	}
	for i, g := range []uint64{0x140754f80, 0x140754f90, 0x140754fa0} {
		h := readVA(f, base, g, 16)
		p, l := binary.LittleEndian.Uint64(h), binary.LittleEndian.Uint64(h[8:])
		s := readVA(f, base, p, int(l))
		ok := "n/a"
		if i < 2 {
			want, _ := os.ReadFile(os.Args[2+i])
			ok = fmt.Sprint(bytes.Equal(s, want))
		}
		fmt.Printf("g_%x -> %#x len %d  matches fixed template: %s  starts %q\n", g, p, l, ok, s[:24])
	}
}
