package main

// DF42: the store-wide compiled XD frame cache of served reads (xdProgCache). Exactness against the bytes put and
// against the uncached reader, the compact form against the decoder, admission, bounds, coalescing, failure
// isolation, identity, and that verification never consults it.

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"
)

// df42Lab is a depth-2 XD chain: base, v1 over base, v2 over v1 (several frames each).
func df42Lab(t testing.TB) *authLab {
	l := newAuthLab(t)
	base := b5Text(4201, 900<<10)
	v1 := b5Mutate(base, 4202, 40)
	l.put("base", base)
	l.put("v1", v1)
	l.put("v2", b5Mutate(v1, 4203, 40))
	l.offline(func() {
		if _, err := gcCollect(l.dir, true); err != nil {
			t.Fatal(err)
		}
	})
	l.migrate(AuthPolicy{MaxDepth: 2, MaxBases: 2, MinSaving: 0.10, noStaticFrames: true}) // byte-coded programs: DF135 tests the others
	return l
}

// df42Deltas returns the XD delta bodies of the lab's keys (scan contexts: no program cache).
func df42Deltas(t testing.TB, l *authLab) map[string]*authDeltaBody {
	out := map[string]*authDeltaBody{}
	for key := range l.want {
		sha, _ := decodeHexSHA256(l.man(key).ObjectSHA256)
		rec, err := l.s.authLoad(sha)
		if err != nil || rec == nil || rec.Form != authFormDelta {
			continue
		}
		c := l.s.newAuthScanCtx()
		t.Cleanup(c.close)
		b, _, err := c.body(sha, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if d, ok := b.(*authDeltaBody); ok {
			out[key] = d
		}
	}
	return out
}

func df42Read(t testing.TB, l *authLab, key string, rng byteRange) []byte {
	rd, err := l.s.authOpenReader(l.man(key), rng)
	if err != nil || rd == nil {
		t.Fatalf("%s %v: %v", key, rng, err)
	}
	return df42Drain(t, key, rng, rd)
}

// df42ReadServed reads through the ordinary served path (authority body or CDC fallback).
func df42ReadServed(t testing.TB, l *authLab, key string, rng byteRange) []byte {
	return df42Drain(t, key, rng, l.s.openObjectReader(l.man(key), rng))
}

func df42Drain(t testing.TB, key string, rng byteRange, rd objectReader) []byte {
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		out = append(out, b...)
		if err != nil {
			if err.Error() != "EOF" {
				t.Fatalf("%s %v: %v", key, rng, err)
			}
			return out
		}
	}
}

// TestDF42CompileMatchesDecoder: every frame's compact form materializes exactly the decoded operations, for
// any window and batch size, and the materialized bytes cannot be appended into the shared program.
func TestDF42CompileMatchesDecoder(t *testing.T) { df42CompileCheck(t, df42Lab(t), 0) }

func df42CompileCheck(t *testing.T, l *authLab, mode byte) {
	ds := df42Deltas(t, l)
	if len(ds) < 2 {
		t.Fatalf("want two XD deltas, got %d", len(ds))
	}
	r := rand.New(rand.NewPCG(42, 1))
	frames, res, modes := 0, 0, byte(0)
	for key, d := range ds {
		for i, f := range d.hdr.frames {
			modes |= f.mode
			p, err := d.decodeFrame(i)
			mustOK(t, err)
			buf := make([]byte, f.plen)
			mustOK(t, d.blobFull(buf, f.poff))
			ops, err := df131OldDecode(&d.hdr, i, buf, d.dict)
			mustOK(t, err)
			if c := xdCompile(f, ops); c == nil {
				t.Fatalf("%s frame %d does not compile", key, i)
			} else if frames%2 == 1 {
				p = c // both ways into the compact form
			}
			frames++
			for range 40 {
				off := f.tpos + r.Int64N(f.span)
				end := off + 1 + r.Int64N(f.tpos+f.span-off)
				lim := 1 + r.IntN(len(ops)+2)
				got := p.ops(nil, off, end, lim)
				j := 0
				for j < len(ops) && ops[j].tpos+ops[j].n <= off {
					j++
				}
				for k, o := range got {
					w := ops[j+k]
					if o.tpos != w.tpos || o.n != w.n || o.base != w.base || w.base >= 0 && o.off != w.off ||
						!bytes.Equal(o.lit, w.lit) || !bytes.Equal(o.res, w.res) || (o.lit == nil) != (w.lit == nil) || (o.res == nil) != (w.res == nil) {
						t.Fatalf("%s frame %d op %d: %+v, decoder %+v", key, i, j+k, o, w)
					}
					if cap(o.lit) != len(o.lit) || cap(o.res) != len(o.res) {
						t.Fatalf("materialized bytes can grow into the shared program")
					}
					if o.res != nil {
						res++
					}
				}
				if want := min(lim, df42Covering(ops, j, end)); len(got) != want {
					t.Fatalf("%s frame %d [%d,%d) max %d: %d ops, want %d", key, i, off, end, lim, len(got), want)
				}
			}
		}
	}
	t.Logf("%d frames checked (%d residual ops, modes %#x)", frames, res, modes)
	if modes&mode != mode {
		t.Fatalf("frame modes %#x lack %#x", modes, mode)
	}
	// a malformed operation list does not compile
	f := xdFrame{tpos: 0, span: 10}
	for _, ops := range [][]xdOp{
		nil,
		{{tpos: 1, n: 9, base: 0}},
		{{tpos: 0, n: 5, base: 0}},
		{{tpos: 0, n: 10, base: -1, lit: []byte("short")}},
		{{tpos: 0, n: 4, base: 0, res: []byte{1}}, {tpos: 4, n: 6, base: 0}},
		{{tpos: 0, n: 10, base: xdMaxBases}},
	} {
		if xdCompile(f, ops) != nil {
			t.Fatalf("compiled %+v", ops)
		}
	}
}

func df42Covering(ops []xdOp, j int, end int64) int {
	n := 0
	for ; j < len(ops) && ops[j].tpos < end; j++ {
		n++
	}
	return n
}

// TestDF42ServedReadsExact: random ranges of a depth-2 chain read through the shared cache equal the bytes
// put and the uncached reader's, cold and warm, with the cache's work visible in its counters.
func TestDF42ServedReadsExact(t *testing.T) { df42ServedCheck(t, df42Lab(t), []string{"v1", "v2"}) }

func df42ServedCheck(t *testing.T, l *authLab, keys []string) {
	if len(df42Deltas(t, l)) < 2 {
		t.Fatal("no XD chain")
	}
	pc := l.s.xdprogs
	if pc == nil {
		t.Fatal("program cache disabled by default")
	}
	r := rand.New(rand.NewPCG(42, 2))
	for round := range 3 {
		for range 150 {
			key := keys[r.IntN(len(keys))]
			want := l.want[key]
			n := int64([]int{1, 100, 4096, 65536, 300 << 10}[r.IntN(5)])
			n = min(n, int64(len(want)))
			off := r.Int64N(int64(len(want)) - n + 1)
			got := df42Read(t, l, key, byteRange{off, off + n - 1})
			if !bytes.Equal(got, want[off:off+n]) {
				t.Fatalf("round %d %s [%d,+%d) differs", round, key, off, n)
			}
			l.s.xdprogs = nil
			plain := df42Read(t, l, key, byteRange{off, off + n - 1})
			l.s.xdprogs = pc
			if !bytes.Equal(plain, got) {
				t.Fatalf("uncached reader differs")
			}
		}
		if round == 1 {
			l.s.purgeReadCaches()
			if st := pc.stats(); st.Entries != 0 || st.Bytes != 0 {
				t.Fatalf("purge left %+v", st)
			}
		}
	}
	st := pc.stats()
	if st.Hits == 0 || st.Admits == 0 || st.First == 0 || st.Bytes > st.Budget {
		t.Fatalf("cache did no shared work: %+v", st)
	}
	l.exact("df42")
	l.verifyOK("df42")
	t.Logf("%+v", st)
}

// TestDF42Admission: a frame is admitted on its second sighting only, entries stay within the budget (least
// recently used out), oversized programs are never kept, and purge forgets sightings.
func TestDF42Admission(t *testing.T) {
	prog := func(n int) *xdProg {
		return &xdProg{span: int64(n), rel: make([]uint32, 1), ref: make([]uint32, 1), tag: make([]uint16, 1), data: make([]byte, n)}
	}
	c := newXDProgCache(64 << 10)
	if newXDProgCache(0) != nil {
		t.Fatal("zero budget must disable the cache")
	}
	decodes := 0
	load := func(k xdProgKey, n int) *xdProg {
		p, err := c.load(k, false, func() (*xdProg, error) { decodes++; return prog(n), nil })
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	k := func(i int) xdProgKey { return xdProgKey{prog: [32]byte{byte(i), byte(i >> 8), 1}, frame: int32(i)} }
	if load(k(1), 1000) != nil || decodes != 0 {
		t.Fatal("first sighting compiled or admitted")
	}
	if p := load(k(1), 1000); p == nil || decodes != 1 || !c.has(k(1)) {
		t.Fatal("second sighting not admitted")
	}
	if p := load(k(1), 1000); p == nil || decodes != 1 {
		t.Fatal("third sighting not a hit")
	}
	for i := 2; i < 40; i++ {
		load(k(i), 4000)
		load(k(i), 4000)
		if st := c.stats(); st.Bytes > st.Budget {
			t.Fatalf("over budget: %+v", st)
		}
	}
	if c.has(k(1)) || !c.has(k(39)) || c.stats().Evictions == 0 {
		t.Fatalf("not least recently used out: %+v", c.stats())
	}
	load(k(100), 9000)
	if load(k(100), 9000) == nil || c.has(k(100)) {
		t.Fatal("an oversized program was kept")
	}
	load(k(101), 10)
	c.purge()
	if st := c.stats(); st.Entries != 0 || st.Bytes != 0 {
		t.Fatalf("purge left %+v", st)
	}
	if load(k(101), 10) != nil {
		t.Fatal("purge kept the sighting history")
	}
	// the sighting history is bounded
	for i := range 3 * xdProgGhostKeys {
		load(xdProgKey{prog: [32]byte{9, byte(i), byte(i >> 8)}, frame: int32(i)}, 10)
	}
	if len(c.ghost) > xdProgGhostKeys {
		t.Fatalf("%d remembered sightings", len(c.ghost))
	}
}

// TestDF42Flight: concurrent loads of one key decode it once; a failed leader caches nothing, its error is
// its own, and its waiters decode for themselves.
func TestDF42Flight(t *testing.T) {
	c := newXDProgCache(1 << 20)
	k := xdProgKey{prog: [32]byte{42}}
	c.load(k, false, nil) // first sighting
	var decodes atomic.Int32
	gate := make(chan struct{})
	var wg sync.WaitGroup
	got := make([]*xdProg, 16)
	for i := range got {
		wg.Go(func() {
			if i > 0 {
				<-gate
			}
			p, err := c.load(k, false, func() (*xdProg, error) {
				decodes.Add(1)
				if i == 0 {
					close(gate)
					for c.stats().Waits == 0 {
						// let a waiter join
					}
				}
				return &xdProg{span: 1, rel: []uint32{0}, ref: []uint32{0}, tag: []uint16{0}}, nil
			})
			if err != nil || p == nil {
				t.Error(err)
			}
			got[i] = p
		})
	}
	wg.Wait()
	if decodes.Load() != 1 {
		t.Fatalf("%d decodes", decodes.Load())
	}
	for _, p := range got {
		if p != got[0] {
			t.Fatal("waiters got different programs")
		}
	}
	// failure
	k2 := xdProgKey{prog: [32]byte{43}}
	c.load(k2, false, nil)
	boom := errors.New("leader canceled")
	gate2, release := make(chan struct{}), make(chan struct{})
	var werr error
	var wp *xdProg
	var wg2 sync.WaitGroup
	wg2.Go(func() {
		_, err := c.load(k2, false, func() (*xdProg, error) { close(gate2); <-release; return nil, boom })
		if !errors.Is(err, boom) {
			t.Errorf("leader error %v", err)
		}
	})
	<-gate2
	w0 := c.stats().Waits
	wg2.Go(func() {
		wp, werr = c.load(k2, false, func() (*xdProg, error) {
			return &xdProg{span: 1, rel: []uint32{0}, ref: []uint32{0}, tag: []uint16{0}}, nil
		})
	})
	for c.stats().Waits == w0 {
	}
	close(release)
	wg2.Wait()
	if werr != nil || wp == nil {
		t.Fatalf("waiter inherited the leader's failure: %v", werr)
	}
	if c.has(k2) {
		t.Fatal("a failed decode left an entry")
	}
}

// TestDF42KeyIdentity: the program key follows the record's content and piece list, never its location.
func TestDF42KeyIdentity(t *testing.T) {
	rec := &authRecord{SHA: [32]byte{1}, Size: 100, Pieces: []authPiece{{SHA: [32]byte{2}, Len: 60}, {SHA: [32]byte{3}, Len: 40}}}
	key := func(r *authRecord) [32]byte { return (&authDeltaBody{rec: r}).progKey() }
	k0 := key(rec)
	same := *rec
	same.Gen = 9
	same.Depth = 2
	if key(&same) != k0 {
		t.Fatal("generation or depth changed the program identity")
	}
	for i, mut := range []func(*authRecord){
		func(r *authRecord) { r.SHA[0] = 7 },
		func(r *authRecord) { r.Size = 101 },
		func(r *authRecord) { r.Pieces = []authPiece{{SHA: [32]byte{2}, Len: 60}, {SHA: [32]byte{4}, Len: 40}} },
		func(r *authRecord) { r.Pieces = []authPiece{{SHA: [32]byte{2}, Len: 61}, {SHA: [32]byte{3}, Len: 39}} },
		func(r *authRecord) { r.Pieces = []authPiece{{SHA: [32]byte{3}, Len: 40}, {SHA: [32]byte{2}, Len: 60}} },
	} {
		r := *rec
		r.Pieces = slicesClone(rec.Pieces)
		mut(&r)
		if key(&r) == k0 {
			t.Fatalf("mutation %d kept the program identity", i)
		}
	}
}

func slicesClone[T any](s []T) []T { return append([]T(nil), s...) }

// TestDF42VerifyIgnoresProgramCache: with every frame of the chain cached, a rotten envelope chunk is still
// found by deep verify, and a fresh process's served read refuses or falls back instead of serving wrong bytes.
func TestDF42VerifyIgnoresProgramCache(t *testing.T) {
	g1CDCSpecific(t, "corruption") // damages the authority envelope chunk the delta is served from
	l := df42Lab(t)
	for range 3 {
		for _, key := range []string{"v1", "v2"} {
			df42Read(t, l, key, byteRange{0, int64(len(l.want[key])) - 1})
		}
	}
	if st := l.s.xdprogs.stats(); st.Entries == 0 {
		t.Fatalf("nothing cached: %+v", st)
	}
	sha, _ := decodeHexSHA256(l.man("v2").ObjectSHA256)
	rec, err := l.s.authLoad(sha)
	if err != nil || rec == nil || rec.Form != authFormDelta {
		t.Fatal("v2 is not a delta")
	}
	corruptChunkAnyLayout(t, l.s, rec.Pieces[len(rec.Pieces)-1].SHA)
	res, err := l.s.Verify(true)
	if err == nil && res.OK() {
		t.Fatal("deep verify passed a rotten envelope while its frames were cached")
	}
	l.offline(func() {})
	rd := l.s.openObjectReader(l.man("v2"), byteRange{0, int64(len(l.want["v2"])) - 1})
	var got []byte
	var rerr error
	for {
		b, err := rd.next()
		got = append(got, b...)
		if err != nil {
			if err.Error() != "EOF" {
				rerr = err
			}
			break
		}
	}
	rd.close()
	if rerr == nil && !bytes.Equal(got, l.want["v2"]) {
		t.Fatal("served wrong bytes as success")
	}
}

// TestDF42PrimedAndResidualFrames: the same checks on DF16 primed (dictionary) frames and DF25 residual frames.
func TestDF42PrimedAndResidualFrames(t *testing.T) {
	t.Run("primed", func(t *testing.T) {
		older, base, target := df16History(4, 2<<20)
		l := newAuthLab(t)
		l.put("v0", older)
		l.put("v1", base)
		l.put("v2", target)
		if rep := l.optimize(df16Policy(true, true, true)); rep.Failed != 0 || rep.Applied == 0 {
			t.Fatalf("optimize: %+v", rep)
		}
		df42CompileCheck(t, l, xdModeDict)
		df42ServedCheck(t, l, []string{"v0", "v1", "v2"})
	})
	t.Run("residual", func(t *testing.T) {
		v0, v1 := df25Reloc(41, 1<<20)
		_, v2 := df25Reloc(41, 1<<20)
		v2 = slicesClone(v2)
		for i := 1000; i < len(v2); i += 9973 {
			v2[i] ^= 0x5a
		}
		l := newAuthLab(t)
		l.put("v0", v0)
		l.put("v1", v1)
		l.put("v2", v2)
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05, noStaticFrames: true}, Profile: "archive"}
		if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied == 0 {
			t.Fatalf("optimize: %+v", rep)
		}
		df42CompileCheck(t, l, xdModeResid)
		df42ServedCheck(t, l, []string{"v0", "v1", "v2"})
	})
}

// TestDF42ScanAdmission: a request that starts where the previous served range of the same content ended is a
// sequential scan and admits on first sighting; anything else (another content, a gap, offset 0) is not.
func TestDF42ScanAdmission(t *testing.T) {
	c := newXDProgCache(1 << 20)
	a, b := [32]byte{1}, [32]byte{2}
	for i, s := range []struct {
		sha        [32]byte
		start, end int64
		want       bool
	}{{a, 0, 100, false}, {a, 100, 200, true}, {b, 200, 300, false}, {a, 200, 300, true}, {a, 301, 400, false}, {a, 0, 100, false}, {a, 100, 150, true},
		// DF134: two readers of one content; a reader that has moved on; a repeat of the same small range is none
		{a, 50_000, 60_000, false}, {a, 150, 250, true}, {a, 60_000, 70_000, true}, {a, 60_000, 70_000, false}, {a, 69_632, 72_000, true}, {a, 71_900, 72_000, false}} {
		if got := c.continues(s.sha, s.start, s.end); got != s.want {
			t.Fatalf("step %d: continues = %v", i, got)
		}
	}
	k := xdProgKey{prog: [32]byte{3}}
	prog := &xdProg{span: 1, rel: []uint32{0}, ref: []uint32{0}, tag: []uint16{0}}
	if p, _ := c.load(k, true, func() (*xdProg, error) { return prog, nil }); p == nil || !c.has(k) {
		t.Fatal("a scan did not admit on first sighting")
	}
	for i := range 3 * xdProgScanKeys {
		c.continues([32]byte{9, byte(i), byte(i >> 8)}, 0, 1)
	}
	if len(c.next) > xdProgScanKeys {
		t.Fatalf("%d scan positions kept", len(c.next))
	}
	c.purge()
	if len(c.next) != 0 || c.continues(a, 150, 200) {
		t.Fatal("purge kept scan positions")
	}
	var nilc *xdProgCache
	if nilc.continues(a, 0, 1) {
		t.Fatal("a disabled cache reported a scan")
	}
}

// df42WindowedLab is DF30's ZW3 history (windows of 256 KiB, segments of 32 KiB, LZRC segments).
// Callers are exempt from the G1 hook (they call g1CDCSpecific themselves: DF30's fixture publishes and
// enumerates its own body records).
func df42WindowedLab(t *testing.T) *authLab {
	old := [3]int64{authWindowMin, authWindowSize, authSegmentSize}
	t.Cleanup(func() { authWindowMin, authWindowSize, authSegmentSize = old[0], old[1], old[2] })
	authWindowMin, authWindowSize, authSegmentSize = 1<<20, 256<<10, 32<<10
	v0, v1 := df25Reloc(4204, 3<<20)
	_, v2 := df25Reloc(4204, 3<<20)
	v2 = slicesClone(v2)
	for i := 5000; i < len(v2); i += 40013 {
		v2[i] ^= 0x5a
	}
	l := newAuthLab(t)
	l.put("v0", v0)
	l.put("v1", v1)
	l.put("v2", v2)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	n := 0
	for _, data := range l.want {
		rec, err := l.s.authLoad(sha256Sum(data))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		c := l.s.newAuthScanCtx()
		b, _, err := c.body(rec.SHA, 0, 1)
		mustOK(t, err)
		if wb, ok := b.(*authWinBody); ok && wb.wr.segmented {
			n++
		}
		c.close()
	}
	if n == 0 {
		t.Fatal("no segmented windowed body")
	}
	return l
}

// TestDF42WindowedShared: ZW3 segments served through the program cache are exact (random, sequential and
// concurrent ranges, after purge), survive an in-process revert and re-optimization, reclamation and reopen.
func TestDF42WindowedShared(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF30's fixture: it publishes and enumerates its own body records
	l := df42WindowedLab(t)
	pc := l.s.xdprogs
	keys := []string{"v0", "v1", "v2"}
	check := func(stage string, rounds int) {
		r := rand.New(rand.NewPCG(42, uint64(rounds)))
		for round := range rounds {
			for range 60 {
				key := keys[r.IntN(len(keys))]
				want := l.want[key]
				n := min(int64([]int{1, 4096, 40000, 300 << 10}[r.IntN(4)]), int64(len(want)))
				off := r.Int64N(int64(len(want)) - n + 1)
				if got := df42ReadServed(t, l, key, byteRange{off, off + n - 1}); !bytes.Equal(got, want[off:off+n]) {
					t.Fatalf("%s round %d: %s [%d,+%d) differs", stage, round, key, off, n)
				}
			}
			if round == 0 {
				l.s.purgeReadCaches()
			}
		}
		// a sequential scan by consecutive requests
		want := l.want["v2"]
		for off := int64(0); off < int64(len(want)); off += 24 << 10 {
			end := min(off+24<<10, int64(len(want)))
			if got := df42ReadServed(t, l, "v2", byteRange{off, end - 1}); !bytes.Equal(got, want[off:end]) {
				t.Fatalf("%s: scan at %d differs", stage, off)
			}
		}
	}
	check("cold", 3)
	st := pc.stats()
	if st.Hits == 0 || st.Admits == 0 {
		t.Fatalf("windowed units did not use the cache: %+v", st)
	}
	seg := false
	pc.mu.Lock()
	for k := range pc.m {
		seg = seg || k.seg > 0
	}
	pc.mu.Unlock()
	if !seg {
		t.Fatal("no segment program cached")
	}
	// concurrent served readers on the same programs
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for w := range 8 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 42))
			for range 40 {
				key := keys[r.IntN(len(keys))]
				want := l.want[key]
				n := min(int64(1+r.IntN(70<<10)), int64(len(want)))
				off := r.Int64N(int64(len(want)) - n + 1)
				rd := l.s.openObjectReader(l.man(key), byteRange{off, off + n - 1})
				var got []byte
				for {
					b, err := rd.next()
					got = append(got, b...)
					if err != nil {
						if err.Error() != "EOF" {
							errs <- err.Error()
						}
						break
					}
				}
				rd.close()
				if !bytes.Equal(got, want[off:off+n]) {
					errs <- key + " concurrent range differs"
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	if st := pc.stats(); st.Bytes > st.Budget {
		t.Fatalf("over budget: %+v", st)
	}
	// in-process maintenance: revert every record, re-optimize, read with the same (warm) cache
	if _, err := l.s.AuthorityRevertAll(); err != nil {
		t.Fatal(err)
	}
	check("reverted", 1)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	if rep := l.optimize(pol); rep.Failed != 0 {
		t.Fatalf("re-optimize: %+v", rep)
	}
	check("re-optimized", 2)
	l.verifyOK("re-optimized")
	l.reclaim()
	check("reclaimed and reopened", 2)
	l.verifyOK("reopened")
}

func sha256Sum(b []byte) [32]byte { return sha256.Sum256(b) }

// FuzzDF42Compile: an arbitrary operation list either does not compile or materializes, for any window and
// batch size, exactly the operations it was compiled from.
func FuzzDF42Compile(f *testing.F) {
	f.Add([]byte{3, 0, 1, 5, 1, 2, 7, 2, 9}, int64(0), uint16(3))
	f.Add([]byte{1, 1, 4, 0, 0, 0, 0, 2, 0, 9}, int64(3), uint16(1))
	f.Fuzz(func(t *testing.T, b []byte, start int64, lim uint16) {
		// each op: kind (0 ADD, 1 COPY, 2 residual COPY), length 1..32, then (COPY) base and offset byte
		var ops []xdOp
		tpos := int64(1000)
		for len(b) >= 2 && len(ops) < 64 {
			kind, n := b[0]%3, int64(b[1]%32)+1
			b = b[2:]
			o := xdOp{tpos: tpos, n: n, base: -1}
			if kind == 0 {
				o.lit = bytes.Repeat([]byte{byte(n)}, int(n))
			} else {
				if len(b) < 2 {
					break
				}
				o.base, o.off = int(b[0]%4), int64(b[1])*7
				b = b[2:]
				if kind == 2 {
					o.res = bytes.Repeat([]byte{byte(n + 1)}, int(n))
				}
			}
			ops = append(ops, o)
			tpos += n
		}
		span := tpos - 1000
		if len(b) > 0 && b[0]&1 == 1 {
			span++ // a frame the operations do not cover exactly must not compile
		}
		p := xdCompile(xdFrame{tpos: 1000, span: span}, ops)
		if p == nil {
			if len(ops) > 0 && span == tpos-1000 {
				t.Fatalf("an exact cover of %d ops did not compile", len(ops))
			}
			return
		}
		if span != tpos-1000 {
			t.Fatal("an inexact cover compiled")
		}
		off := 1000 + (start%span+span)%span
		got := p.ops(nil, off, 1000+span, int(lim%70)+1)
		j := 0
		for j < len(ops) && ops[j].tpos+ops[j].n <= off {
			j++
		}
		for k, o := range got {
			w := ops[j+k]
			if o.tpos != w.tpos || o.n != w.n || o.base != w.base || w.base >= 0 && o.off != w.off || !bytes.Equal(o.lit, w.lit) || !bytes.Equal(o.res, w.res) {
				t.Fatalf("op %d: %+v, want %+v", j+k, o, w)
			}
		}
		if want := min(int(lim%70)+1, len(ops)-j); len(got) != want {
			t.Fatalf("%d ops materialized, want %d", len(got), want)
		}
	})
}
