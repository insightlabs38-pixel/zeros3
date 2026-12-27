package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2041() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogCLRComponentScratch2041(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Name, Group, SHA256 string
		Bytes               int
	}
	root := "/tmp/zs-resume/studies/2022"
	raw, e := os.ReadFile(filepath.Join(root, "data", "manifest.json"))
	must(e)
	must(json.Unmarshal(raw, &m))
	if len(m) != 6 {
		t.Fatal("six source releases")
	}
	for _, x := range m {
		t.Run(x.Name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(root, "data", x.Name+".dll"))
			must(e)
			if len(body) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != x.SHA256 {
				t.Fatal("source identity")
			}
			f, e := repCLParse(bytes.NewReader(body), int64(len(body)), repCLLimits{})
			must(e)
			var comps [][]byte
			r, e := repCLEncodeAt(f, bytes.NewReader(body), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
			must(e)
			h := sha256.New()
			for _, b := range comps {
				q := sha256.Sum256(b)
				h.Write(q[:])
			}
			t.Logf("actual source=%s bytes=%d comps=%d meta=%x components=%x", x.Name, len(body), len(comps), sha256.Sum256(r.Meta), h.Sum(nil))
			// Exact parser geometry and validation order, including actual truncations/trailing bytes.
			for i, b := range comps {
				var ls [repCLNumStreams]uint64
				var ss [repCLNumStreams][]byte
				cases := [][]byte{b}
				if i < 6 {
					for _, n := range []int{0, 1, 2, 4, 8, len(b) / 2, len(b) - 1} {
						if n >= 0 && n < len(b) {
							cases = append(cases, b[:n])
						}
					}
					cases = append(cases, append(bytes.Clone(b), 0))
				}
				for _, c := range cases {
					p, q, e := repIXSplitComp(c, repCLNumStreams)
					v, f := repIXSplitCompInto(c, ls[:], ss[:])
					if fmt.Sprint(e) != fmt.Sprint(f) || !bytes.Equal(p, v) {
						t.Fatal("exact split error/payload")
					}
					if e == nil {
						for k := range q {
							if !bytes.Equal(q[k], ss[k]) {
								t.Fatal("exact stream")
							}
						}
					}
					clear(ss[:])
				}
			}
			// Existing getter contract can reuse one physical backing array on every call.
			run := func(arm, fail int) ([]byte, []int, error) {
				var trace []int
				var scratch []byte
				get := func(i int) ([]byte, error) {
					trace = append(trace, i)
					if len(trace) == fail {
						return nil, io.ErrUnexpectedEOF
					}
					scratch = append(scratch[:0], comps[i]...)
					return scratch, nil
				}
				if arm == 0 {
					b, e := repCLDecodeStock2041(r.Meta, len(comps), get)
					return b, trace, e
				}
				b, e := repCLDecodeFrom(r.Meta, len(comps), get)
				return b, trace, e
			}
			for _, fail := range []int{0, 1, len(comps), len(comps) + 1, len(comps) * 2} {
				a, p, e := run(0, fail)
				b, q, f := run(1, fail)
				if fmt.Sprint(e) != fmt.Sprint(f) || !bytes.Equal(a, b) || fmt.Sprint(p) != fmt.Sprint(q) {
					t.Fatal("same reused getter and fault sequence")
				}
				if fail == 0 && !bytes.Equal(body, b) {
					t.Fatal("original reused getter")
				}
			}
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := cpu2041()
					now := time.Now()
					out, _, e := run(arm, 0)
					must(e)
					cpu := cpu2041() - start
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					if !bytes.Equal(out, body) {
						t.Fatal("exact native source")
					}
					t.Logf("actual %s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d", x.Name, pair, arm, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
func repCLDecodeStock2041(meta []byte, count int, get func(int) ([]byte, error)) ([]byte, error) {
	if len(meta) > 16<<20 || count < 0 || count > 1<<16 || get == nil {
		return nil, repCLlimit("representation metadata/groups")
	}
	if len(meta) < len(repCLrepMagic)+3 || string(meta[:4]) != repCLrepMagic {
		return nil, repCLbad("representation header")
	}
	k0, auto := int(meta[4]), int(meta[5])
	if k0 < 1 || k0 > 4 || auto > 100 {
		return nil, repCLbad("K0 %d auto %d", k0, auto)
	}
	p := meta[6:]
	rd := func() (uint64, error) {
		v, n := binary.Uvarint(p)
		if n <= 0 {
			return 0, repCLbad("meta header")
		}
		p = p[n:]
		return v, nil
	}
	size, err := rd()
	if err != nil {
		return nil, err
	}
	if size > 32<<20 {
		return nil, repCLlimit("representation output size")
	}
	nreg, err := rd()
	if err != nil {
		return nil, err
	}
	if nreg > 16 || size > 1<<31 {
		return nil, repCLbad("meta header")
	}
	regs := make([]repCLRegion, nreg)
	var exc int64
	for i := range regs {
		o, err := rd()
		if err != nil {
			return nil, err
		}
		l, err := rd()
		if err != nil {
			return nil, err
		}
		if o > size || l > size-o || (i > 0 && int64(o) < regs[i-1].End()) {
			return nil, repCLbad("meta region")
		}
		regs[i] = repCLRegion{int64(o), int64(l)}
		exc += int64(l)
	}
	if int64(len(p)) != exc {
		return nil, repCLbad("meta carries %d region bytes, expected %d", len(p), exc)
	}
	// Preflight payload geometry and exact stream capacity without retaining groups.
	var expectedStreams [repCLNumStreams]int
	var checkedPayload, checkedBytes int64
	for i := 0; i < count; i++ {
		component, err := get(i)
		if err != nil {
			return nil, err
		}
		if len(component) > 16<<20 || int64(len(component)) > (128<<20)-checkedBytes {
			return nil, repCLlimit("component bytes")
		}
		checkedBytes += int64(len(component))
		payload, streams, err := repIXSplitComp(component, repCLNumStreams)
		if err != nil {
			return nil, repCLidxErr(err)
		}
		checkedPayload += int64(len(payload))
		for k, b := range streams {
			expectedStreams[k] += len(b)
		}
	}
	if checkedPayload != int64(size)-exc {
		return nil, repCLbad("payload is %d bytes, the header describes %d", checkedPayload, int64(size)-exc)
	}
	buf := make([]byte, size)
	var in [repCLNumStreams][]byte
	for k, n := range expectedStreams {
		in[k] = make([]byte, 0, n)
	}
	tilePos, region, within := int64(0), 0, 0
	var plen, totalComp int64
	for i := 0; i < count; i++ {
		component, err := get(i)
		if err != nil {
			return nil, err
		}
		if len(component) > 16<<20 || int64(len(component)) > (128<<20)-totalComp {
			return nil, repCLlimit("component bytes")
		}
		totalComp += int64(len(component))
		part, streams, err := repIXSplitComp(component, repCLNumStreams)
		if err != nil {
			return nil, repCLidxErr(err)
		}
		plen += int64(len(part))
		if plen > int64(size)-exc {
			return nil, repCLbad("excess component payload")
		}
		for len(part) > 0 {
			if region < len(regs) && tilePos == regs[region].Off {
				r := regs[region]
				copy(buf[r.Off:r.End()], p[within:within+int(r.Len)])
				within += int(r.Len)
				tilePos = r.End()
				region++
				continue
			}
			end := int64(size)
			if region < len(regs) {
				end = regs[region].Off
			}
			n := int64(len(part))
			if n > end-tilePos {
				n = end - tilePos
			}
			if n <= 0 {
				return nil, repCLbad("payload/header tiling")
			}
			copy(buf[tilePos:tilePos+n], part[:n])
			part = part[n:]
			tilePos += n
		}
		for k := range streams {
			if len(streams[k]) > expectedStreams[k]-len(in[k]) {
				return nil, repCLbad("component streams changed")
			}
			in[k] = append(in[k], streams[k]...)
		}
	}
	if plen != int64(size)-exc {
		return nil, repCLbad("payload is %d bytes, the header describes %d", plen, int64(size)-exc)
	}
	for region < len(regs) && tilePos == regs[region].Off {
		r := regs[region]
		copy(buf[r.Off:r.End()], p[within:within+int(r.Len)])
		within += int(r.Len)
		tilePos = r.End()
		region++
	}
	for k, n := range expectedStreams {
		if len(in[k]) != n {
			return nil, repCLbad("component streams changed")
		}
	}
	if tilePos != int64(size) || region != len(regs) || within != len(p) {
		return nil, repCLbad("payload/header tiling")
	}
	f, err := repCLParse(bytes.NewReader(buf), int64(size), repCLLimits{})
	if err != nil {
		return nil, err
	}
	if len(f.Excised) != len(regs) {
		return nil, repCLbad("header regions differ")
	}
	for i := range regs {
		if f.Excised[i] != regs[i] {
			return nil, repCLbad("header regions differ")
		}
	}
	if f.TabKind != '~' || f.HasPtr || !f.HasStr || !f.HasBlob {
		return nil, repCLbad("unsupported structure in a representation")
	}
	c, err := repCLnewCtxDecode(f, buf, k0)
	if err != nil {
		return nil, err
	}
	c.Auto = auto
	slotCount, err := repCLtableSlotCount(f)
	if err != nil {
		return nil, err
	}
	slots, err := repCLcompactTableSlots(f, buf, make([]repCLSlot, 0, slotCount))
	if err != nil {
		return nil, err
	}

	// ---- L: layout state ------------------------------------------------------------------
	var ls []repCLlent
	for i := range slots {
		s := &slots[i]
		if s.Sp == repCLSpLayout {
			ls = append(ls, repCLlent{s.Off, 0, i})
		} else if s.Self >= 0 && s.Sp == repCLSpRow {
			ls = append(ls, repCLlent{s.Off, 1, i})
		}
	}
	for i, e := range c.Blobs {
		ls = append(ls, repCLlent{f.Blob.Off + int64(e.Off), 2, i})
	}
	ls = append(ls, repCLlent{f.Str.Off, 3, 0})
	repCLsortLents(ls)
	lv := make([]uint64, len(ls))
	lin := in[repCLStL]
	var extra []int
	for i := range ls {
		v, n := binary.Uvarint(lin)
		if n <= 0 {
			return nil, repCLbad("layout stream truncated")
		}
		lin = lin[n:]
		lv[i] = v
		if ls[i].kind == 3 { // suffix offsets of #Strings: v of them follow as deltas
			if v > uint64(len(c.str)) {
				return nil, repCLbad("%d string suffix offsets", v)
			}
			prev := 0
			for k := uint64(0); k < v; k++ {
				dv, n := binary.Uvarint(lin)
				if n <= 0 || dv > uint64(len(c.str)) {
					return nil, repCLbad("layout stream truncated")
				}
				lin = lin[n:]
				prev += int(dv)
				extra = append(extra, prev)
			}
		}
	}
	if err := c.SetStrExtra(extra); err != nil {
		return nil, err
	}
	if len(lin) != 0 {
		return nil, repCLbad("trailing layout bytes")
	}
	selfDone := map[int64]bool{}
	run := map[[2]uint8]uint32{}
	var prevA, curA, prevFR, prevRes int64
	for i, e := range ls {
		v := lv[i]
		switch e.kind {
		case 3:
			continue
		case 2:
			if v >= uint64(repCLnumBlobKinds) {
				return nil, repCLbad("blob mark %d", v)
			}
			c.Marks[e.slot] = byte(v)
		case 1:
			if v == 0 {
				continue
			}
			s := &slots[e.slot]
			row := int64(s.Row) - repCLunzz(v-1)
			if row < 1 || row > int64(f.Rows(int(s.Self))) {
				return nil, repCLbad("self reference to row %d", row)
			}
			cv, ok := repCLEncodeCoded(int(s.Set)-repCLSetCoded0, int(s.Self), uint32(row))
			if !ok || repCLwriteSlot(buf, s, cv) != nil {
				return nil, repCLbad("self reference does not fit")
			}
			selfDone[s.Off] = true
		default:
			s := &slots[e.slot]
			var val int64
			switch s.Lay {
			case repCLLList:
				k := [2]uint8{s.Table, s.Col}
				if _, ok := run[k]; !ok {
					run[k] = 1
				}
				val = int64(run[k])
				cd := repCLschema[s.Table][s.Col]
				end := uint64(f.Rows(cd.T)) + 1
				if uint64(run[k]) > end || v > end-uint64(run[k]) {
					return nil, repCLbad("child list count overflow")
				}
				run[k] += uint32(v)
			case repCLLNestedA:
				prevA += repCLunzz(v)
				curA, val = prevA, prevA
			case repCLLNestedB:
				val = curA - repCLunzz(v)
			case repCLLFieldRVA:
				prevFR += repCLunzz(v)
				val = prevFR
			case repCLLResOff:
				prevRes += repCLunzz(v)
				val = prevRes
			case repCLLRVA:
				continue // restored below, in row order, with the body layout
			}
			if val < 0 || val > 0xffffffff {
				return nil, repCLbad("layout value %d", val)
			}
			if err := repCLwriteSlot(buf, s, uint32(val)); err != nil {
				return nil, err
			}
		}
	}
	for k, v := range run {
		cd := repCLschema[k[0]][k[1]]
		if v != f.Rows(cd.T)+1 {
			return nil, repCLbad("child list of %s.%s ends at %d, expected %d", repCLTableName(int(k[0])), cd.Name, v, f.Rows(cd.T)+1)
		}
	}
	// method RVAs and body layout
	var bodies []repCLBodyInfo
	bodySource := &repCLclrSource{r: bytes.NewReader(buf), size: int64(len(buf)), lo: -1}
	bodyCache := make(map[int64]int)
	prevEnd := f.CLIOff + 72
	for i, e := range ls {
		if e.kind != 0 || slots[e.slot].Lay != repCLLRVA {
			continue
		}
		s := &slots[e.slot]
		code := lv[i]
		opaque, rc := code&1 != 0, code>>1
		var rva uint32
		switch {
		case rc == 1:
			rva = 0
		default:
			pred := int64(repCLbodyPred(f, buf, prevEnd))
			if rc >= 2 {
				pred += repCLunzz(rc - 2)
			}
			if pred < 1 || pred > 0xffffffff {
				return nil, repCLbad("method RVA %d", pred)
			}
			rva = uint32(pred)
		}
		if err := repCLwriteSlot(buf, s, rva); err != nil {
			return nil, err
		}
		if rva == 0 {
			continue
		}
		bi := repCLBodyInfo{Row: s.Row, Opaque: opaque}
		if !opaque {
			off, _, ok := f.RVAToOff(rva)
			if !ok {
				return nil, repCLbad("method RVA %#x unmapped", rva)
			}
			if cached, found := bodyCache[int64(off)]; found {
				bi.Body = bodies[cached].Body
			} else {
				bodySource.lo = -1
				bodySource.buf = bodySource.buf[:0]
				var parseErr error
				bi.Body, ok, parseErr = repCLparseBodyAt(bodySource, int64(off), false)
				if parseErr != nil {
					return nil, parseErr
				}
				if !ok {
					return nil, repCLbad("method body at %#x", rva)
				}
				bodyCache[int64(off)] = len(bodies)
			}

			prevEnd = bi.Body.End
		}
		if len(bodies) >= 1<<18 {
			return nil, repCLlimit("method layout count")
		}
		bodies = append(bodies, bi)
	}
	if err := c.BuildOwners(); err != nil {
		return nil, err
	}

	// Preallocate the bounded IL slot vector once rather than growing multiple
	// overlapping backing arrays during independent production proof.
	ilCount, err := repCLcompactBodySlotCount(bodies, 2<<20)
	if err != nil {
		return nil, err
	}
	// Apply the same aggregate slot budget as creation before signature-slot
	// allocation. Per-signature bounds alone do not bound the combined heap.
	capacity, err := repCLcountCompactSlots(f, buf, c.Blobs, c.Marks, bodies)
	if err != nil {
		return nil, err
	}
	blobSlots := repCLcompactBlobSlots(f, buf, c.Blobs, c.Marks, make([]repCLSlot, 0, capacity-slotCount-ilCount))

	// ---- reference stages -----------------------------------------------------------------
	pos := [repCLNumStreams][]byte{}
	copy(pos[:], in[:])
	take := func(all []repCLSlot, allBlobs bool, keep func(*repCLSlot) bool) error {
		for i := range all {
			s := &all[i]
			if s.Sp == repCLSpLayout || selfDone[s.Off] || !keep(s) {
				continue
			}
			v, rest, err := c.Get(pos[s.Stream], s, allBlobs)
			if err != nil {
				return repCLidxErr(err)
			}
			pos[s.Stream] = rest
			if err := repCLwriteSlot(buf, s, v); err != nil {
				return err
			}
		}
		return c.err
	}
	stream := func(st uint8) func(*repCLSlot) bool { return func(s *repCLSlot) bool { return s.Stream == st } }
	for _, g := range []struct {
		st     uint8
		tables []int
	}{{repCLStG0a, repCLstageG0a}, {repCLStG0b, repCLstageG0b}} {
		for _, t := range g.tables {
			tt, st := t, g.st
			if err := take(slots, false, func(s *repCLSlot) bool { return s.Stream == st && int(s.Table) == tt }); err != nil {
				return nil, err
			}
			if err := c.ComputeTable(t); err != nil {
				return nil, err
			}
		}
	}
	if err := take(blobSlots, true, func(*repCLSlot) bool { return true }); err != nil {
		return nil, err
	}
	c.SigReady()
	if err := take(slots, true, stream(repCLStG1)); err != nil {
		return nil, err
	}
	for _, t := range repCLstageG1 {
		if err := c.ComputeTable(t); err != nil {
			return nil, err
		}
	}
	for _, t := range repCLstageG2 {
		tt := t
		if err := take(slots, true, func(s *repCLSlot) bool { return s.Stream == repCLStG2 && int(s.Table) == tt }); err != nil {
			return nil, err
		}
		if repCLhasIdentity(t) {
			if err := c.ComputeTable(t); err != nil {
				return nil, err
			}
		}
	}
	if err := take(slots, true, stream(repCLStR)); err != nil {
		return nil, err
	}
	ilSlots, err := repCLcompactILSlotsAt(bodySource, bodies, make([]repCLSlot, 0, ilCount))
	if err != nil {
		return nil, err
	}
	if err := take(ilSlots, true, func(*repCLSlot) bool { return true }); err != nil {
		return nil, err
	}
	for st := range pos {
		if st != repCLStL && len(pos[st]) != 0 {
			return nil, repCLbad("%d unread bytes in stream %s", len(pos[st]), repCLStreamName[st])
		}
	}
	return buf, nil
}
