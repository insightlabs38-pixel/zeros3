package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type model349Store struct {
	s        *Store
	body     []byte
	start    int64
	hops     int
	unique   int
	physical int64
}

func model349Setup(t *testing.T, data []byte, dtype string, width int, reuse bool) model349Store {
	t.Helper()
	backlogReuse340 = reuse
	defer func() { backlogReuse340 = false }()
	const n = 1 << 20
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	fixed, moving := bytes.Clone(data[:n]), bytes.Clone(data[n:2*n])
	fixedSHA := sha256.Sum256(fixed)
	var body []byte
	var hops int
	ids := map[[32]byte]bool{}
	for i := 0; i < 5; i++ {
		for j := i * 400; j < len(moving); j += 4096 {
			moving[j] ^= byte(i + 1)
		}
		body = r342Safe(fixed, moving, dtype, width)
		ent, e := r342Put(s, "b", fmt.Sprintf("v/%d", i), body)
		if e != nil {
			t.Fatal(e)
		}
		rr, e := s.loadRepRoot(ent.manifestUUID)
		if e != nil {
			t.Fatal(e)
		}
		src := s.newRepSource(rr.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		c, e := env.open(rr.Rep)
		if e != nil {
			t.Fatal(e)
		}
		seen := 0
		for j, m := range c.Rep.Members {
			if m.Role == repDerived && m.SHA == fixedSHA {
				seen++
				id, e := c.child(j)
				if e != nil {
					t.Fatal(e)
				}
				hops, e = repModelHops(id)
				if e != nil {
					t.Fatal(e)
				}
				ids[m.Child] = true
			}
		}
		src.close()
		if seen != 1 {
			t.Fatal("exact stable identity", seen)
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	_, _, pb := s.packTotals()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	s.setRepMode(repModePrefer)
	s.SetWindowCache(0)
	spans, e := repModelLayout(bytes.NewReader(body), int64(len(body)))
	if e != nil {
		t.Fatal(e)
	}
	var start int64 = -1
	for _, sp := range spans {
		if sp.name == "stable" {
			start = sp.begin
		}
	}
	if start < 0 {
		t.Fatal("stable span")
	}
	return model349Store{s, body, start, hops, len(ids), pb}
}
func TestBacklogModelPair349(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path, dtype string
		width             int
	}{{"ersst", "ersst-sst-dev-4-180.bin", "F32", 4}, {"ncep", "ncep-air-dev-2-53.bin", "I16", 2}} {
		t.Run(f.name, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(root, "arrays108/fixtures", f.path))
			if e != nil || len(data) < 2<<20 {
				t.Fatal(e)
			}
			a, b := model349Setup(t, data, f.dtype, f.width, false), model349Setup(t, data, f.dtype, f.width, true)
			if !bytes.Equal(a.body, b.body) || a.unique <= b.unique || b.hops != 1 {
				t.Fatal("same source and expected actual native representation structure")
			}
			t.Logf("family=%s stock_hops=%d reuse_hops=%d stock_unique=%d reuse_unique=%d stock_pack=%d reuse_pack=%d", f.name, a.hops, b.hops, a.unique, b.unique, a.physical, b.physical)
			rng := rand.New(rand.NewPCG(349, 1))
			stores := []model349Store{a, b}
			for rep := 0; rep < 8; rep++ {
				length := int64(4096)
				if rep%2 != 0 {
					length = 65536
				}
				off := make([]int64, 32)
				for i := range off {
					off[i] = a.start + rng.Int64N((1<<20)-length)
				}
				for j := 0; j < 2; j++ {
					k := (j + rep/2) % 2
					x := stores[k]
					_, man, e := x.s.headServed("b", "v/4")
					if e != nil {
						t.Fatal(e)
					}
					var cpu, wall time.Duration
					before, fall := x.s.rep.rangeReads.Load(), x.s.rep.fallbacks.Load()
					runtime.GC()
					for _, o := range off {
						x.s.purgeReadCaches()
						c, at := r342CPU(), time.Now()
						p, e := x.s.readServedRange(man, o, o+length)
						cpu += r342CPU() - c
						wall += time.Since(at)
						if e != nil || !bytes.Equal(p, x.body[o:o+length]) {
							t.Fatal("exact actual cold representation range", e)
						}
					}
					if x.s.rep.rangeReads.Load()-before != 32 || x.s.rep.fallbacks.Load() != fall {
						t.Fatal("actual native reader count")
					}
					t.Logf("family=%s rep=%d length=%d reuse=%v reads=32 cpu=%s wall=%s", f.name, rep, length, k == 1, cpu, wall)
				}
			}
			for _, x := range stores {
				v, e := x.s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("full native deep", e, v.Issues)
				}
			}
		})
	}
}
