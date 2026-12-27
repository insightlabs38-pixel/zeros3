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
	"sort"
	"syscall"
	"testing"
	"time"
)

func cpu2038() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogDexDenseOrdinals2038(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, n := range []int{0, 1, 127, 4096} {
		for _, dup := range []bool{false, true} {
			ids := make([]repIXIdentity, n)
			hs := make([]int, n)
			for i := range ids {
				j := i
				if dup {
					j = i % max(1, n/7)
				}
				ids[i] = sha256.Sum256([]byte(fmt.Sprint(j)))
				hs[i] = i
			}
			a, b := repIXNewClassIndex(hs, ids, 3), repIXNewClassIndexMode(hs, ids, 3, true)
			if a.Collisions() != b.Collisions() || a.Duplicates() != b.Duplicates() {
				t.Fatal("exact class counts")
			}
			for i := -1; i <= n; i++ {
				x, e := a.Put([]byte{9}, i)
				y, f := b.Put([]byte{9}, i)
				if fmt.Sprint(e) != fmt.Sprint(f) || !bytes.Equal(x, y) {
					t.Fatal("class token exact")
				}
				if e == nil {
					x1, r, e := a.Get(x[1:])
					y1, s, f := b.Get(y[1:])
					if e != nil || f != nil || x1 != i || y1 != i || len(r) != 0 || len(s) != 0 {
						t.Fatal("exact class inverse")
					}
				}
			}
		}
	}
	var m []struct {
		Version, File, Member, SHA256 string
		Bytes                         int
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2023/manifest.json")
	must(e)
	must(json.Unmarshal(raw, &m))
	if len(m) != 3 {
		t.Fatal("three official complete DEX")
	}
	for _, x := range m {
		t.Run(x.Version, func(t *testing.T) {
			orig, e := os.ReadFile(x.File)
			must(e)
			if len(orig) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(orig)) != x.SHA256 {
				t.Fatal("source identity")
			}
			f, e := repDXParse(bytes.NewReader(orig), int64(len(orig)), repDXLimits{MaxFile: 32 << 20})
			must(e)
			var count, repeat [repDXnumOffKinds]int
			var last [repDXnumOffKinds]uint32
			_, e = repDXWalkAtVisit(f, bytes.NewReader(orig), repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
				if s.Kind != repDXOffNone && s.Val != 0 {
					if count[s.Kind] > 0 && last[s.Kind] == s.Val {
						repeat[s.Kind]++
					}
					count[s.Kind]++
					last[s.Kind] = s.Val
				}
				return nil
			})
			must(e)
			t.Logf("actual per-kind count=%v immediate-repeat=%v", count, repeat)
			var meta []byte
			var sums [][32]byte
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					arm := (pair + j) % 2
					var comps [][]byte
					phases := map[string]int64{}
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := cpu2038()
					now := time.Now()
					cfg := repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }, Observe: func(name string) { phases[name] = cpu2038() - start }}
					var r *repDXRep
					if arm == 0 {
						r, e = repDXEncodeStock2038(f, bytes.NewReader(orig), cfg)
					} else {
						r, e = repDXEncodeAt(f, bytes.NewReader(orig), cfg)
					}
					must(e)
					cpu := cpu2038() - start
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					ids := make([][32]byte, len(comps))
					for i, body := range comps {
						ids[i] = sha256.Sum256(body)
					}
					if meta == nil {
						meta = bytes.Clone(r.Meta)
						sums = ids
					} else {
						if !bytes.Equal(meta, r.Meta) || len(ids) != len(sums) {
							t.Fatal("meta geometry")
						}
						for i, id := range ids {
							if id != sums[i] {
								t.Fatal("component exact")
							}
						}
					}
					restored, e := repDXDecode(r.Meta, comps)
					must(e)
					if !bytes.Equal(restored, orig) {
						t.Fatal("exact original")
					}
					t.Logf("actual %s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d components=%d meta=%x phases=%v", x.Version, pair, arm, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(comps), sha256.Sum256(meta), phases)
				}
			}
		})
	}
}
func repDXnewOffCoderStock2038(f *repDXFile, w *repDXWalked, masked io.ReaderAt, k0 int) (*repDXstreamOffCoder, error) {
	scratch := make([]byte, 64<<10)
	oc := &repDXstreamOffCoder{}
	type tab struct {
		list []int64
		cls  *repIXClassIndex
	}
	byType := map[uint16]*tab{}
	for k := repDXOffKind(1); k < repDXnumOffKinds; k++ {
		t := repDXOffTarget[k]
		tb := byType[t]
		if tb == nil {
			tb = &tab{}
			var end []int64
			for _, it := range w.Items {
				if it.Type == t {
					tb.list = append(tb.list, it.Off)
					end = append(end, it.Off+it.Len)
				}
			}
			if t == repDXTypeStringData {
				for i, o := range w.StrOff {
					tb.list = append(tb.list, int64(o))
					end = append(end, int64(w.StrEnd[i]))
				}
			}
			if !sort.SliceIsSorted(tb.list, func(i, j int) bool { return tb.list[i] < tb.list[j] }) {
				return nil, repDXbad("offset items not sorted")
			}
			hs := make([]int, len(tb.list))
			ids := make([]repDXIdentity, len(tb.list))
			for i, o := range tb.list {

				hs[i] = i
				h := sha256.New()
				h.Write([]byte{'O', byte(t), byte(t >> 8)})
				if _, err := io.CopyBuffer(h, io.NewSectionReader(masked, o, end[i]-o), scratch); err != nil {
					return nil, err
				}
				h.Sum(ids[i][:0])
			}
			tb.cls = repIXNewClassIndex(hs, ids, k0)
			byType[t] = tb
		}
		oc.kinds[k] = &repDXstreamOffKind{list: tb.list, seen: make([]uint64, (len(tb.list)+63)/64), prevNew: -1, cls: tb.cls}
	}
	return oc, nil
}

func repDXEncodeStock2038(f *repDXFile, r io.ReaderAt, cfg repDXStreamConfig) (*repDXRep, error) {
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
	oc, err := repDXnewOffCoderStock2038(f, w, masked, k0)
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
