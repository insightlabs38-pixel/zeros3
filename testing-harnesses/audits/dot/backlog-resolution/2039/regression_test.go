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
	"syscall"
	"testing"
	"time"
)

func cpu2024() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeDexPrivateIdentityExtended2039(t *testing.T) {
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
			for pair := 0; pair < 6; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					cpu := cpu2024()
					var out []byte
					for repeat := 0; repeat < 3; repeat++ {
						if arm == 0 {
							out, e = repDXDecodeStock2024(r.Meta, len(comps), get)
						} else {
							out, e = repDXDecodeFrom(r.Meta, len(comps), get)
						}
						must(e)
						if !bytes.Equal(out, raw) {
							t.Fatal("actual exact repetition")
						}
					}
					dt := cpu2024() - cpu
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
	w := &repDXWalked{StrOff: []uint32{2}, StrEnd: []uint32{4}}
	if _, e := repDXnewOffCoderBytes(nil, w, []byte{0}, 3); e == nil {
		t.Fatal("invalid private range accepted")
	}
}
func repDXDecodeStock2024(meta []byte, count int, get func(int) ([]byte, error)) ([]byte, error) {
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
