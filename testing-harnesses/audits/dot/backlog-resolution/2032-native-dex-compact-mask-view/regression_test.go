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

func cpu2032() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeDexCompactMask2032(t *testing.T) {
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
		t.Fatal("actual coverage")
	}
	for _, x := range m {
		t.Run(x.Version, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			must(e)
			if len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA256 {
				t.Fatal("official source member")
			}
			var wantMeta []byte
			var wantComps [][]byte
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					begin := time.Now()
					cpu := cpu2032()
					f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
					must(e)
					var comps [][]byte
					cfg := repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }}
					var r *repDXRep
					if arm == 0 {
						r, e = repDXEncodeStock2032(f, bytes.NewReader(raw), cfg)
					} else {
						r, e = repDXEncodeAt(f, bytes.NewReader(raw), cfg)
					}
					must(e)
					dt := cpu2032() - cpu
					wall := time.Since(begin)
					runtime.ReadMemStats(&z)
					if wantMeta == nil {
						wantMeta = bytes.Clone(r.Meta)
						wantComps = comps
					} else {
						if !bytes.Equal(wantMeta, r.Meta) || len(wantComps) != len(comps) {
							t.Fatal("native producer identity")
						}
						for i, b := range comps {
							if !bytes.Equal(b, wantComps[i]) {
								t.Fatal("component bytes changed", i)
							}
						}
					}
					out, e := repDXDecode(r.Meta, comps)
					must(e)
					if !bytes.Equal(out, raw) {
						t.Fatal("native exact whole")
					}
					t.Logf("actual %s pair=%d arm=%d components=%d cpu=%d wall=%d alloc=%d mallocs=%d metaSHA=%x", x.Version, pair, arm, len(comps), dt, wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, sha256.Sum256(r.Meta))
				}
			}
		})
	}
}

type compactTrace2032 struct {
	r     io.ReaderAt
	calls [][2]int64
	fail  bool
}

func (r *compactTrace2032) ReadAt(p []byte, off int64) (int, error) {
	r.calls = append(r.calls, [2]int64{off, int64(len(p))})
	n, e := r.r.ReadAt(p, off)
	if r.fail && off > 20 && n > 0 {
		return n - 1, io.ErrUnexpectedEOF
	}
	return n, e
}
func TestBacklogDexCompactMaskTrace2032(t *testing.T) {
	b := bytes.Repeat([]byte("actual trace"), 100)
	patches := []repIXPatch{{Off: 36, Len: 5, Bytes: [5]byte{0x81, 0x80, 0x80, 0x80, 0}}, {Off: 4, Len: 4, Bytes: [5]byte{1, 0, 0, 0}}, {Off: 22, Len: 2, Bytes: [5]byte{0x80, 0}}}
	var compact []repDXcompactMask
	for _, p := range patches {
		q, e := repDXcompactMaskOf(p.Off, p.Len, p.Bytes)
		if e != nil {
			t.Fatal(e)
		}
		compact = append(compact, q)
	}
	for _, fail := range []bool{false, true} {
		a, z := &compactTrace2032{r: bytes.NewReader(b), fail: fail}, &compactTrace2032{r: bytes.NewReader(b), fail: fail}
		old, e := repIXNewWindowView(a, int64(len(b)), []repIXSpan{{Off: 0, Len: 3}, {Off: 14, Len: 5}}, slices.Clone(patches))
		if e != nil {
			t.Fatal(e)
		}
		cur, e := repDXNewCompactView(z, int64(len(b)), []repIXSpan{{Off: 0, Len: 3}, {Off: 14, Len: 5}}, slices.Clone(compact))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range [][2]int{{0, 7}, {1, 43}, {20, 27}, {27, 6}, {100, 300}, {len(b) - 15, 20}} {
			p, q := make([]byte, r[1]), make([]byte, r[1])
			n, e := old.ReadAt(p, int64(r[0]))
			m, f := cur.ReadAt(q, int64(r[0]))
			if n != m || (e == nil) != (f == nil) || !bytes.Equal(p[:n], q[:m]) {
				t.Fatal("exact view/fault")
			}
		}
		if !slices.Equal(a.calls, z.calls) {
			t.Fatal("exact generic observation changed", a.calls, z.calls)
		}
	}
	if _, e := repDXcompactMaskOf(0, 1, [5]byte{0xff}); e == nil {
		t.Fatal("invalid mask byte")
	}
}
func repDXEncodeStock2032(f *repDXFile, r io.ReaderAt, cfg repDXStreamConfig) (*repDXRep, error) {
	if err := repDXmanagedGeometry(f); err != nil {
		return nil, err
	}
	data := &repDXwalkSource{r: r, size: f.Size, lo: -1}
	if cfg.Emit == nil {
		return nil, repDXbad("missing component sink")
	}
	spool, err := repIXNewRefSpool(cfg.TempDir, 256<<20)
	if err != nil {
		return nil, err
	}
	defer spool.Close()
	scratch := make([]byte, 64<<10)

	k0 := cfg.K0
	if k0 == 0 {
		k0 = 3
	}
	if k0 < 1 || k0 > 4 {
		return nil, fmt.Errorf("dexz3: K0 %d", k0)
	}
	if cfg.Auto < 0 || cfg.Auto > 100 || cfg.Auto > 0 && k0 != 3 {
		return nil, fmt.Errorf("%w: noncanonical automatic-prefix parameters", repDXErrUnsupported)
	}
	slotCount := 0
	w, err := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error {
		slotCount++
		if slotCount > 4<<20 {
			return fmt.Errorf("%w: patch count", repDXErrLimit)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if cfg.Observe != nil {
		cfg.Observe("walk")
	}
	// identities from the original
	var tb repDXTables
	if tb.ID[repDXSpString], err = repDXidentStringsAt(data, f, w); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpType], err = repDXidentTypesAt(data, f, tb.ID[repDXSpString]); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpProto], err = repDXidentProtosAt(data, f, tb.ID[repDXSpType]); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpField], err = repDXidentFieldsAt(data, f, tb.ID[repDXSpType], tb.ID[repDXSpString]); err != nil {
		return nil, err
	}
	if tb.ID[repDXSpMethod], err = repDXidentMethodsAt(data, f, tb.ID[repDXSpType], tb.ID[repDXSpProto], tb.ID[repDXSpString]); err != nil {
		return nil, err
	}
	for sp := repDXSpString; sp <= repDXSpMethod; sp++ {
		if err := repDXcheckUnique(sp, tb.ID[sp]); err != nil {
			return nil, err
		}
	}
	if cfg.Observe != nil {
		cfg.Observe("identities")
	}
	var pi [repDXnumSpaces]*repIXPrefixIndex
	var st repDXStats
	for sp := repDXSpString; sp <= repDXSpMethod; sp++ {
		pi[sp] = repIXNewPrefixIndex(tb.ID[sp], repDXspaceK0(k0, cfg.Auto, len(tb.ID[sp])))
		st.Collisions[sp] = pi[sp].Collisions()
	}
	if cfg.Observe != nil {
		cfg.Observe("prefixes")
	}
	// masked payload and per-slot reference bytes
	mOff, mLen := f.mapSpan()
	patches := make([]repIXPatch, slotCount)
	patchIndex := 0
	if _, err := repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		if patchIndex >= len(patches) {
			return repDXbad("source changed during analysis")
		}
		var b [5]byte
		local := s
		local.Off = 0
		repDXMaskSlot(b[:s.Len], &local)
		patches[patchIndex] = repIXPatch{Off: s.Off, Len: s.Len, Bytes: b}
		patchIndex++
		return nil
	}, false); err != nil {
		return nil, err
	}
	if patchIndex != len(patches) {
		return nil, repDXbad("source changed during analysis")
	}
	masked, err := repIXNewWindowView(r, f.Size, nil, patches)
	if err != nil {
		return nil, err
	}
	if cfg.Observe != nil {
		cfg.Observe("patches")
	}
	oc, err := repDXnewOffCoderAt(f, w, masked, k0)
	if err != nil {
		return nil, err
	}
	if cfg.Observe != nil {
		cfg.Observe("offsets")
	}
	payload, err := repIXNewWindowView(r, f.Size, []repIXSpan{{Off: 0, Len: repDXHeaderSize}, {Off: mOff, Len: mLen}}, patches)
	if err != nil {
		return nil, err
	}
	if _, err := repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(slot repDXSlot) error {
		s := &slot
		pos := int(s.Off) - repDXHeaderSize
		if s.Off >= mOff+mLen {
			pos -= int(mLen)
		} else if s.Off+int64(s.Len) > mOff {
			return repDXbad("slot overlaps the map list")
		}
		st.Slots[s.Space]++
		var b []byte
		var stream int
		if s.Space == repDXSpOffset {
			stream = repDXstreamOff
			if b, err = oc.put(s.Kind, int64(s.Val)); err != nil {
				return err
			}
		} else {
			stream = repDXspaceOf(s.Space)
			if b, err = pi[s.Space].Put(nil, s.Val); err != nil {
				return err
			}
		}
		st.StreamLen[stream] += len(b)
		if err := spool.Append(int64(pos), uint8(stream), 0, b); err != nil {
			return err
		}
		return nil
	}, false); err != nil {
		return nil, err
	}
	if data.err != nil {
		return nil, data.err
	}
	if cfg.Observe != nil {
		cfg.Observe("references")
	}
	st.Payload = int(payload.Size())
	secs := f.Sections(w, true)
	if err := spool.Rewind(); err != nil {
		return nil, err
	}
	ref, readErr := spool.Next()
	if readErr != nil && readErr != io.EOF {
		return nil, readErr
	}
	for si := range secs {
		sc := &secs[si]
		sc.Hash = make([]uint64, len(sc.Items))
		for i, st := range sc.Items {
			end := sc.End
			if i+1 < len(sc.Items) {
				end = sc.Items[i+1]
			}
			h, err := repIXFNVRange(payload, int64(st), int64(end), scratch)
			if err != nil {
				return nil, err
			}
			for readErr == nil && ref.Pos < int64(st) {
				ref, readErr = spool.Next()
			}
			for readErr == nil && ref.Pos < int64(end) {
				h = repIXFNV64(h^uint64(ref.Stream), ref.Bytes)
				ref, readErr = spool.Next()
			}
			if readErr != nil && readErr != io.EOF {
				return nil, readErr
			}
			sc.Hash[i] = h
		}
	}
	if cfg.Observe != nil {
		cfg.Observe("hashes")
	}
	var cuts []int
	if cfg.Cut != nil {
		cuts, err = cfg.Cut(payload, secs)
		if err != nil {
			return nil, err
		}
	}
	if len(cuts) == 0 || cuts[len(cuts)-1] != int(payload.Size()) {
		cuts = append(cuts, int(payload.Size()))
	}
	// components
	rep := &repDXRep{Stats: st, Cuts: cuts, Secs: secs}
	if err := spool.Rewind(); err != nil {
		return nil, err
	}
	ref, readErr = spool.Next()
	if readErr != nil && readErr != io.EOF {
		return nil, readErr
	}
	start := 0
	for _, end := range cuts {
		if end < start || end > int(payload.Size()) {
			return nil, fmt.Errorf("dexz3: bad cut %d", end)
		}
		if end-start > 16<<20 {
			return nil, repDXbad("component payload limit")
		}
		refBytes := 0
		var streams [repDXnumStream][]byte
		for readErr == nil && ref.Pos < int64(end) {
			if len(ref.Bytes) > (16<<20)-(end-start)-refBytes-128 {
				return nil, repDXbad("component references limit")
			}
			refBytes += len(ref.Bytes)
			streams[ref.Stream] = append(streams[ref.Stream], ref.Bytes...)
			ref, readErr = spool.Next()
		}
		if readErr != nil && readErr != io.EOF {
			return nil, readErr
		}
		if end-start > 16<<20 {
			return nil, repDXbad("component payload limit")
		}
		p := make([]byte, end-start)
		if _, err := payload.ReadAt(p, int64(start)); err != nil {
			return nil, err
		}
		component := repIXPackComp(p, streams[:])
		if len(component) > 16<<20 {
			return nil, repDXbad("component limit")
		}
		if err := cfg.Emit(component); err != nil {
			return nil, err
		}
		rep.Stats.Comps++
		start = end
	}

	if cfg.Observe != nil {
		cfg.Observe("emitted")
	}
	// meta; Adler is streamed independently, preserving the original flag.
	var flags byte
	ad := adler32.New()
	if _, err := io.CopyBuffer(ad, io.NewSectionReader(r, 12, f.Size-12), scratch); err != nil {
		return nil, err
	}
	if ad.Sum32() == f.Hdr.Checksum {
		flags |= repDXflagAdler
	}
	kb := byte(k0)
	if cfg.Auto > 0 {
		kb = 0x80 | byte(cfg.Auto)
	}
	m := append([]byte(repDXrepMagic), flags, kb)
	m = append(m, f.Raw[:]...)
	mapb := make([]byte, mLen)
	if _, err := r.ReadAt(mapb, mOff); err != nil {
		return nil, err
	}
	m = append(m, mapb...)
	rep.Meta = m
	// Sink output is untrusted until the caller performs the independent full proof.
	return rep, nil
}

// Port source: zeros3-z3/dexz3/stream.go
