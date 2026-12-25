package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogPlanZip478(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			var data [][]byte
			for _, p := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
				t.Logf("fixture=%s bytes=%d sha=%x", p, len(b), sha256.Sum256(b))
			}
			dir := t.TempDir()
			stash := t.TempDir()
			liveCache := filepath.Join(dir, "plan-cache")
			choose := func(i int) string { return filepath.Join(stash, fmt.Sprintf("cache-%d", i)) }
			saveCache := func(i int) {
				t.Helper()
				if _, e := os.Stat(liveCache); e == nil {
					if e = os.Rename(liveCache, choose(i)); e != nil {
						t.Fatal(e)
					}
				} else if !os.IsNotExist(e) {
					t.Fatal(e)
				}
			}
			loadCache := func(i int) {
				t.Helper()
				if _, e := os.Stat(choose(i)); e == nil {
					if e = os.Rename(choose(i), liveCache); e != nil {
						t.Fatal(e)
					}
				} else if !os.IsNotExist(e) {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				backlogPlan478 = false
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: true, AllowRep: true, Order: "newest", Workers: 2, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}}
			eq := func(a, b OptimizeReport) bool {
				return a.Current == b.Current && a.Planned == b.Planned && a.Options == b.Options && reflect.DeepEqual(a.Changes, b.Changes)
			}
			for epoch, b := range data {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("ver/%02d", epoch), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				state := ce465Immutable(t, s, epoch)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s = nil
				saveCache(0)
				var reps [2]OptimizeReport
				for k := 0; k < 2; k++ {
					arm := (epoch + k) % 2
					backlogPlan478 = arm == 1
					loadCache(arm)
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					physical := func() int64 {
						_, all := o447Bytes(t, dir)
						if _, e := os.Stat(liveCache); e == nil {
							_, cache := o447Bytes(t, liveCache)
							all -= cache
						}
						return all
					}
					physicalBefore := physical()
					backlogPlan478Selected.Store(0)
					backlogPlan478Bytes.Store(0)
					backlogPlan478Encoded.Store(0)
					backlogPlan478NS.Store(0)
					at := time.Now()
					r, e := s.AuthorityOptimize(t.Context(), pol)
					wall := time.Since(at)
					if e != nil || r.Failed != 0 || r.Reuse == nil {
						t.Fatal("cold", e, r.Failed)
					}
					if physical() != physicalBefore || ce465Immutable(t, s, epoch) != state {
						t.Fatal("dry changed authority/physical state")
					}
					reps[arm] = r
					l, p := o447Bytes(t, liveCache)
					t.Logf("epoch=%d arm=%d phase=first cache_logical=%d cache_physical=%d selected=%d raw=%d encoded=%d compress_ns=%d work=%d wall=%s plan=%d", epoch, arm, l, p, backlogPlan478Selected.Load(), backlogPlan478Bytes.Load(), backlogPlan478Encoded.Load(), backlogPlan478NS.Load(), r.WorkBytes, wall, r.Planned.Bytes)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					backlogPlan478 = false
					at = time.Now()
					warm, e := s.AuthorityOptimize(t.Context(), pol)
					wall = time.Since(at)
					if e != nil || warm.Failed != 0 || warm.Reuse == nil || warm.Reuse.Corrupt != 0 || !eq(r, warm) || physical() != physicalBefore || ce465Immutable(t, s, epoch) != state {
						t.Fatal("warm exact", e)
					}
					l, p = o447Bytes(t, liveCache)
					t.Logf("epoch=%d arm=%d phase=warm cache_logical=%d cache_physical=%d work=%d wall=%s plan=%d", epoch, arm, l, p, warm.WorkBytes, wall, warm.Planned.Bytes)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s = nil
					saveCache(arm)
				}
				if !eq(reps[0], reps[1]) {
					t.Fatal("same-state cache level exact plan")
				}
				backlogPlan478 = false
				loadCache(0)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				q := pol
				q.Apply = true
				r, e := s.AuthorityOptimize(t.Context(), q)
				if e != nil || r.Failed != 0 {
					t.Fatal("apply", e, r.Failed)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				for j := 0; j <= epoch; j++ {
					o447Check(t, s, fmt.Sprintf("ver/%02d", j), data[j])
				}
				o447Deep(t, s)
			}
		})
	}
}
