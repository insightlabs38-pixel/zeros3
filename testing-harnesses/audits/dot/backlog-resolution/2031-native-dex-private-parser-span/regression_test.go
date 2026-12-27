package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/adler32"
	"io"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu2031() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeDexPrivateSpan2031(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Version, File, Member, SHA256 string
		Bytes                         int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2023/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m) != 3 {
		t.Fatal("complete actual DEX histories")
	}
	for _, x := range m {
		t.Run(x.Version, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			must(e)
			if len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA256 {
				t.Fatal("official source member")
			}
			f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
			must(e)
			var comps [][]byte
			r, e := repDXEncodeAt(f, bytes.NewReader(raw), repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
			must(e)
			get := func(i int) ([]byte, error) { return comps[i], nil }
			h := sha256.New()
			for _, b := range comps {
				z := sha256.Sum256(b)
				h.Write(z[:])
			}
			t.Logf("actual source=%s bytes=%d components=%d metaSHA=%x componentSHA=%x", x.Version, len(raw), len(comps), sha256.Sum256(r.Meta), h.Sum(nil))
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					cpu := cpu2031()
					var out []byte
					if arm == 0 {
						out, e = repDXDecodeStock2031(r.Meta, len(comps), get)
					} else {
						out, e = repDXDecodeFrom(r.Meta, len(comps), get)
					}
					must(e)
					dt := cpu2031() - cpu
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					if !bytes.Equal(out, raw) {
						t.Fatal("actual complete reconstruction")
					}
					t.Logf("actual %s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d", x.Version, pair, arm, dt, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}

type traceDex2031 struct {
	b     []byte
	calls [][2]int64
	fail  bool
}

func (r *traceDex2031) ReadAt(p []byte, off int64) (int, error) {
	r.calls = append(r.calls, [2]int64{off, int64(len(p))})
	n, e := bytes.NewReader(r.b).ReadAt(p, off)
	if r.fail && off >= 65536 && n > 0 {
		return n - 1, io.ErrUnexpectedEOF
	}
	return n, e
}
func TestBacklogGenericDexSpanTrace2031(t *testing.T) {
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-study2023-inputs/v2.3.0-classes.dex")
	if e != nil {
		t.Fatal(e)
	}
	for _, fail := range []bool{false, true} {
		a, q := &traceDex2031{b: b, fail: fail}, &traceDex2031{b: b, fail: fail}
		old, new := &repDXwalkSource{r: a, size: int64(len(b)), lo: -1}, &repDXwalkSource{r: q, size: int64(len(b)), lo: -1}
		for _, r := range [][2]int64{{0, 8}, {11, 4}, {65530, 20}, {65536, 1}, {100000, 100000}, {123, 7}, {int64(len(b)) - 37, 37}} {
			x := bytes.Clone(old.spanStock2031(r[0], r[1]))
			y := new.span(r[0], r[1])
			if !bytes.Equal(x, y) {
				t.Fatal("generic exact bytes")
			}
		}
		if !slices.Equal(a.calls, q.calls) || (old.err == nil) != (new.err == nil) {
			t.Fatal("generic read/failure trace", a.calls, q.calls, old.err, new.err)
		}
	}
	p := repDXprivateSource(b)
	for _, r := range [][2]int64{{0, 9}, {65530, 20}, {100000, 100000}, {int64(len(b)) - 37, 37}} {
		if !bytes.Equal(p.span(r[0], r[1]), b[r[0]:r[0]+r[1]]) {
			t.Fatal("private exact span")
		}
	}
	p.span(int64(len(b)), 1)
	if p.err == nil {
		t.Fatal("private invalid span accepted")
	}
}

func repDXDecodeStock2031(meta []byte, count int, get func(int) ([]byte, error)) ([]byte, error) {
	if len(meta) > 16<<20 || count < 0 || count > 1<<16 || get == nil {
		return nil, fmt.Errorf("%w: representation metadata/groups", repDXErrLimit)
	}
	if len(meta) < len(repDXrepMagic)+2+repDXHeaderSize || string(meta[:4]) != repDXrepMagic {
		return nil, repDXbad("representation header")
	}
	flags, k0, auto := meta[4], int(meta[5]), 0
	if k0&0x80 != 0 {
		auto, k0 = k0&0x7f, 3
	}
	if k0 < 1 || k0 > 4 || auto > 100 {
		return nil, repDXbad("K0 %d", k0)
	}
	var raw [repDXHeaderSize]byte
	copy(raw[:], meta[6:6+repDXHeaderSize])
	mapb := meta[6+repDXHeaderSize:]
	size := int64(repDXle32(raw[32:]))
	if size > 32<<20 {
		return nil, fmt.Errorf("%w: output size", repDXErrLimit)
	}
	mOff := int64(repDXle32(raw[52:]))
	if size < repDXHeaderSize+int64(len(mapb)) || mOff < repDXHeaderSize || mOff+int64(len(mapb)) > size || len(mapb) < 16 {
		return nil, repDXbad("header/map geometry")
	}
	// the components must account for every byte of the file before anything is allocated
	var expectedStreams [repDXnumStream]int
	var checkedPayload, checkedBytes int64
	for i := 0; i < count; i++ {
		component, err := get(i)
		if err != nil {
			return nil, err
		}
		if len(component) > 16<<20 || int64(len(component)) > (128<<20)-checkedBytes {
			return nil, fmt.Errorf("%w: component bytes", repDXErrLimit)
		}
		checkedBytes += int64(len(component))
		payload, streams, err := repDXSplitComp(component)
		if err != nil {
			return nil, err
		}
		checkedPayload += int64(len(payload))
		for k, b := range streams {
			expectedStreams[k] += len(b)
		}
	}
	if checkedPayload != size-repDXHeaderSize-int64(len(mapb)) {
		return nil, repDXbad("payload is %d bytes, the header describes %d", checkedPayload, size-repDXHeaderSize-int64(len(mapb)))
	}
	buf := make([]byte, size)
	copy(buf, raw[:])
	copy(buf[mOff:], mapb)
	var streams [repDXnumStream][]byte
	for k, n := range expectedStreams {
		streams[k] = make([]byte, 0, n)
	}
	pos := int64(repDXHeaderSize)
	var plen, totalComp int64
	for i := 0; i < count; i++ {
		component, err := get(i)
		if err != nil {
			return nil, err
		}
		if len(component) > 16<<20 || int64(len(component)) > (128<<20)-totalComp {
			return nil, fmt.Errorf("%w: component bytes", repDXErrLimit)
		}
		totalComp += int64(len(component))
		p, ss, err := repDXSplitComp(component)
		if err != nil {
			return nil, err
		}
		plen += int64(len(p))
		if plen > size-repDXHeaderSize-int64(len(mapb)) {
			return nil, repDXbad("excess component payload")
		}
		for b := p; len(b) > 0; {
			if pos == mOff {
				pos += int64(len(mapb))
			}
			lim := size
			if pos < mOff {
				lim = mOff
			}
			n := copy(buf[pos:lim], b)
			pos += int64(n)
			b = b[n:]
		}
		for k := range ss {
			if len(ss[k]) > expectedStreams[k]-len(streams[k]) {
				return nil, repDXbad("component streams changed")
			}
			streams[k] = append(streams[k], ss[k]...)
		}
	}
	if plen != size-repDXHeaderSize-int64(len(mapb)) {
		return nil, repDXbad("payload is %d bytes, the header describes %d", plen, size-repDXHeaderSize-int64(len(mapb)))
	}
	for k, n := range expectedStreams {
		if len(streams[k]) != n {
			return nil, repDXbad("component streams changed")
		}
	}
	f, err := repDXParse(bytes.NewReader(buf), size, repDXLimits{})
	if err != nil {
		return nil, err
	}
	if err := repDXmanagedGeometry(f); err != nil {
		return nil, err
	}
	f.Lim.MaxSlots = 4 << 20
	slotCount := 0
	w, err := repDXWalkAtVisit(f, bytes.NewReader(buf), repDXWalkOpts{Masked: true, Offsets: true, Debug: true}, func(repDXSlot) error { slotCount++; return nil })
	if err != nil {
		return nil, err
	}
	slots := make([]repDXSlot, 0, slotCount)
	if _, err := repDXwalkAtVisit(f, bytes.NewReader(buf), repDXWalkOpts{Masked: true, Offsets: true, Debug: true}, func(s repDXSlot) error { slots = append(slots, s); return nil }, false); err != nil {
		return nil, err
	}
	w.Slots = slots
	// Offset identities are computed before restoration, over the immutable masked view.
	oc, err := repDXnewOffCoderAt(f, w, bytes.NewReader(buf), k0)
	if err != nil {
		return nil, err
	}
	osr := streams[repDXstreamOff]
	for i := range w.Slots {
		s := &w.Slots[i]
		if s.Space != repDXSpOffset {
			continue
		}
		var pos int64
		var err error
		if pos, osr, err = oc.get(s.Kind, osr); err != nil {
			return nil, err
		}
		s.Val = uint32(pos)
		if err := repDXputSlot(buf, s, s.Val); err != nil {
			return nil, err
		}
	}
	if len(osr) != 0 {
		return nil, repDXbad("trailing offset bytes")
	}
	// 2. index spaces in dependency order
	var tb repDXTables
	var pi [repDXnumSpaces]*repIXPrefixIndex
	var sr [repDXnumStream][]byte
	copy(sr[:], streams[:])
	resolve := func(sp repDXSpace) error {
		pi[sp] = repIXNewPrefixIndex(tb.ID[sp], repDXspaceK0(k0, auto, len(tb.ID[sp])))
		b := sr[repDXspaceOf(sp)]
		for i := range w.Slots {
			s := &w.Slots[i]
			if s.Space != sp {
				continue
			}
			v, rest, err := pi[sp].Get(b)
			if err != nil {
				return repDXidxErr(err)
			}
			b = rest
			s.Val = v
			if s.Enc != repDXEncDelta {
				if err := repDXputSlot(buf, s, v); err != nil {
					return err
				}
			}
		}
		if len(b) != 0 {
			return repDXbad("trailing %s reference bytes", sp)
		}
		return nil
	}
	if tb.ID[repDXSpString], err = repDXidentStringsAt(&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}, f, w); err != nil {
		return nil, err
	}
	if err := resolve(repDXSpString); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpType], err = repDXidentTypesAt(&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}, f, tb.ID[repDXSpString]); err != nil {
		return nil, err
	}
	if err := resolve(repDXSpType); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpProto], err = repDXidentProtosAt(&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}, f, tb.ID[repDXSpType]); err != nil {
		return nil, err
	}
	if err := resolve(repDXSpProto); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpField], err = repDXidentFieldsAt(&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}, f, tb.ID[repDXSpType], tb.ID[repDXSpString]); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpMethod], err = repDXidentMethodsAt(&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}, f, tb.ID[repDXSpType], tb.ID[repDXSpProto], tb.ID[repDXSpString]); err != nil {
		return nil, err
	}
	if err := resolve(repDXSpField); err != nil {
		return nil, err
	}
	if err := resolve(repDXSpMethod); err != nil {
		return nil, err
	}
	// 3. delta-coded members
	for i := range w.Slots {
		s := &w.Slots[i]
		if s.Enc != repDXEncDelta {
			continue
		}
		var prev uint32
		if s.Prev >= 0 {
			prev = w.Slots[s.Prev].Val
			if s.Val <= prev {
				return nil, repDXbad("class_data members not increasing")
			}
		}
		if err := repDXputSlot(buf, s, s.Val-prev); err != nil {
			return nil, err
		}
	}
	if flags&repDXflagAdler != 0 && adler32.Checksum(buf[12:]) != repDXle32(buf[8:]) {
		return nil, repDXbad("header checksum does not match the rebuilt file")
	}
	return buf, nil
}

func (s *repDXwalkSource) spanStock2031(off, n int64) []byte {
	if n < 0 || n > 2<<20 || off < 0 || off > s.size || n > s.size-off {
		if s.err == nil {
			s.err = fmt.Errorf("%w: source span %d+%d", repDXErrLimit, off, n)
		}
		// Parser call sites request fixed-width values or already-bounded instructions.
		// Invalid sizes cannot reach a slicing caller through the checked walker.
		return make([]byte, 4)
	}
	if n == 0 {
		return nil
	}
	if off >= s.lo && off+n <= s.lo+int64(len(s.buf)) {
		return s.buf[off-s.lo : off-s.lo+n]
	}
	if n > 64<<10 {
		b := make([]byte, n)
		s.read(b, off)
		return b
	}
	lo := off &^ int64((64<<10)-1)
	size := int64(64 << 10)
	if size > s.size-lo {
		size = s.size - lo
	}
	if off+n > lo+size {
		lo = off
		size = int64(64 << 10)
		if size > s.size-lo {
			size = s.size - lo
		}
	}
	if cap(s.buf) < int(size) {
		s.buf = make([]byte, size)
	} else {
		s.buf = s.buf[:size]
	}
	s.lo = lo
	s.read(s.buf, lo)
	return s.buf[off-lo : off-lo+n]
}
