package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

// df131OldDecode is the decoder of xdDecodeFrameWith before DF131, verbatim: the oracle of xdLowerFrame.
func df131OldDecode(h *xdHeader, i int, payload []byte, dict func([]xdDictSeg) ([]byte, error)) ([]xdOp, error) {
	f := h.frames[i]
	if int64(len(payload)) != f.plen || !xdModeValid(h.ver, f.mode) {
		return nil, errDelta
	}
	prog := payload
	if f.mode&(xdModeDeflate|xdModeLZRC) != 0 {
		var d []byte
		if f.mode&xdModeDict != 0 {
			segs, rest, err := xdParseDictDesc(h, payload)
			if err != nil || dict == nil {
				return nil, errDelta
			}
			if d, err = dict(segs); err != nil {
				return nil, err
			}
			var n int64
			for _, s := range segs {
				n += s.n
			}
			if int64(len(d)) != n {
				return nil, errDelta
			}
			payload = rest
		}
		var err error
		limit := min(8*f.span+(64<<10), xdMaxProgram)
		if f.mode&xdModeLZRC != 0 {
			prog, err = xdLZRCDecode(payload, d, limit)
		} else {
			prog, err = xdInflateDict(payload, d, limit)
		}
		if err != nil {
			return nil, err
		}
	}
	var lits, res []byte
	pos := 0
	section := func() ([]byte, bool) {
		n, w := binary.Uvarint(prog[pos:])
		if w <= 0 || n > uint64(len(prog)-pos-w) {
			return nil, false
		}
		b := prog[pos+w : pos+w+int(n)]
		pos += w + int(n)
		return b, true
	}
	if f.mode&xdModeResid != 0 {
		var ok bool
		if res, ok = section(); !ok {
			return nil, errDelta
		}
	}
	if f.mode&xdModeSplit != 0 {
		var ok bool
		if lits, ok = section(); !ok {
			return nil, errDelta
		}
	}
	var shift [xdMaxBases]int64
	// Sized once (DF106): appending 80-byte operations one at a time reallocated and cleared the slice
	// O(log n) times per frame, a third of a warm-chunk 4 KiB read; the decoded frame also kept up to 2x
	// the memory xdFrameBytes charges for it.
	ops := make([]xdOp, 0, xdCountOps(prog[pos:], f.mode&xdModeSplit != 0))
	tpos := f.tpos
	for pos < len(prog) {
		tag := prog[pos]
		pos++
		n, w := binary.Uvarint(prog[pos:])
		if w <= 0 {
			return nil, errDelta
		}
		pos += w
		switch {
		case tag == 0:
			if n == 0 {
				return nil, errDelta
			}
			var lit []byte
			if f.mode&xdModeSplit != 0 {
				if n > uint64(len(lits)) {
					return nil, errDelta
				}
				lit, lits = lits[:n], lits[n:]
			} else {
				if n > uint64(len(prog)-pos) {
					return nil, errDelta
				}
				lit = prog[pos : pos+int(n)]
				pos += int(n)
			}
			ops = append(ops, xdOp{tpos: tpos, n: int64(n), base: -1, lit: lit})
			tpos += int64(n)
		case tag == 1 || tag == 2 && f.mode&xdModeShift != 0 || tag == 3 && f.mode&xdModeResid != 0:
			bi := n
			v, w := binary.Uvarint(prog[pos:])
			if w <= 0 {
				return nil, errDelta
			}
			pos += w
			ln, w := binary.Uvarint(prog[pos:])
			if w <= 0 || ln == 0 || ln > uint64(xdMaxObject) || bi >= uint64(len(h.bases)) {
				return nil, errDelta
			}
			pos += w
			off := v
			if tag >= 2 {
				if v>>1 > uint64(2*xdMaxObject) {
					return nil, errDelta
				}
				o := tpos + shift[bi] + int64(v>>1)
				if v&1 != 0 {
					o = tpos + shift[bi] - int64(v>>1) - 1
				}
				if o < 0 {
					return nil, errDelta
				}
				off = uint64(o)
			}
			if off > uint64(h.bases[bi].Size) || ln > uint64(h.bases[bi].Size)-off {
				return nil, errDelta
			}
			shift[bi] = int64(off) - tpos
			op := xdOp{tpos: tpos, n: int64(ln), base: int(bi), off: int64(off)}
			if tag == 3 {
				if ln > uint64(len(res)) {
					return nil, errDelta
				}
				op.res, res = res[:ln], res[ln:]
			}
			ops = append(ops, op)
			tpos += int64(ln)
		default:
			return nil, errDelta
		}
		if len(ops) > xdMaxOps {
			return nil, errDelta
		}
	}
	if tpos != f.tpos+f.span || len(lits) != 0 || len(res) != 0 {
		return nil, errDelta
	}
	return ops, nil
}

// TestDF131LowerMatchesDecoder: on real frames of every mode, damaged ones included, the lowering accepts what the
// old decoder accepted and gives the same operations.
func TestDF131LowerMatchesDecoder(t *testing.T) {
	r := rand.New(rand.NewPCG(131, 1))
	ok, bad := 0, 0
	for _, d := range df42Deltas(t, df42Lab(t)) {
		for i, f := range d.hdr.frames {
			buf := make([]byte, f.plen)
			mustOK(t, d.blobFull(buf, f.poff))
			for k := range 60 {
				b := bytes.Clone(buf)
				h := d.hdr
				if k > 0 {
					b[r.IntN(len(b))] ^= byte(1 << r.IntN(8))
				}
				if a, c := df131Same(t, &h, i, b, d.dict); a {
					ok++
				} else if c {
					bad++
				}
			}
		}
	}
	if ok == 0 || bad == 0 {
		t.Fatalf("accepted %d, refused %d", ok, bad)
	}
	t.Logf("accepted %d, refused %d", ok, bad)
}

func df131Same(t *testing.T, h *xdHeader, i int, b []byte, dict func([]xdDictSeg) ([]byte, error)) (accepted, refused bool) {
	t.Helper()
	want, werr := df131OldDecode(h, i, b, dict)
	got, gerr := xdDecodeFrameWith(h, i, b, dict)
	if (werr == nil) != (gerr == nil) || len(got) != len(want) {
		t.Fatalf("frame %d: old %d ops %v, new %d ops %v", i, len(want), werr, len(got), gerr)
	}
	for k, o := range got {
		w := want[k]
		if o.tpos != w.tpos || o.n != w.n || o.base != w.base || w.base >= 0 && o.off != w.off || !bytes.Equal(o.lit, w.lit) || !bytes.Equal(o.res, w.res) {
			t.Fatalf("frame %d op %d: %+v, want %+v", i, k, o, w)
		}
	}
	return werr == nil, werr != nil
}

// FuzzDF131Lower: uncoded programs of every flag set, arbitrary bytes.
func FuzzDF131Lower(f *testing.F) {
	f.Add(byte(0), uint16(9), []byte{0, 3, 'a', 'b', 'c', 1, 0, 5, 6})
	f.Add(byte(xdModeSplit|xdModeShift), uint16(7), []byte{2, 'x', 'y', 0, 2, 2, 1, 4, 5})
	f.Add(byte(xdModeResid|xdModeSplit|xdModeShift), uint16(8), []byte{4, 1, 2, 3, 4, 0, 3, 0, 0, 4, 2, 0, 3, 4})
	f.Fuzz(func(t *testing.T, mode byte, span uint16, prog []byte) {
		h := &xdHeader{ver: xdVersionLZRC, size: int64(span) + 100, bases: []xdBaseRef{{Size: 1000}, {Size: 77}},
			frames: []xdFrame{{tpos: 100, span: int64(span), mode: mode & (xdModeSplit | xdModeShift | xdModeResid), plen: int64(len(prog))}}}
		if span == 0 {
			return // the header parser refuses it
		}
		df131Same(t, h, 0, prog, nil)
	})
}

// TestDF131WindowRuns: random overlapping ranges by concurrent readers through one window cache, small enough to evict,
// some reads failing: every range is exact or fails by its own read, neighbouring missing windows are read in one
// call, and nothing stays in flight.
func TestDF131WindowRuns(t *testing.T) {
	want := genRandomBytes(131, 1<<20+777)
	size := int64(len(want))
	c := newWinCache(winShards * 4 * winSize)
	var calls atomic.Int64
	read := func(off, n int64, w io.Writer) error {
		calls.Add(1)
		_, err := w.Write(want[off : off+n])
		return err
	}
	get := func(off, n int64, read func(off, n int64, w io.Writer) error) ([]byte, error) {
		var b bytes.Buffer
		err := winRangeReader(c, [32]byte{1}, size, off, n, 0, read)(&b)
		return b.Bytes(), err
	}
	for i, wantCalls := range []int64{1, 1, 0} { // first touch, one decode of nine windows, hits
		calls.Store(0)
		got, err := get(winSize/2, 8*winSize, read)
		mustOK(t, err)
		if !bytes.Equal(got, want[winSize/2:winSize/2+8*winSize]) || calls.Load() != wantCalls {
			t.Fatalf("read %d: %d calls, want %d", i, calls.Load(), wantCalls)
		}
	}
	fail := errors.New("cancelled")
	var wg sync.WaitGroup
	var failed atomic.Int64
	for g := range 8 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(131, uint64(g)))
			for k := range 400 {
				off := r.Int64N(size)
				n := 1 + r.Int64N(min(size-off, 10*winSize))
				rd := read
				if g == 0 && k%2 == 0 {
					rd = func(off, n int64, w io.Writer) error {
						w.Write(want[off : off+n/2])
						return fail
					}
				}
				got, err := get(off, n, rd)
				if err != nil && g == 0 && errors.Is(err, fail) {
					failed.Add(1)
					continue
				}
				if err != nil || !bytes.Equal(got, want[off:off+n]) {
					t.Errorf("reader %d [%d,+%d): %v, %d bytes", g, off, n, err, len(got))
					return
				}
			}
		})
	}
	wg.Wait()
	if failed.Load() == 0 || c.st.evict.Load() == 0 || c.st.hits.Load() == 0 {
		t.Fatalf("failed %d, evicted %d, hits %d", failed.Load(), c.st.evict.Load(), c.st.hits.Load())
	}
	for i := range c.sh {
		if n := len(c.sh[i].flights); n != 0 || c.sh[i].tot > c.budget/winShards {
			t.Fatalf("shard %d: %d flights, %d bytes", i, n, c.sh[i].tot)
		}
	}
}

// TestDF131Windows: with the default settings a repeated range of a ZN7 body comes from windows (of a delta over a ZIP:
// TestDF107ZipSeekFeature); background reads and verification do not use them, and a purge point drops them.
func TestDF131Windows(t *testing.T) {
	l, vs := df110History(t)
	rep, err := l.s.AuthorityOptimize(t.Context(), df110ZN7Policy(false))
	if err != nil || rep.Failed != 0 || zn7Containers(t, l.s) == 0 {
		t.Fatalf("optimize: %v, %d containers", err, zn7Containers(t, l.s))
	}
	if l.s.win.Load() == nil {
		t.Fatal("no window cache by default")
	}
	df110Versions(t, l, vs)
	df110Versions(t, l, vs)
	st := l.s.WindowCacheStats()
	df110Versions(t, l, vs)
	if st2 := l.s.WindowCacheStats(); st2.Hits <= st.Hits || st2.Misses > st.Misses || st2.Bytes == 0 || st2.Bytes > winDefaultBytes {
		t.Fatalf("no reuse: %+v then %+v", st, st2)
	}
	l.verifyOK("windows cached") // drops them first
	if st := l.s.WindowCacheStats(); st.Bytes != 0 || st.Hits+st.Misses+st.Bypass != 0 {
		t.Fatalf("verification left or used windows: %+v", st)
	}
	df110Versions(t, l, vs)
	df110Versions(t, l, vs)
	st = l.s.WindowCacheStats()
	for _, v := range df131Bodies(t, l.s) {
		rd, err := l.s.authOpenServedFor(v, [32]byte{}, byteRange{100, 5000}, true)
		mustOK(t, err)
		if rd != nil {
			for err = nil; err == nil; {
				_, err = rd.next()
			}
			rd.close()
		}
	}
	if st2 := l.s.WindowCacheStats(); st2.Hits != st.Hits || st2.Misses != st.Misses || st2.Bypass != st.Bypass {
		t.Fatalf("a background reader used windows: %+v then %+v", st, st2)
	}
	old := l.s.win.Load()
	l.s.purgeServingCaches()
	if l.s.win.Load() == old || l.s.WindowCacheStats().Bytes != 0 {
		t.Fatal("a purge point kept windows")
	}
	df110Versions(t, l, vs)
}

// df131Bodies lists the live manifests whose content has a delta record.
func df131Bodies(t *testing.T, s *Store) (out []manifestV1) {
	mustOK(t, s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil {
			return err
		}
		if rec, err := s.authLoad(sha); err == nil && rec != nil && rec.Form == authFormDelta {
			out = append(out, lm.man)
		}
		return nil
	}))
	if len(out) == 0 {
		t.Fatal("no delta bodies")
	}
	return out
}

// TestDF131ImportedReconstruction crosses the group's mechanisms: versions arrive in a packed import and, one, by an
// upload into a rooted pack (DF130), are optimized into deltas, lose their sources to reclamation, and are read by ranges on both sides of the
// window threshold while a second pass and a repack run over the same store.
func TestDF131ImportedReconstruction(t *testing.T) {
	useProductionLayout(t)
	bodies := map[string][]byte{}
	v := genRandomBytes(131, 1600<<10)
	for i := range 4 {
		bodies[fmt.Sprintf("h/%d", i)] = v
		v = authVersion(v, uint64(i))
	}
	src, snap := bundleFixture(t, bodies)
	path, _ := bundleExportT(t, src, snap, true)
	l := &authLab{t: t, dir: filepath.Join(t.TempDir(), "imported"), want: bodies}
	bundleImportT(t, l.dir, path)
	bundleRestoreCheckTo(t, l.dir, snap, "b", bodies)
	imported := df130Packs(t, l.dir)
	if len(imported) == 0 || len(casLooseChunksNoVerify(l.dir)) != 0 {
		t.Fatalf("the import wrote %d packs, %d loose chunks", len(imported), len(casLooseChunksNoVerify(l.dir)))
	}
	online := func() {
		l.close()
		s, err := openStoreWith(l.dir, true, true, true)
		mustOK(t, err)
		l.s = s
	}
	online()
	t.Cleanup(l.close)
	bodies["h/4"] = v
	df130Put(t, l.s, "h/4", v)
	if packs := df130Packs(t, l.dir); !slices.ContainsFunc(packs, func(p string) bool { return df130Rooted(t, p) }) {
		t.Fatalf("no rooted pack among %d", len(packs))
	}
	mustOK(t, l.s.deleteSnapshot(snap)) // it pins the chunk form of every version
	if rep := l.optimize(OptimizePolicy{Apply: true}); rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	df131Bodies(t, l.s)
	l.exact("optimized")
	l.reclaim()
	l.verifyOK("reclaimed")
	df131Bodies(t, l.s)
	ranges := func(seed uint64, n int) error {
		r := rand.New(rand.NewPCG(131, seed))
		for range n {
			key := fmt.Sprintf("h/%d", r.IntN(5))
			want := bodies[key]
			k := []int64{4 << 10, authLongMin - 1, authLongMin, 700 << 10, int64(len(want))}[r.IntN(5)]
			off := r.Int64N(int64(len(want)) - k + 1)
			if _, _, got, err := l.s.GetObjectRange("b", key, byteRange{off, off + k - 1}); err != nil || !bytes.Equal(got, want[off:off+k]) {
				return fmt.Errorf("%s [%d,+%d): %v", key, off, k, err)
			}
		}
		return nil
	}
	online()
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			if err := ranges(uint64(g), 60); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Go(func() {
		if _, err := l.s.AuthorityOptimize(t.Context(), b6Policy(OptimizePolicy{Apply: true})); err != nil {
			t.Error(err)
		}
		if _, err := l.s.maintainOnline(t.Context(), defaultMaintOptions()); err != nil {
			t.Error(err)
		}
	})
	wg.Wait()
	df127Idle(t)
	l.reclaim()
	l.exact("reclaimed again")
	l.verifyOK("end")
}

// TestDF131PlanAfterRetirement: the plan cache of one pass (candidates, programs, chunk prices, read prices) names
// versions that are deleted and reclaimed before the next pass, in a new process, plans their successors. Nothing the
// cache says may survive its source: every pass applies cleanly and every read is exact, those of windows and
// programs cached before included.
func TestDF131PlanAfterRetirement(t *testing.T) {
	l := newAuthLab(t)
	v := slices.Concat(b5Text(132, 700<<10), genRandomBytes(132, 500<<10))
	for i := range 4 {
		l.put(fmt.Sprintf("h/%d", i), v)
		v = authVersion(v, uint64(40+i))
	}
	for round := range 3 {
		rep := l.optimize(OptimizePolicy{Apply: true})
		if rep.Failed != 0 || round == 0 && rep.Applied == 0 {
			t.Fatalf("round %d: applied %d, failed %d", round, rep.Applied, rep.Failed)
		}
		l.exact("optimized")
		l.exact("cached")
		// the oldest version, the base of the others, goes; a new one arrives
		old := fmt.Sprintf("h/%d", round)
		mustOK(t, l.s.DeleteObject("b", old))
		delete(l.want, old)
		l.put(fmt.Sprintf("h/%d", 4+round), v)
		v = authVersion(v, uint64(50+round))
		l.exact("retired")
		l.reclaim()
		l.exact("reclaimed")
	}
	l.optimize(OptimizePolicy{Apply: true})
	df131Bodies(t, l.s)
	l.exact("end")
	l.verifyOK("end")
}
