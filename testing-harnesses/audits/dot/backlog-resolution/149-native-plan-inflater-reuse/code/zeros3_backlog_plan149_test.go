package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogPlan149(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	type item struct {
		key [32]byte
		raw []byte
	}
	var small, large []item
	c := &rgPlanCache{dir: filepath.Join(t.TempDir(), "pc"), budget: 1 << 30, start: time.Now(), used: map[string]bool{}}
	for _, family := range []string{"source", "elf"} {
		var in [][]byte
		for _, id := range ids {
			p := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
			if family == "elf" {
				p = filepath.Join(root, "exe71", id, "zeros3")
			}
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			in = append(in, b[:4<<20])
		}
		for _, mode := range []struct {
			name         string
			coded, resid bool
		}{{"zw2", false, false}, {"zw3", true, false}, {"zw3r", true, true}} {
			rec := layout143Encode(t, in[0], in[1], mode.coded, mode.resid)
			g, o := layout143Graph(rec)
			if e := g.layoutDelta(o, rec.b, int64(len(in[1])), nil); e != nil {
				t.Fatal(e)
			}
			// The actual native serializer with complete and prefix geometry entries.
			for _, short := range []bool{false, true} {
				opt := *o
				if short {
					opt.units = opt.units[:min(8, len(opt.units))]
					opt.copies = opt.copies[:min(64, len(opt.copies))]
				}
				var w rgPW
				w.layout(&opt)
				k := sha256.Sum256([]byte(fmt.Sprintf("%s/%s/%t", family, mode.name, short)))
				c.put('L', k, w.b)
				if got := c.get('L', k); !bytes.Equal(got, w.b) {
					t.Fatal("cache entry differs")
				}
				if _, ok := c.smallGet('L', k); ok {
					small = append(small, item{k, w.b})
				} else {
					large = append(large, item{k, w.b})
				}
			}
		}
	}
	c.flushSmall()
	if len(small) < 5 || len(large) < 3 {
		t.Fatalf("actual placement small=%d large=%d", len(small), len(large))
	}
	// Fresh cache reader from persisted segments and entry files.
	c = &rgPlanCache{dir: c.dir, budget: 1 << 30, start: time.Now(), used: map[string]bool{}}
	for _, lane := range []struct {
		name  string
		items []item
	}{{"small", small}, {"large", large}} {
		t.Run(lane.name, func(t *testing.T) {
			t.Logf("entries=%d", len(lane.items))
			for rep := 0; rep < 4; rep++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				for i := 0; i < 400; i++ {
					v := lane.items[i%len(lane.items)]
					if got := c.get('L', v.key); !bytes.Equal(got, v.raw) {
						t.Fatal("round trip")
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				t.Logf("rep=%d ns/op=%d B/op=%d allocs/op=%d", rep, elapsed.Nanoseconds()/400, (b.TotalAlloc-a.TotalAlloc)/400, (b.Mallocs-a.Mallocs)/400)
			}
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					for j := 0; j < 80; j++ {
						v := lane.items[(i+j)%len(lane.items)]
						if got := c.get('L', v.key); !bytes.Equal(got, v.raw) {
							t.Error("parallel cache identity")
							return
						}
					}
				}(i)
			}
			wg.Wait()
		})
	}
	if c.st.Corrupt != 0 {
		t.Fatal("unexpected corrupt entry")
	}
}

func TestBacklogPlan149Native(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	for i, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		p, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(p[:2<<20]), true, ingestOptions{size: 2 << 20, overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("family/v%d", i), ing, "text/plain", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, MinSaving: .01}, Profile: "hot", Algorithm: "global"}
	no := pol
	no.noPlanCache = true
	unc, e := s.AuthorityOptimize(t.Context(), no)
	if e != nil {
		t.Fatal(e)
	}
	cold, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil {
		t.Fatal(e)
	}
	warm, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(unc.Planned, cold.Planned) || !reflect.DeepEqual(unc.Planned, warm.Planned) {
		t.Fatalf("plan differs: %v %v %v", unc.Planned, cold.Planned, warm.Planned)
	}
	if warm.Reuse == nil || warm.Reuse.OptionHits == 0 || warm.Reuse.Corrupt != 0 {
		t.Fatalf("actual reuse unavailable %+v", warm.Reuse)
	}
	t.Logf("exact native planned=%+v warm_reuse=%+v", warm.Planned, warm.Reuse)
	heat93Verify(t, s)
}
