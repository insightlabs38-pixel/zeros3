package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"math/rand"
	"os"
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
