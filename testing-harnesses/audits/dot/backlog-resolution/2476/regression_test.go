package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeSteppedPlanning2476(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	versions := []int{191, 195, 199, 203, 207, 211}
	var raw [][]byte
	for _, v := range versions {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		must(e)
		raw = append(raw, b)
		t.Logf("actual DF%d sha=%x", v, sha256.Sum256(b))
	}
	for _, width := range []int{1 << 20, 3 << 20} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var gold []string
			order := []bool{false, true}
			if width == 3<<20 {
				order = []bool{true, false}
			}
			for _, wide := range order {
				s, e := OpenStore(t.TempDir())
				must(e)
				must(s.CreateBucket("source"))
				must(s.KeepVersions("source"))
				var mans []manifestV1
				var bodies [][]byte
				for _, b := range raw {
					for family := 0; family < 3; family++ {
						at := family * (2 << 20)
						p := b[at : at+width]
						en, e := s.PutObject("source", fmt.Sprintf("history/%d", family), p, "application/octet-stream", nil)
						must(e)
						m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
						must(e)
						mans = append(mans, m)
						bodies = append(bodies, p)
					}
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Candidates: 4, MinObject: 4096, MaxDepth: 3, MaxBases: 2, Workers: 2, Order: "oldest", Apply: true}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 32768, noPlanCache: true}.norm()
				g, e := s.rgBuild(t.Context(), pol)
				must(e)
				g.xidx = &authIdxCache{forceWide: wide, budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
				start := time.Now()
				must(g.generate(t.Context()))
				generationWall := time.Since(start)
				narrowEntries := 0
				for _, entry := range g.xidx.m {
					if entry.x != nil && entry.x.narrowLow != nil {
						narrowEntries++
					}
				}
				if wide && narrowEntries != 0 || !wide && narrowEntries == 0 {
					t.Fatal("native cache representation control", wide, narrowEntries)
				}
				t.Logf("actualPlanning forceWide=%v narrowRetained=%d cacheCharge=%d", wide, narrowEntries, g.xidx.used)
				g.markSurvivors()
				g.partition()
				cdc := g.currentSel()
				for i, n := range g.nodes {
					for j, o := range n.opts {
						if o.kind == rgCDC {
							cdc[i] = int32(j)
						}
					}
				}
				ec := newRGEval(g, cdc)
				for i, n := range g.nodes {
					if n.live {
						n.cdcRead = ec.readCost(int32(i))
						n.cdcWhole = g.wholeCost(ec, int32(i))
					}
				}
				ev, _ := g.solve("global", g.pol.ReadWeight)
				for _, p := range g.parts {
					if !ev.feasibleAll(p) {
						t.Fatal("native infeasible")
					}
				}
				var selection []string
				var total, delta, retained, union, multi, window int
				var rep OptimizeReport
				for i, n := range g.nodes {
					v := int32(i)
					if ev.sel[i] == n.curOpt || ev.req[i] == 0 && !n.live {
						continue
					}
					o := ev.opt(v)
					total++
					if o.kind == rgDelta {
						delta++
						if o.prog != nil {
							retained++
						}
						if o.union {
							union++
						}
						if len(o.bases) > 1 {
							multi++
						}
						if o.win {
							window++
						}
					}
					var line []string
					for _, b := range o.bases {
						line = append(line, fmt.Sprintf("%x", g.nodes[b].sha))
					}
					selection = append(selection, fmt.Sprintf("%x:%s:%d:%s", n.sha, o.label, ev.depth(v), strings.Join(line, ",")))
					rep.Changes = append(rep.Changes, OptimizeChange{SHA: fmt.Sprintf("%x", n.sha), To: o.label})
				}
				slices.Sort(selection)
				if gold == nil {
					gold = selection
				} else if !slices.Equal(gold, selection) {
					t.Fatal("same native selected forms diverged")
				}
				if delta == 0 {
					t.Fatal("actual delta selection missing")
				}
				var get0, h0, m0 int64
				if g.xidx != nil {
					get0 = g.xidx.gets.Load()
				}
				if g.wc != nil {
					h0 = g.wc.hits.Load()
					m0 = g.wc.misses.Load()
				}
				ph, pm := rgProgHits.Load(), rgProgMisses.Load()

				start = time.Now()
				must(g.apply(t.Context(), ev, &rep))
				elapsed := time.Since(start)
				var get1, h1, m1 int64
				if g.xidx != nil {
					get1 = g.xidx.gets.Load()
				}
				if g.wc != nil {
					h1 = g.wc.hits.Load()
					m1 = g.wc.misses.Load()
				}
				t.Logf("width=%d wideRetainedPrograms=%v changed=%d delta=%d retainedProgram=%d union=%d multibase=%d window=%d published=%d failed=%d actualFinalIndexGets=%d sourceHits=%d sourceMisses=%d programHits=%d programMisses=%d generationWall=%s applyWall=%s", width, wide, total, delta, retained, union, multi, window, rep.Applied, rep.Failed, get1-get0, h1-h0, m1-m0, rgProgHits.Load()-ph, rgProgMisses.Load()-pm, generationWall, elapsed)
				if rep.Failed != 0 || rep.Applied == 0 {
					t.Fatal("native apply", rep.Failed, rep.Applied)
				}
				g.close()
				for i, m := range mans {
					p, e := s.manifestBytes(m)
					must(e)
					if !bytes.Equal(p, bodies[i]) {
						t.Fatal("exact old body")
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(s.Close())
			}
		})
	}
}

func compactSample2476() (uint64, uint64, uint64) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	b, _ := os.ReadFile("/proc/self/statm")
	f := strings.Fields(string(b))
	var rss uint64
	if len(f) > 1 {
		n, _ := strconv.ParseUint(f[1], 10, 64)
		rss = n * uint64(os.Getpagesize())
	}
	return m.HeapAlloc, m.HeapInuse, rss
}
func digestOps2476(t *testing.T, ops []dwDcoreOp, b, target []byte) [32]byte {
	h := sha256.New()
	var buf [32]byte
	var out []byte
	for _, o := range ops {
		if o.N <= 0 || o.TPos != int64(len(out)) {
			t.Fatal("op geometry")
		}
		binary.LittleEndian.PutUint64(buf[:8], uint64(o.Base))
		binary.LittleEndian.PutUint64(buf[8:16], uint64(o.Off))
		binary.LittleEndian.PutUint64(buf[16:24], uint64(o.N))
		binary.LittleEndian.PutUint64(buf[24:], uint64(o.TPos))
		h.Write(buf[:])
		h.Write(o.Lit)
		if o.Base < 0 {
			if int64(len(o.Lit)) != o.N {
				t.Fatal("literal")
			}
			out = append(out, o.Lit...)
		} else {
			if o.Base != 0 || o.Off < 0 || o.Off+o.N > int64(len(b)) {
				t.Fatal("copy")
			}
			out = append(out, b[o.Off:o.Off+o.N]...)
		}
	}
	if !bytes.Equal(out, target) {
		t.Fatal("output mismatch")
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}

func nativeSlot2476(x *dwDcoreIndex, i int) uint64 {
	if x.narrowLow == nil {
		return x.table[i]
	}
	lo := uint64(x.narrowLow[i])
	hi := x.narrowHigh[i]
	return (uint64(hi[1])|uint64(hi[2])<<8)<<48 | (lo>>24|uint64(hi[0])<<8)<<dwDcore_stepPosBits | lo&0xffffff
}
func TestBacklogNativeSteppedCache2476(t *testing.T) {
	versions := []int{191, 195, 199, 203, 207, 211}
	prm := dwDcoreLocalParams([]int{32})
	trace := []int{0, 1, 2, 0, 1, 2, 0, 1, 2, 3, 4, 5, 3, 4, 5, 0, 1, 2}
	for _, width := range []int{6291456, 8178892, 0} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var src [][]byte
			var ids [][32]byte
			for _, v := range versions {
				b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
				if e != nil {
					t.Fatal(e)
				}
				z := len(b)
				if width > 0 {
					z = width
				}
				p := make([]byte, z)
				copy(p, b[:z])
				src = append(src, p)
				ids = append(ids, sha256.Sum256(p))
			}
			wide, e := dwDcoreBuildIndex([][]byte{src[0]}, prm)
			if e != nil {
				t.Fatal(e)
			}
			narrow, e := dwDcoreBuildIndexNMode([][]byte{src[0]}, prm, nil, 1, true)
			if e != nil {
				t.Fatal(e)
			}
			if narrow.narrowLow == nil || len(wide.table) != len(narrow.narrowLow) || len(narrow.table) != 0 || !slices.Equal(wide.bloom, narrow.bloom) || wide.Anchors != narrow.Anchors || wide.Dropped != narrow.Dropped {
				t.Fatal("exact table shape")
			}
			for i, v := range wide.table {
				if nativeSlot2476(narrow, i) != v {
					t.Fatal("exact slot", i)
				}
			}
			wide = nil
			narrow = nil
			var expected [][32]byte
			for round := 0; round < 2; round++ {
				for arm := 0; arm < 2; arm++ {
					compact := (round+arm)%2 == 1
					c := &authIdxCache{forceWide: !compact, budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
					var hits, misses int
					var peak int64
					var build, match time.Duration
					h0, _, _ := compactSample2476()
					start := time.Now()
					for j, k := range trace {
						hit := c.m[ids[k]] != nil
						b := time.Now()
						x, e := c.get(ids[k], src[k], prm)
						if e != nil {
							t.Fatal(e)
						}
						if hit {
							hits++
						} else {
							misses++
							build += time.Since(b)
						}
						if (x.narrowLow != nil) != compact {
							t.Fatal("cache choice")
						}
						var actual int64
						for _, ent := range c.m {
							y := ent.x
							actual += int64(cap(y.table)+cap(y.bloom))*8 + int64(cap(y.narrowLow))*4 + int64(cap(y.narrowHigh))*3 + int64(cap(y.bases[0]))
						}
						if c.used != actual || actual > authIdxCacheBytes {
							t.Fatal("native backing cap", c.used, actual)
						}
						peak = max(peak, actual)
						target := src[(k+1)%len(src)]
						off := len(target)/2 + (j%4)*65536
						target = target[off : off+65536]
						st := time.Now()
						ops := x.MatchLocal(target, 32)
						match += time.Since(st)
						d := digestOps2476(t, ops, src[k], target)
						if round == 0 && !compact {
							expected = append(expected, d)
						} else if d != expected[j] {
							t.Fatal("native program changed")
						}
					}
					h, _, _ := compactSample2476()
					t.Logf("width=%d round=%d compact=%v hits=%d misses=%d peak=%d build=%s match=%s wall=%s finalHeapDelta=%d", width, round, compact, hits, misses, peak, build, match, time.Since(start), int64(h)-int64(h0))
					runtime.KeepAlive(c)
				}
			}
		})
	}
	// Actual one shared in-flight build across goroutines and explicit wide fallbacks.
	b, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	b = b[:1<<20]
	id := sha256.Sum256(b)
	c := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
	var wg sync.WaitGroup
	out := make([]*dwDcoreIndex, 8)
	errs := make([]error, 8)
	for i := range out {
		wg.Add(1)
		go func() { defer wg.Done(); out[i], errs[i] = c.get(id, b, prm) }()
	}
	wg.Wait()
	for i, x := range out {
		if errs[i] != nil || x != out[0] || x.narrowLow == nil {
			t.Fatal("shared native narrow build", i, errs[i])
		}
	}
	big := make([]byte, 1<<24)
	for off := 0; off < len(big); off += len(b) {
		copy(big[off:], b)
	}
	for _, tc := range []struct {
		bases   [][]byte
		p       dwDcoreParams
		recycle bool
	}{
		{[][]byte{big}, prm, false}, {[][]byte{b, b}, prm, false}, {[][]byte{b}, dwDcoreLocalParams([]int{0}), false}, {[][]byte{b}, prm, true},
	} {
		var recycled []uint64
		var rp *[]uint64
		if tc.recycle {
			rp = &recycled
		}
		x, e := dwDcoreBuildIndexNMode(tc.bases, tc.p, rp, 1, true)
		if e != nil || x.narrowLow != nil || len(x.table) == 0 {
			t.Fatal("wide fallback", e)
		}
	}
}
