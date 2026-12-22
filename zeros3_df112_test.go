package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math/rand"
	"os"
	"slices"
	"sync"
	"testing"
)

// TestDF112ZstdPredefinedTablesShared: the predefined FSE tables are shared by every concurrent zstd parse and
// replay (SST and Parquet structured reads among them), so they must be published with every lazily built index
// present. prev otherwise counted its calls and built the dense inverse on the shared table: a data race between
// concurrent structured reads (F38, reproduced on the DF112 baseline with -race). Run under -race to check it.
func TestDF112ZstdPredefinedTablesShared(t *testing.T) {
	for i, tb := range repZSpredTables {
		if tb == nil || tb.symList == nil || tb.inv == nil {
			t.Fatalf("predefined table %d is not fully initialized", i)
		}
	}
	// Each goroutine asks the shared tables what prev asks during replay; every answer must equal the one the
	// table's own binary search gives (the inverse and the search agree), and no goroutine writes the table.
	// The expected answers come from private copies of the same distributions, so the shared tables see only
	// the concurrent callers.
	want := make([][]int, len(repZSpredTables))
	for k, d := range []struct {
		c   []int16
		acc int
	}{{repZSpredLL, 6}, {repZSpredOF, 5}, {repZSpredML, 6}} {
		tb, err := repZSbuildFSE(d.c, d.acc)
		if err != nil {
			t.Fatal(err)
		}
		for sym := range tb.counts {
			for next := range tb.dec {
				s, _, _, ok := tb.prev(sym, next)
				if !ok {
					s = -1
				}
				want[k] = append(want[k], s)
			}
		}
	}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k, tb := range repZSpredTables {
				i := 0
				for sym := range tb.counts {
					for next := range tb.dec {
						s, _, _, ok := tb.prev(sym, next)
						if !ok {
							s = -1
						}
						if s != want[k][i] {
							t.Errorf("table %d prev(%d, %d) = %d, want %d", k, sym, next, s, want[k][i])
							return
						}
						i++
					}
				}
			}
		}()
	}
	wg.Wait()
}

// TestDF112SSTParsedRecipeCache: an SST range read takes its indexed recipe from the read cache, keyed by the
// representation's digest. Ranges through a cold and a warm cache, concurrently (one shared parsed recipe, run under
// -race), through a cache too small to keep it, and the whole table must equal the source bytes; a hit returns the
// identical value; a damaged recipe is refused on a miss and leaves nothing cached; a range outside the table fails.
func TestDF112SSTParsedRecipeCache(t *testing.T) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		t.Fatal(err)
	}
	var fs []repLabCodecFixture
	if err = json.Unmarshal(raw, &fs); err != nil {
		t.Fatal(err)
	}
	l := newRepLab(t, repModePrefer)
	defer l.close()
	n := 0
	for _, f := range fs {
		l.put(f.Name, f.Input)
		entry, _ := l.manifest(f.Name)
		root, err := l.s.loadRepRoot(entry.manifestUUID)
		if err != nil || root == nil {
			t.Fatalf("%s: missing structured root: %v", f.Name, err)
		}
		cache := newRepReadCache(repReadCacheBytes)
		env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: cache}
		call, err := env.open(root.Rep)
		if err != nil {
			t.Fatal(err)
		}
		if call.Rep.Kind != repKindSST {
			continue
		}
		n++
		size := int64(len(f.Input))
		read := func(c *repCall, off, n int64) ([]byte, error) {
			fn, err := repRangeReader(c, off, n)
			if err != nil || fn == nil {
				t.Fatalf("%s: no range reader: %v", f.Name, err)
			}
			var out bytes.Buffer
			err = fn(&out)
			return out.Bytes(), err
		}
		r := rand.New(rand.NewSource(112))
		ranges := [][2]int64{{0, min(size, 100)}, {size - min(size, 64), min(size, 64)}, {0, size}, {size, 0}}
		for i := 0; i < 32; i++ {
			off := r.Int63n(size)
			ranges = append(ranges, [2]int64{off, min(size-off, 1+r.Int63n(9000))})
		}
		for pass := 0; pass < 2; pass++ { // a miss, then hits
			for _, q := range ranges {
				got, err := read(call, q[0], q[1])
				if err != nil || !bytes.Equal(got, f.Input[q[0]:q[0]+q[1]]) {
					t.Fatalf("%s pass %d [%d,+%d): %v", f.Name, pass, q[0], q[1], err)
				}
			}
		}
		first, ok := cache.getDerived(call.ID).(*repSSIndexed)
		if !ok {
			t.Fatalf("%s: indexed recipe not cached", f.Name)
		}
		if x, err := repSCsstParsed(call); err != nil || x != first {
			t.Fatalf("%s: hit did not return the cached recipe: %v", f.Name, err)
		}
		var whole bytes.Buffer
		if err := (repSCsstDecoder{}).Decode(&repCall{Rep: call.Rep, ID: call.ID, env: env, W: &whole}); err != nil || !bytes.Equal(whole.Bytes(), f.Input) {
			t.Fatalf("%s: whole decode from the cached recipe: %v", f.Name, err)
		}
		if _, err := read(call, size-10, 11); err == nil {
			t.Fatalf("%s: a range past the end was served", f.Name)
		}
		var wg sync.WaitGroup
		for g := 0; g < 4; g++ {
			wg.Add(1)
			go func(seed int64) {
				defer wg.Done()
				rr := rand.New(rand.NewSource(seed))
				c, err := env.open(root.Rep)
				if err != nil {
					t.Error(err)
					return
				}
				for i := 0; i < 16; i++ {
					off := rr.Int63n(size)
					n := min(size-off, 1+rr.Int63n(5000))
					fn, err := repRangeReader(c, off, n)
					if err != nil || fn == nil {
						t.Errorf("%s: no range reader: %v", f.Name, err)
						return
					}
					var out bytes.Buffer
					if err := fn(&out); err != nil || !bytes.Equal(out.Bytes(), f.Input[off:off+n]) {
						t.Errorf("%s concurrent [%d,+%d): %v", f.Name, off, n, err)
						return
					}
				}
			}(int64(g))
		}
		wg.Wait()
		tiny := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(1024)}
		tc, err := tiny.open(root.Rep)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range ranges[:8] {
			if got, err := read(tc, q[0], q[1]); err != nil || !bytes.Equal(got, f.Input[q[0]:q[0]+q[1]]) {
				t.Fatalf("%s tiny cache [%d,+%d): %v", f.Name, q[0], q[1], err)
			}
		}
		if tiny.Cache.getDerived(tc.ID) != nil {
			t.Fatalf("%s: a recipe above the budget share was cached", f.Name)
		}
		for _, damage := range []func(r *repObject){
			func(r *repObject) { r.Recipe[0] ^= 0xff },
			func(r *repObject) { r.Recipe = r.Recipe[:len(r.Recipe)/2] },
			func(r *repObject) { r.Size++ },
			func(r *repObject) { r.Members = r.Members[:len(r.Members)-1] },
		} {
			bad := *call.Rep
			bad.Recipe = bytes.Clone(call.Rep.Recipe)
			bad.Members = append([]repMember(nil), call.Rep.Members...)
			damage(&bad)
			bc := &repCall{Rep: &bad, ID: [32]byte{0xdf, 0x11, 0x2}, env: &repEnv{Src: env.Src, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes)}}
			if _, err := repSCsstParsed(bc); err == nil {
				t.Fatalf("%s: damaged SST recipe accepted", f.Name)
			}
			if bc.env.Cache.getDerived(bc.ID) != nil {
				t.Fatalf("%s: a refused recipe was cached", f.Name)
			}
		}
	}
	if n == 0 {
		t.Fatal("fixtures hold no SST representation")
	}
}

// FuzzDF112SSTParsedRecipe: the cached parse accepts exactly what the uncached validation accepts, serves a second
// call from the cache, and caches nothing it refuses.
func FuzzDF112SSTParsedRecipe(f *testing.F) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if err != nil {
		f.Fatal(err)
	}
	var fs []repLabCodecFixture
	if err = json.Unmarshal(raw, &fs); err != nil {
		f.Fatal(err)
	}
	for _, v := range fs {
		f.Add(v.Root)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		r, err := unmarshalRep(data, repProdLimits)
		if err != nil || r.Kind != repKindSST {
			return
		}
		c := &repCall{Rep: r, ID: sha256.Sum256(data), env: &repEnv{Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}}
		_, want := repSCsstRecipe(c)
		a, ea := repSCsstParsed(c)
		b, eb := repSCsstParsed(c)
		if (want == nil) != (ea == nil) || (ea == nil) != (eb == nil) {
			t.Fatalf("validation %v, parsed %v, cached %v", want, ea, eb)
		}
		if ea != nil && c.env.Cache.getDerived(c.ID) != nil {
			t.Fatalf("refused recipe was cached: %v", ea)
		}
		if ea == nil && a != b {
			t.Fatal("second parse not served from the cache")
		}
	})
}

// TestDF112DeltaOverDeltaKeepsRevisitedFrames: a served whole read of a delta whose copies cycle through more of
// its delta base's frames than the request keeps decoded (F38 SST compaction histories: each base frame was
// decoded 2-8 times) decodes each base frame at most twice; the second decode is kept compiled. Bytes are
// exact for whole and ranged served reads and for a scan read, and the compiled frames stay within
// authServedFrameBytes.
func TestDF112DeltaOverDeltaKeepsRevisitedFrames(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(112, 1<<20)
	bsha, err := g1Pin(s, base)
	mustOK(t, err)
	copyOp := func(p []byte, b int, off, n int64) []byte {
		return binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint(append(p, 1), uint64(b)), uint64(off)), uint64(n))
	}
	// d1 over the pin: 40 frames of 4096 16-byte copies (about 13 MB of decoded operations against the 8 MiB budget)
	const frames, opsPer, opLen = 40, 4096, 16
	var d1 []byte
	var progs [][]byte
	var spans []int64
	r := rand.New(rand.NewSource(112))
	for range frames {
		var p []byte
		for range opsPer {
			o := r.Int63n(int64(len(base)) - opLen)
			p = copyOp(p, 0, o, opLen)
			d1 = append(d1, base[o:o+opLen]...)
		}
		progs, spans = append(progs, p), append(spans, opsPer*opLen)
	}
	refs1 := []xdBaseRef{{bsha, int64(len(base))}}
	blob1 := df106Envelope(int64(len(d1)), sha256Sum(d1), refs1, spans, progs)
	rec1 := &authRecord{SHA: sha256Sum(d1), Size: int64(len(d1)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs1}
	rec1.Pieces, err = s.authWritePieces(context.Background(), blob1)
	mustOK(t, err)
	// top over d1: four frames (passes), each copying 4 KiB from every d1 frame in turn (an executor batch is
	// one frame's operations, so the passes revisit d1's frames cyclically)
	const fspan = opsPer * opLen
	var top []byte
	var progs2 [][]byte
	var spans2 []int64
	for pass := range 4 {
		var p2 []byte
		for f := range frames {
			o := int64(f*fspan + pass*4096)
			p2 = copyOp(p2, 0, o, 4096)
			top = append(top, d1[o:o+4096]...)
		}
		progs2, spans2 = append(progs2, p2), append(spans2, frames*4096)
	}
	refs2 := []xdBaseRef{{rec1.SHA, rec1.Size}}
	blob2 := df106Envelope(int64(len(top)), sha256Sum(top), refs2, spans2, progs2)
	rec2 := &authRecord{SHA: sha256Sum(top), Size: int64(len(top)), Gen: 1, Form: authFormDelta, Depth: 2, Bases: refs2}
	rec2.Pieces, err = s.authWritePieces(context.Background(), blob2)
	mustOK(t, err)

	open := func(served, sparse bool) (*authCtx, *authDeltaBody, map[int64]int) {
		c := s.newAuthScanCtx()
		if served {
			c = s.newAuthCtx()
			c.sparse = sparse
			c.pc, c.pcGen = s.xdprogs, s.xdprogs.generation()
		}
		c.overlay = map[[32]byte]*authRecord{rec1.SHA: rec1, rec2.SHA: rec2}
		t.Cleanup(c.close)
		decodes := map[int64]int{}
		var mu sync.Mutex
		c.trace = func(kind byte, sha [32]byte, tpos, _ int64) {
			if kind == 'p' && sha == rec1.SHA {
				mu.Lock()
				decodes[tpos]++
				mu.Unlock()
			}
		}
		b, _, err := c.body(rec2.SHA, 0, 1)
		mustOK(t, err)
		d, ok := b.(*authDeltaBody)
		if !ok {
			t.Fatalf("top body is %T", b)
		}
		return c, d, decodes
	}
	// a fresh program cache: the store-wide second sighting must not be what saves the decodes
	s.xdprogs = newXDProgCache(xdProgCacheBytes())
	_, d, decodes := open(true, false)
	got := make([]byte, len(top))
	mustOK(t, authReadFull(d, got, 0))
	if !bytes.Equal(got, top) {
		t.Fatal("served whole read: wrong bytes")
	}
	if len(decodes) != frames {
		t.Fatalf("%d base frames decoded, want %d", len(decodes), frames)
	}
	for tpos, n := range decodes {
		if n > 1 {
			t.Fatalf("base frame at %d decoded %d times", tpos, n)
		}
	}
	b1 := d.bases[0].(*authDeltaBody)
	var held, ops int64
	for _, p := range b1.frames {
		held += p.size()
		ops += int64(len(p.rel))
	}
	if held != b1.held || held > authServedFrameBytes {
		t.Fatalf("kept frames hold %d bytes (body says %d, budget %d)", held, b1.held, authServedFrameBytes)
	}
	if ops*80 < authServedFrameBytes { // as 80-byte operations they exceeded the budget (DF112)
		t.Fatalf("fixture too small: %d base operations", ops)
	}
	// a scan context (proofs, verification) and ranged served reads return the same bytes
	_, ds, _ := open(false, false)
	mustOK(t, authReadFull(ds, got, 0))
	if !bytes.Equal(got, top) {
		t.Fatal("scan whole read: wrong bytes")
	}
	_, dr, _ := open(true, true)
	for range 200 {
		n := []int64{1, 4096, 65536}[r.Intn(3)]
		off := r.Int63n(int64(len(top)) - n + 1)
		q := make([]byte, n)
		mustOK(t, authReadFull(dr, q, off))
		if !bytes.Equal(q, top[off:off+n]) {
			t.Fatalf("served ranged read [%d,+%d): wrong bytes", off, n)
		}
	}
}

// TestAuthorityDF112SSTRepReadPricing (native authority suite: it plans reps over CDC-held objects): the read
// model prices an SST rep by what its reads measure (DF112, cold F38 SST histories): a whole read pays its members at rgSSTMemberWholeUS each and its exact block replay per byte, not
// the B6 whole-read record cost per member; a sparse read pays the replay restart (the recipe a cold read fetches).
func TestAuthorityDF112SSTRepReadPricing(t *testing.T) {
	raw, err := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	mustOK(t, err)
	var fs []repLabCodecFixture
	mustOK(t, json.Unmarshal(raw, &fs))
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	for _, f := range fs {
		_, err := s.PutObject("b", f.Name, f.Input, "application/octet-stream", nil)
		mustOK(t, err)
	}
	pol := defaultServeOptimizePolicy().norm()
	g, err := s.rgBuild(t.Context(), pol)
	mustOK(t, err)
	defer g.close()
	mustOK(t, g.generate(t.Context()))
	g.markSurvivors()
	g.partition()
	cdc := g.currentSel()
	for i, nd := range g.nodes {
		for o, opt := range nd.opts {
			if opt.kind == rgCDC {
				cdc[i] = int32(o)
			}
		}
	}
	found := 0
	for i, nd := range g.nodes {
		for o, opt := range nd.opts {
			if opt.kind != rgRep || opt.rep == nil || opt.rep.kind != repKindSST {
				continue
			}
			found++
			if opt.replay != rgReplaySST {
				t.Fatalf("node %d: SST rep priced with replay %d", i, opt.replay)
			}
			for _, c := range opt.comps {
				if !g.sstMember[c] {
					t.Fatalf("node %d: component %d of the SST rep is not priced as a member", i, c)
				}
			}
			sel := slices.Clone(cdc)
			sel[i] = int32(o)
			e := newRGEval(g, sel)
			whole := g.wholeCost(e, int32(i))
			members := float64(len(opt.comps))
			lo := g.model.Fixed + members*rgSSTMemberWholeUS + rgReplayCost[rgReplaySST].Whole*float64(nd.size)
			if whole < lo || whole >= g.model.Fixed+members*g.model.WRec+rgReplayCost[rgReplaySST].Whole*float64(nd.size) {
				t.Fatalf("node %d: whole read modeled %.0f µs for %d members of %d bytes (floor %.0f)", i, whole, len(opt.comps), nd.size, lo)
			}
			if sp := e.readCost(int32(i)); sp < rgReplayCost[rgReplaySST].Fixed {
				t.Fatalf("node %d: sparse read modeled %.0f µs, under the replay restart", i, sp)
			}
		}
	}
	if found == 0 {
		t.Fatal("no SST rep option among the fixtures")
	}
}
