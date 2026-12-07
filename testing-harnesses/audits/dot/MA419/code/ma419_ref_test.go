package main

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
)

func ma419exeParse(b []byte) (*exeImage, error) {
	var im exeImage
	var data []exeRegion // non-executable file-backed sections, searched for the function table
	var ptrs []exeRegion // regions scanned for pointer words (allocated data and the symbol table)
	var syms []exeSyms
	var coff *exeCOFF
	switch {
	case len(b) >= 64 && string(b[:4]) == "\x7fELF":
		if b[4] != 2 || b[5] != 1 || binary.LittleEndian.Uint16(b[18:]) != 62 {
			return nil, fmt.Errorf("%w: ELF class, data or machine", errExe)
		}
		shoff, shentsize, shnum := binary.LittleEndian.Uint64(b[40:]), int64(binary.LittleEndian.Uint16(b[58:])), int64(binary.LittleEndian.Uint16(b[60:]))
		if shentsize != 64 || shnum > exeMaxSections || shoff > uint64(len(b)) || int64(shoff)+shnum*64 > int64(len(b)) {
			return nil, fmt.Errorf("%w: ELF section table", errExe)
		}
		for i := int64(0); i < shnum; i++ {
			h := b[int64(shoff)+i*64:]
			typ, flags := binary.LittleEndian.Uint32(h[4:]), binary.LittleEndian.Uint64(h[8:])
			addr, off, size := binary.LittleEndian.Uint64(h[16:]), binary.LittleEndian.Uint64(h[24:]), binary.LittleEndian.Uint64(h[32:])
			if (typ != 1 && typ != 2) || size == 0 { // PROGBITS or SYMTAB with bytes in the file
				continue
			}
			if off > uint64(len(b)) || size > uint64(len(b))-off || addr+size < addr {
				return nil, fmt.Errorf("%w: ELF section %d outside the file", errExe, i)
			}
			r := exeRegion{int64(off), int64(size), addr, false}
			switch {
			case typ == 2:
				link := int64(binary.LittleEndian.Uint32(h[40:]))
				if binary.LittleEndian.Uint64(h[56:]) != 24 || link >= shnum {
					return nil, fmt.Errorf("%w: ELF symbol table", errExe)
				}
				l := b[int64(shoff)+link*64:]
				so, ss := binary.LittleEndian.Uint64(l[24:]), binary.LittleEndian.Uint64(l[32:])
				if so > uint64(len(b)) || ss > uint64(len(b))-so {
					return nil, fmt.Errorf("%w: ELF string table", errExe)
				}
				syms = append(syms, exeSyms{b[off : off+size], b[so : so+ss]})
				ptrs = append(ptrs, r)
			case flags&4 != 0 && addr != 0:
				r.code = true
				im.regions = append(im.regions, r)
			case flags&2 != 0:
				data = append(data, r)
				ptrs = append(ptrs, r)
			}
		}
	case len(b) >= 0x40 && string(b[:2]) == "MZ":
		pe := int64(binary.LittleEndian.Uint32(b[0x3c:]))
		if pe < 0x40 || pe+24 > int64(len(b)) || string(b[pe:pe+4]) != "PE\x00\x00" || binary.LittleEndian.Uint16(b[pe+4:]) != 0x8664 {
			return nil, fmt.Errorf("%w: PE signature or machine", errExe)
		}
		nsec, optSize := int64(binary.LittleEndian.Uint16(b[pe+6:])), int64(binary.LittleEndian.Uint16(b[pe+20:]))
		opt := pe + 24
		if optSize < 112 || opt+optSize > int64(len(b)) || binary.LittleEndian.Uint16(b[opt:]) != 0x20b || nsec > exeMaxSections {
			return nil, fmt.Errorf("%w: PE32+ optional header", errExe)
		}
		base := binary.LittleEndian.Uint64(b[opt+24:])
		st := opt + optSize
		if st+nsec*40 > int64(len(b)) {
			return nil, fmt.Errorf("%w: PE section table", errExe)
		}
		var secVA []uint64
		for i := int64(0); i < nsec; i++ {
			secVA = append(secVA, base+uint64(binary.LittleEndian.Uint32(b[st+i*40+12:])))
		}
		if symOff, nsym := int64(binary.LittleEndian.Uint32(b[pe+12:])), int64(binary.LittleEndian.Uint32(b[pe+16:])); symOff > 0 && nsym > 0 {
			if nsym > exeMaxUnits || symOff+nsym*18+4 > int64(len(b)) {
				return nil, fmt.Errorf("%w: COFF symbol table", errExe)
			}
			strs := b[symOff+nsym*18:]
			if n := int64(binary.LittleEndian.Uint32(strs)); n >= 4 && n <= int64(len(strs)) {
				strs = strs[:n]
			} else {
				strs = strs[:4]
			}
			pes := exeCOFF{b[symOff : symOff+nsym*18], strs, secVA}
			coff = &pes
			ptrs = append(ptrs, exeRegion{symOff, nsym * 18, 0, false})
		}
		for i := int64(0); i < nsec; i++ {
			h := b[st+i*40:]
			vsize, rva := uint64(binary.LittleEndian.Uint32(h[8:])), uint64(binary.LittleEndian.Uint32(h[12:]))
			rawSize, rawOff, ch := uint64(binary.LittleEndian.Uint32(h[16:])), uint64(binary.LittleEndian.Uint32(h[20:])), binary.LittleEndian.Uint32(h[36:])
			size := min(vsize, rawSize)
			if size == 0 {
				continue
			}
			if rawOff > uint64(len(b)) || size > uint64(len(b))-rawOff {
				return nil, fmt.Errorf("%w: PE section %d outside the file", errExe, i)
			}
			r := exeRegion{int64(rawOff), int64(size), base + rva, false}
			if ch&0x20000000 != 0 {
				r.code = true
				im.regions = append(im.regions, r)
			} else if ch&0x40 != 0 {
				data = append(data, r)
				ptrs = append(ptrs, r)
			}
		}
	default:
		return nil, fmt.Errorf("%w: not ELF or PE", errExe)
	}
	if len(im.regions) == 0 || len(im.regions) > exeMaxRegions {
		return nil, fmt.Errorf("%w: %d code regions", errExe, len(im.regions))
	}
	slices.SortFunc(im.regions, func(x, y exeRegion) int { return cmp.Compare(x.off, y.off) })
	for i := 1; i < len(im.regions); i++ {
		if im.regions[i].off < im.regions[i-1].off+im.regions[i-1].size {
			return nil, fmt.Errorf("%w: overlapping code regions", errExe)
		}
	}
	var err error
	found := false
	for _, d := range append(slices.Clone(data), im.regions...) {
		if im.units, err = ma419exePclntab(b[d.off:d.off+d.size], &im); err == nil {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("%w: no Go function table", errExe)
	}
	for _, st := range syms {
		im.units = append(im.units, exeSymUnits(st)...)
	}
	if coff != nil {
		im.units = append(im.units, coff.units()...)
	}
	im.units = ma419exeUniqueUnits(im.units)
	for _, p := range ptrs {
		p.off, p.size = (p.off+7)&^7, (p.off+p.size)&^7-(p.off+7)&^7
		if p.size > 0 {
			im.regions = append(im.regions, p)
		}
	}
	slices.SortFunc(im.regions, func(x, y exeRegion) int { return cmp.Compare(x.off, y.off) })
	for i := 1; i < len(im.regions); i++ {
		if im.regions[i].off < im.regions[i-1].off+im.regions[i-1].size {
			return nil, fmt.Errorf("%w: overlapping sections", errExe)
		}
	}
	if len(im.regions) > exeMaxRegions {
		return nil, fmt.Errorf("%w: %d regions", errExe, len(im.regions))
	}
	return &im, nil
}

func ma419exeUniqueUnits(us []exeUnit) []exeUnit {
	slices.SortFunc(us, func(a, b exeUnit) int { return cmp.Or(cmp.Compare(a.va, b.va), cmp.Compare(a.hash, b.hash)) })
	us = slices.Compact(us)
	at := map[uint32]uint64{}
	bad := map[uint32]bool{}
	byVA := map[uint64]bool{}
	for _, u := range us {
		if v, ok := at[u.hash]; ok && v != u.va {
			bad[u.hash] = true
		}
		at[u.hash] = u.va
	}
	return slices.DeleteFunc(us, func(u exeUnit) bool {
		if bad[u.hash] || byVA[u.va] {
			return true // a second name at one address keeps the first only
		}
		byVA[u.va] = true
		return false
	})
}

func ma419exePclntab(sec []byte, im *exeImage) ([]exeUnit, error) {
	for at := 0; at+72 <= len(sec); at += 8 {
		j := bytes.Index(sec[at:], []byte{0xff, 0xff, 0xff, 0x00, 0x00, 0x01, 0x08})
		if j < 1 {
			return nil, errExe
		}
		at += j - 1
		if at%8 != 0 || (sec[at] != 0xf0 && sec[at] != 0xf1) {
			at += 1
			at -= at % 8
			continue
		}
		u, err := ma419exeReadPcln(sec[at:], im)
		if err == nil {
			return u, nil
		}
	}
	return nil, errExe
}

func ma419exeReadPcln(p []byte, im *exeImage) ([]exeUnit, error) {
	u64 := func(o int) uint64 { return binary.LittleEndian.Uint64(p[o:]) }
	nfunc, text, nameOff, pclnOff := u64(8), u64(24), u64(32), u64(64)
	if nfunc == 0 || nfunc > exeMaxUnits || nameOff >= uint64(len(p)) || pclnOff >= uint64(len(p)) || pclnOff+(nfunc+1)*8 > uint64(len(p)) {
		return nil, errExe
	}
	inCode := func(va uint64) bool {
		for _, r := range im.regions {
			if va >= r.va && va-r.va < uint64(r.size) {
				return true
			}
		}
		return false
	}
	if text == 0 { // newer linkers leave textStart to the runtime: offsets are from the first code section
		text = slices.MinFunc(im.regions, func(a, b exeRegion) int { return cmp.Compare(a.va, b.va) }).va
	}
	if !inCode(text) {
		return nil, errExe
	}
	ft := p[pclnOff:]
	seen := map[uint32]int{}
	units := make([]exeUnit, 0, nfunc)
	prev := uint64(0)
	for i := uint64(0); i < nfunc; i++ {
		entry, fo := uint64(binary.LittleEndian.Uint32(ft[i*8:])), uint64(binary.LittleEndian.Uint32(ft[i*8+4:]))
		if i > 0 && entry < prev || pclnOff+fo+8 > uint64(len(p)) {
			return nil, errExe
		}
		prev = entry
		f := p[pclnOff+fo:]
		if uint64(binary.LittleEndian.Uint32(f)) != entry {
			return nil, errExe
		}
		no := int64(int32(binary.LittleEndian.Uint32(f[4:])))
		if no < 0 || nameOff+uint64(no) >= uint64(len(p)) {
			return nil, errExe
		}
		name := p[nameOff+uint64(no):]
		k := bytes.IndexByte(name[:min(len(name), 4096)], 0)
		if k < 0 {
			return nil, errExe
		}
		va := text + entry
		if !inCode(va) {
			return nil, errExe
		}
		h := exeFNV(name[:k])
		seen[h]++
		units = append(units, exeUnit{va, h})
	}
	_ = seen
	return units, nil
}

// exeRIPForm reports whether the ModRM byte at region index i (b holds region bytes from index base) begins a
// RIP-relative operand and how many immediate bytes follow the displacement. It reads only b[..i].
