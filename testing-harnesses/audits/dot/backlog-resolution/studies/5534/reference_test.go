package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

type source5534 map[[32]byte][]byte

func (m source5534) Size(id [32]byte) (int64, error) {
	b, ok := m[id]
	if !ok {
		return 0, fmt.Errorf("component absent")
	}
	return int64(len(b)), nil
}
func (m source5534) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b, ok := m[id]
	if !ok {
		return 0, fmt.Errorf("component absent")
	}
	return bytes.NewReader(b).ReadAt(p, off)
}
func TestNativeCompactSST5534(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZS_SST5534"), "*.sst"))
	if e != nil || len(paths) != 4 {
		t.Fatal("fixtures", len(paths), e)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredSSTLimits()
			lim.Hard = true
			src := source5534{}
			recipe, _, st, e := repSSEncode(bytes.NewReader(raw), int64(len(raw)), repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: 4 << 10, Max: 64 << 10}, Limits: lim}, func(_ string, id repSSID, b []byte) error {
				if sha256.Sum256(b) != id {
					return fmt.Errorf("source identity")
				}
				if old, ok := src[id]; ok && !bytes.Equal(old, b) {
					return fmt.Errorf("member collision")
				}
				if _, ok := src[id]; !ok {
					src[id] = bytes.Clone(b)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			rec, e := repSSParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			x, w := repSSIndex(rec), repSSIndexWide(rec)
			if x.small == nil || w.wide == nil {
				t.Fatal("directory width")
			}
			var pos, n int64
			for i, r := range rec.Blocks {
				if x.start(i) != pos || w.start(i) != pos || x.before(i) != n || w.before(i) != n {
					t.Fatal("prefix", i)
				}
				pos += int64(r.CSize) + repSStrailerLen
				n += int64(r.Entries)
			}
			if x.start(len(rec.Blocks)) != pos || w.start(len(rec.Blocks)) != pos || x.before(len(rec.Blocks)) != n || w.before(len(rec.Blocks)) != n {
				t.Fatal("terminal")
			}
			pos = 0
			for i, k := range rec.Groups {
				if x.group(i) != pos || w.group(i) != pos {
					t.Fatal("group", i)
				}
				pos += int64(k)
			}
			if x.group(len(rec.Groups)) != pos || w.group(len(rec.Groups)) != pos {
				t.Fatal("group terminal")
			}
			gotCost, oldCost := x.retained(len(recipe)), w.retained(len(recipe))
			if gotCost >= oldCost || oldCost-gotCost != int64(len(x.small))*4 {
				t.Fatal("charge", gotCost, oldCost)
			}
			obj := &repObject{Kind: repKindSST, Size: int64(len(raw)), Recipe: bytes.Clone(recipe[:len(recipe)-32*len(rec.Digests)])}
			for _, id := range rec.Digests {
				obj.Members = append(obj.Members, repMember{Role: repStored, SHA: id, Size: int64(len(src[id]))})
			}
			wire, e := obj.marshal()
			if e != nil {
				t.Fatal(e)
			}
			id := sha256.Sum256(wire)
			src[id] = wire
			cache := newRepReadCache(4 * gotCost)
			env := &repEnv{Src: src, Cache: cache}
			p, e := env.load(id, 1, nil)
			if e != nil {
				t.Fatal(e)
			}
			call := env.call(id, p, 1, nil, io.Discard)
			index, e := repSCsstParsed(call)
			if e != nil || index.retained(len(recipe)) != gotCost || cache.getDerived(id) != index {
				t.Fatal("derived admission", e)
			}
			if cache.derived[id].cost != gotCost || oldCost <= cache.max/4 {
				t.Fatal("crossover")
			}
			h := sha256.New()
			_, e = repSSdecodeIndexed(h, w, call.sstMember, 0, -1, lim)
			want := sha256.Sum256(raw)
			if e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
				t.Fatal("wide full", e)
			}
			gotN, hash, e := env.reconstruct(id, io.Discard)
			if e != nil || gotN != int64(len(raw)) || hash != want {
				t.Fatal("native full", e)
			}
			rng := rand.New(rand.NewPCG(5534, 87))
			offs := []int64{0, max(0, int64(len(raw))-4096), int64(len(raw)), max(0, rec.Size-rec.TailLen-3)}
			for i := 0; i < 28; i++ {
				offs = append(offs, rng.Int64N(int64(len(raw))))
			}
			for _, off := range offs {
				nn := min(int64(4096), int64(len(raw))-off)
				var b bytes.Buffer
				ws, e := repSSdecodeIndexed(&b, w, call.sstMember, off, nn, lim)
				if e != nil {
					t.Fatal(e)
				}
				got, cs, e := repSCReadSSTRange(call, off, nn)
				if e != nil || !bytes.Equal(got, raw[off:off+nn]) || !bytes.Equal(got, b.Bytes()) || !reflect.DeepEqual(ws, cs) {
					t.Fatal("native range", off, e)
				}
			}
			if q, e := repSCsstParsed(call); e != nil || q != index {
				t.Fatal("warm identity")
			}
			var wg sync.WaitGroup
			for worker := 0; worker < 4; worker++ {
				wg.Add(1)
				go func(k int) {
					defer wg.Done()
					for j := k; j < len(offs); j += 4 {
						off := offs[j]
						nn := min(int64(4096), int64(len(raw))-off)
						out, _, err := repSCReadSSTRange(call, off, nn)
						if err != nil || !bytes.Equal(out, raw[off:off+nn]) {
							t.Errorf("concurrent range %d: %v", off, err)
							return
						}
					}
				}(worker)
			}
			wg.Wait()
			// A purged cache must rebuild, not reuse the prior pointer.
			cache.purge()
			p, e = env.load(id, 1, nil)
			if e != nil {
				t.Fatal(e)
			}
			call = env.call(id, p, 1, nil, io.Discard)
			again, e := repSCsstParsed(call)
			if e != nil || again == index || again.retained(len(recipe)) != gotCost {
				t.Fatal("purge", e)
			}
			// A missing component is still an error with a warm metadata cache.
			missing := rec.Digests[0]
			saved := src[missing]
			delete(src, missing)
			if _, _, e = repSCReadSSTRange(call, 0, min(int64(4096), rec.Size)); e == nil {
				t.Fatal("missing data accepted")
			}
			src[missing] = saved
			invalid := *obj
			invalid.Members = append([]repMember(nil), obj.Members...)
			invalid.Members[0].Role = repVia
			bad := env.call(sha256.Sum256([]byte("bad role control")), &invalid, 1, nil, io.Discard)
			if _, e = repSCsstParsed(bad); e == nil || cache.getDerived(bad.ID) != nil {
				t.Fatal("bad role cached")
			}
			t.Logf("actual %s bytes%d blocks%d groups%d recipe%d narrow%d wide%d parsedNarrow%d parsedWide%d cacheCharge%d", filepath.Base(path), len(raw), st.Blocks, len(rec.Groups), len(recipe), 4*len(x.small), 8*len(w.wide), gotCost, oldCost, cache.derived[id].cost)
			for rep := 0; rep < 4; rep++ {
				for i := 0; i < 2; i++ {
					variant := (rep + i) % 2
					runtime.GC()
					var aa, bb runtime.MemStats
					runtime.ReadMemStats(&aa)
					at := time.Now()
					for j := 0; j < 64; j++ {
						if variant == 0 {
							runtime.KeepAlive(repSSIndexWide(rec))
						} else {
							runtime.KeepAlive(repSSIndex(rec))
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&bb)
					t.Logf("directory %s rep%d variant%d ns%d alloc%d", filepath.Base(path), rep, variant, elapsed.Nanoseconds(), bb.TotalAlloc-aa.TotalAlloc)
				}
			}
		})
	}
}
func TestNativeSSTWide5534(t *testing.T) {
	rec := &repSSRecipe{Size: int64(math.MaxUint32) + 900, Form: repSSFormBlocks, Blocks: []repSSBlockRec{{CSize: math.MaxUint32 - 10, Decoded: 1}, {CSize: 900, Decoded: 1}}, TailLen: 0}
	x := repSSIndex(rec)
	if x.wide == nil || x.small != nil || x.start(2) != int64(math.MaxUint32)+900 {
		t.Fatal("wide exact", x.start(2))
	}
	// Explicit checked geometry independent of announced size; no real multi-GB allocation.
	rec.Size = 1
	x = repSSIndex(rec)
	if x.wide == nil || x.start(2) != int64(math.MaxUint32)+900 {
		t.Fatal("checked fallback")
	}
	rec = &repSSRecipe{Size: 100, Blocks: []repSSBlockRec{{CSize: 1, Entries: math.MaxUint32}, {CSize: 2, Entries: 1}}, Groups: []uint32{math.MaxUint32, 1}}
	x = repSSIndex(rec)
	if x.wide == nil || x.before(2) != int64(math.MaxUint32)+1 || x.group(2) != int64(math.MaxUint32)+1 {
		t.Fatal("record fallback")
	}
}
