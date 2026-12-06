package main

import (
	"encoding/binary"
	"io"
	"math/bits"
	"sort"
)

func read114Reference(ra io.ReaderAt, size, off int64, n int) ([]byte, error) {
	if off < 0 || n < 0 || off > size || int64(n) > size-off {
		return nil, repCLbad("read of %d bytes at %d outside the %d-byte file", n, off, size)
	}
	b := make([]byte, n)
	if _, err := ra.ReadAt(b, off); err != nil && !(err == io.EOF && n == len(b)) {
		return nil, err
	}
	return b, nil
}

// Port source: zeros3-z3/clrz3/file.go
// Parse validates the PE/CLI/metadata geometry of an assembly.
func parse114Reference(ra io.ReaderAt, size int64, lim repCLLimits) (*repCLFile, error) {
	lim.fill()
	f := &repCLFile{Size: size}
	dos, err := read114Reference(ra, size, 0, 0x40)
	if err != nil || dos[0] != 'M' || dos[1] != 'Z' {
		return nil, repCLbad("no DOS header")
	}
	pe := int64(repCLle32(dos[0x3c:]))
	hdr, err := read114Reference(ra, size, pe, 24)
	if err != nil || string(hdr[:4]) != "PE\x00\x00" {
		return nil, repCLbad("no PE signature")
	}
	f.Machine = repCLle16(hdr[4:])
	nsec := int(repCLle16(hdr[6:]))
	optSize := int64(repCLle16(hdr[20:]))
	if nsec == 0 || nsec > 96 {
		return nil, repCLbad("%d sections", nsec)
	}
	if optSize < 96 || optSize > 1024 {
		return nil, repCLbad("optional header of %d bytes", optSize)
	}
	opt, err := read114Reference(ra, size, pe+24, int(optSize))
	if err != nil {
		return nil, err
	}
	var dirOff int
	switch repCLle16(opt) {
	case 0x10b:
		dirOff = 96
	case 0x20b:
		f.PE32Plus = true
		dirOff = 112
	default:
		return nil, repCLbad("optional header magic %#x", repCLle16(opt))
	}
	f.SizeOfHeaders = int64(repCLle32(opt[60:]))
	nrva := int(repCLle32(opt[dirOff-4:]))
	if nrva > 16 || int64(dirOff+8*nrva) > optSize {
		return nil, repCLbad("%d data directories", nrva)
	}
	for i := 0; i < nrva; i++ {
		f.Dirs[i] = [2]uint32{repCLle32(opt[dirOff+8*i:]), repCLle32(opt[dirOff+8*i+4:])}
	}
	secOff := pe + 24 + optSize
	sh, err := read114Reference(ra, size, secOff, 40*nsec)
	if err != nil {
		return nil, err
	}
	for i := 0; i < nsec; i++ {
		b := sh[40*i:]
		name := string(b[:8])
		for j := 0; j < 8; j++ {
			if b[j] == 0 {
				name = string(b[:j])
				break
			}
		}
		s := repPESection{Name: name, VSize: repCLle32(b[8:]), RVA: repCLle32(b[12:]), RawSize: repCLle32(b[16:]), RawOff: repCLle32(b[20:]), Chr: repCLle32(b[36:])}
		if s.RawSize > 0 && (int64(s.RawOff) > size || int64(s.RawSize) > size-int64(s.RawOff)) {
			return nil, repCLbad("section %q outside the file", name)
		}
		f.Secs = append(f.Secs, s)
	}
	hdrEnd := secOff + int64(40*nsec)
	if f.SizeOfHeaders < hdrEnd || f.SizeOfHeaders > lim.MaxHdr || f.SizeOfHeaders > size {
		return nil, repCLbad("SizeOfHeaders %d", f.SizeOfHeaders)
	}
	for _, s := range f.Secs {
		if s.RawSize > 0 && int64(s.RawOff) < f.SizeOfHeaders {
			return nil, repCLunsup("section data inside the header area")
		}
	}
	if d := f.Dirs[4]; d[0] != 0 && d[1] != 0 {
		f.CertOff, f.CertSize = int64(d[0]), int64(d[1])
	}
	cliRVA, cliSize := f.Dirs[14][0], f.Dirs[14][1]
	if cliRVA == 0 || cliSize < 72 {
		return nil, repCLbad("no CLI header")
	}
	off, avail, ok := repPERVAOff(f.Secs, int(size), uint64(cliRVA))
	if !ok || avail < 72 {
		return nil, repCLbad("CLI header RVA %#x unmapped", cliRVA)
	}
	f.CLIOff = int64(off)
	cb, err := read114Reference(ra, size, f.CLIOff, 72)
	if err != nil {
		return nil, err
	}
	f.CLI = repCLCLIHeader{Cb: repCLle32(cb), Major: repCLle16(cb[4:]), Minor: repCLle16(cb[6:]), MetaRVA: repCLle32(cb[8:]), MetaSize: repCLle32(cb[12:]), Flags: repCLle32(cb[16:]),
		Entry: repCLle32(cb[20:]), ResRVA: repCLle32(cb[24:]), ResSize: repCLle32(cb[28:]), SNRVA: repCLle32(cb[32:]), SNSize: repCLle32(cb[36:]),
		VTableRVA: repCLle32(cb[48:]), VTableSize: repCLle32(cb[52:]), ManagedNativeRVA: repCLle32(cb[64:]), ManagedNS: repCLle32(cb[68:])}
	if f.CLI.Cb < 72 {
		return nil, repCLbad("CLI header cb %d", f.CLI.Cb)
	}
	moff, mavail, ok := repPERVAOff(f.Secs, int(size), uint64(f.CLI.MetaRVA))
	if !ok || int64(mavail) < int64(f.CLI.MetaSize) || f.CLI.MetaSize < 32 {
		return nil, repCLbad("metadata RVA %#x size %d unmapped", f.CLI.MetaRVA, f.CLI.MetaSize)
	}
	f.MetaOff = int64(moff)
	if err := f.parseRoot114Reference(ra, lim); err != nil {
		return nil, err
	}
	if err := f.parseTables114Reference(ra, lim); err != nil {
		return nil, err
	}
	f.Excised = []repCLRegion{{0, f.SizeOfHeaders}, {f.CLIOff, 72}}
	rootEnd := f.MetaOff + f.rootLen114Reference()
	f.Excised = append(f.Excised, repCLRegion{f.MetaOff, rootEnd - f.MetaOff}, repCLRegion{f.Tab.Off, f.TabData - f.Tab.Off})
	// the excised areas must be disjoint and ascending once sorted
	sortRegions114Reference(f.Excised)
	for i := 1; i < len(f.Excised); i++ {
		if f.Excised[i].Off < f.Excised[i-1].End() {
			return nil, repCLunsup("header regions overlap")
		}
	}
	return f, nil
}

// Port source: zeros3-z3/clrz3/file.go
func sortRegions114Reference(r []repCLRegion) {
	for i := 1; i < len(r); i++ {
		for j := i; j > 0 && r[j].Off < r[j-1].Off; j-- {
			r[j], r[j-1] = r[j-1], r[j]
		}
	}
}

// Port source: zeros3-z3/clrz3/file.go
// rootLen114Reference is the byte length of the metadata root plus the stream headers.
func (f *repCLFile) rootLen114Reference() int64 {
	end := int64(0)
	for _, s := range f.Streams {
		n := int64(len(s.Name)) + 1
		n = (n + 3) &^ 3
		if e := s.HdrOff + 8 + n - f.MetaOff; e > end {
			end = e
		}
	}
	return end
}

// Port source: zeros3-z3/clrz3/file.go
func (f *repCLFile) parseRoot114Reference(ra io.ReaderAt, lim repCLLimits) error {
	b, err := read114Reference(ra, f.Size, f.MetaOff, 16)
	if err != nil {
		return err
	}
	if repCLle32(b) != 0x424A5342 {
		return repCLbad("metadata signature %#x", repCLle32(b))
	}
	vlen := int64(repCLle32(b[12:]))
	if vlen > 256 || vlen%4 != 0 {
		return repCLbad("metadata version length %d", vlen)
	}
	vb, err := read114Reference(ra, f.Size, f.MetaOff+16, int(vlen)+4)
	if err != nil {
		return err
	}
	f.MetaVer = string(vb[:vlen])
	for i := 0; i < int(vlen); i++ {
		if vb[i] == 0 {
			f.MetaVer = string(vb[:i])
			break
		}
	}
	ns := int(repCLle16(vb[vlen+2:]))
	if ns > lim.MaxStreams {
		return repCLlimit("%d metadata streams", ns)
	}
	pos := f.MetaOff + 16 + vlen + 4
	for i := 0; i < ns; i++ {
		h, err := read114Reference(ra, f.Size, pos, 8)
		if err != nil {
			return err
		}
		off, sz := int64(repCLle32(h)), int64(repCLle32(h[4:]))
		nb, err := read114Reference(ra, f.Size, pos+8, int(min(36, f.Size-pos-8)))
		if err != nil {
			return err
		}
		n := 0
		for n < len(nb) && nb[n] != 0 {
			n++
		}
		if n == len(nb) || n > 32 {
			return repCLbad("stream name")
		}
		s := repCLStream{Name: string(nb[:n]), HdrOff: pos, Off: f.MetaOff + off, Size: sz}
		if off < 0 || sz < 0 || s.Off > f.Size || sz > f.Size-s.Off || off > int64(f.CLI.MetaSize) {
			return repCLbad("stream %q outside the file", s.Name)
		}
		f.Streams = append(f.Streams, s)
		pos += 8 + int64((n+1+3)&^3)
	}
	for i := range f.Streams {
		s := f.Streams[i]
		switch s.Name {
		case "#~", "#-":
			if f.TabKind != 0 {
				return repCLunsup("two table streams")
			}
			f.Tab, f.TabKind = s, s.Name[1]
		case "#Strings":
			f.Str, f.HasStr = s, true
		case "#US":
			f.US, f.HasUS = s, true
		case "#GUID":
			f.GUID, f.HasGUID = s, true
		case "#Blob":
			f.Blob, f.HasBlob = s, true
		}
	}
	if f.TabKind == 0 {
		return repCLbad("no table stream")
	}
	// streams must not overlap one another
	for i := range f.Streams {
		for j := i + 1; j < len(f.Streams); j++ {
			a, c := f.Streams[i], f.Streams[j]
			if a.Size > 0 && c.Size > 0 && a.Off < c.Off+c.Size && c.Off < a.Off+a.Size {
				return repCLunsup("overlapping streams %s %s", a.Name, c.Name)
			}
		}
	}
	return nil
}

// Port source: zeros3-z3/clrz3/file.go
func (f *repCLFile) parseTables114Reference(ra io.ReaderAt, lim repCLLimits) error {
	t := f.Tab
	if t.Size < 24 {
		return repCLbad("table stream of %d bytes", t.Size)
	}
	h, err := read114Reference(ra, f.Size, t.Off, 24)
	if err != nil {
		return err
	}
	f.HeapSizes = h[6]
	f.Valid = binary.LittleEndian.Uint64(h[8:])
	if f.HeapSizes&0x40 != 0 {
		return repCLunsup("extra data in the table stream header")
	}
	if f.Valid>>repCLNumTables != 0 {
		return repCLunsup("tables beyond %d (valid mask %#x)", repCLNumTables-1, f.Valid)
	}
	nv := bits.OnesCount64(f.Valid)
	hdrLen := int64(24 + 4*nv)
	if hdrLen > t.Size {
		return repCLbad("table row counts outside the stream")
	}
	rb, err := read114Reference(ra, f.Size, t.Off+24, 4*nv)
	if err != nil {
		return err
	}
	k := 0
	for i := 0; i < repCLNumTables; i++ {
		if f.Valid>>uint(i)&1 == 0 {
			continue
		}
		n := int64(repCLle32(rb[4*k:]))
		k++
		if n > lim.MaxRows {
			return repCLlimit("table %s has %d rows", repCLTableName(i), n)
		}
		f.Tables[i].Rows = uint32(n)
		if repCLisPtr(i) && n > 0 {
			f.HasPtr = true
		}
	}
	f.strW, f.guidW, f.blobW = 2, 2, 2
	if f.HeapSizes&1 != 0 {
		f.strW = 4
	}
	if f.HeapSizes&2 != 0 {
		f.guidW = 4
	}
	if f.HeapSizes&4 != 0 {
		f.blobW = 4
	}
	for i := 0; i < repCLNumTables; i++ {
		f.tabW[i] = 2
		if f.Tables[i].Rows >= 1<<16 {
			f.tabW[i] = 4
		}
	}
	for c := 0; c < repCLNumCoded; c++ {
		var mx uint32
		for _, tb := range repCLcoded[c].tabs {
			if tb >= 0 && f.Tables[tb].Rows > mx {
				mx = f.Tables[tb].Rows
			}
		}
		f.codedW[c] = 2
		if uint64(mx) >= 1<<uint(16-repCLcoded[c].bits) {
			f.codedW[c] = 4
		}
	}
	pos := t.Off + hdrLen
	f.TabData = pos
	for i := 0; i < repCLNumTables; i++ {
		tb := &f.Tables[i]
		o := 0
		for _, c := range repCLschema[i] {
			w := f.colWidth(c)
			tb.Cols = append(tb.Cols, repCLColLayout{o, w})
			o += w
		}
		tb.RowSize, tb.Off = o, pos
		if tb.Rows == 0 {
			continue
		}
		sz := uint64(tb.Rows) * uint64(o)
		if sz > uint64(t.Off+t.Size-pos) {
			return repCLbad("table %s of %d rows runs past the stream", repCLTableName(i), tb.Rows)
		}
		pos += int64(sz)
	}
	f.TabEnd = pos
	return nil
}

func body114Reference(f *repCLFile, h *repCLHeapView, bodies []repCLBodyInfo, localToken func(*repCLBodyInfo) uint32) {
	okTok := func(set uint8, v uint32, us bool) bool {
		if us {
			_, ok := h.USAt.get(v & 0xffffff)
			return ok
		}
		t, r, ok := repCLRowOf(set, v)
		return ok && (t < 0 || r <= f.Rows(t))
	}
	checked := make(map[int64]bool)
	for i := range bodies {
		b := &bodies[i]
		if b.Opaque {
			continue
		}
		if good, ok := checked[b.Body.Off]; ok {
			b.Opaque = !good
			continue
		}
		good := true
		if b.Body.LocalOff != 0 {
			good = okTok(repCLSetTokSig, localToken(b), false)
		}
		for _, t := range b.Body.Toks {
			switch t.Class {
			case repCLTkString:
				good = good && okTok(0, t.Val, true)
			case repCLTkMethod:
				good = good && okTok(repCLSetTokMethod, t.Val, false)
			case repCLTkField:
				good = good && okTok(repCLSetTokField, t.Val, false)
			case repCLTkType:
				good = good && okTok(repCLSetTokType, t.Val, false)
			case repCLTkSig:
				good = good && okTok(repCLSetTokSig, t.Val, false)
			default:
				good = good && okTok(repCLSetTokAny, t.Val, false)
			}
		}
		for _, cl := range b.Body.Clauses {
			if cl.TokOff != 0 {
				good = good && okTok(repCLSetTokType, cl.TokVal, false)
			}
		}
		checked[b.Body.Off] = good
		b.Opaque = !good
	}
	// a body must not lie inside a header region or partly overlap another body; methods that
	// share one body (same offset) are fine
	order := make([]int, 0, len(bodies))
	for i := range bodies {
		if !bodies[i].Opaque {
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return bodies[order[a]].Body.Off < bodies[order[b]].Body.Off })
	end, off := int64(0), int64(-1)
	for _, i := range order {
		b := &bodies[i]
		bad := false
		for _, r := range f.Excised {
			if b.Body.Off < r.End() && r.Off < b.Body.End {
				bad = true
			}
		}
		if b.Body.Off != off && b.Body.Off < end {
			bad = true
		}
		if bad {
			b.Opaque, b.Body = true, repCLBody{}
			continue
		}
		if b.Body.Off != off {
			off, end = b.Body.Off, b.Body.End
		}
	}
}
