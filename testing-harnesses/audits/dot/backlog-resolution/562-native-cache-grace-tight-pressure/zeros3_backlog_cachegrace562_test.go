package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"
)

var backlogGrace562 bool

func window562CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func window562Bytes(t *testing.T, p string) int64 {
	t.Helper()
	var n int64
	e := filepath.WalkDir(p, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			f, e := d.Info()
			if e != nil {
				return e
			}
			n += f.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return nil
	})
	if e != nil && !os.IsNotExist(e) {
		t.Fatal(e)
	}
	return n
}
func window562Same(a, b OptimizeReport) bool {
	return a.Current == b.Current && a.Planned == b.Planned && a.Options == b.Options && reflect.DeepEqual(a.Changes, b.Changes)
}
func TestBacklogCacheWindow562(t *testing.T) {

	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	dir := t.TempDir()
	cache := filepath.Join(dir, rgPlanCacheDir)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	paths := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}
	var data [][]byte
	for i, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("ver/%02d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 1}, Profile: "archive", FastReencode: true, Locality: []int{32}, analyze: true}
	bpol := pol
	bpol.Locality = []int{0, 64}
	cpol := pol
	cpol.Locality = []int{8, 16}

	for _, budget := range []string{"1", "2"} {
		t.Run(budget, func(t *testing.T) {
			t.Setenv("ZEROS3_PLAN_CACHE", budget)
			baseline := map[string]OptimizeReport{}
			for _, hold := range []bool{false, true} {
				backlogGrace562 = hold
				for _, stage := range []string{"A0", "A1", "B0", "B1", "A2", "C0", "C1", "A3"} {
					q := pol
					if stage[0] == 'B' {
						q = bpol
					} else if stage[0] == 'C' {
						q = cpol
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					cpu, at := window562CPU(), time.Now()
					r, e := s.AuthorityOptimize(t.Context(), q)
					if e != nil || r.Failed != 0 || r.Reuse == nil || r.Reuse.Corrupt != 0 {
						t.Fatal("valid complete ordinary analysis", e, r.Failed)
					}
					elapsed, spent := time.Since(at), window562CPU()-cpu
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if !hold {
						baseline[stage] = r
					} else if !window562Same(r, baseline[stage]) {
						t.Fatalf("exact cross-arm plan %s", stage)
					}
					if stage == "A1" || stage == "A2" || stage == "A3" {
						if !window562Same(r, baseline["A0"]) {
							t.Fatal("exact rollback plan", stage)
						}
					}
					t.Logf("budget=%s hold=%v stage=%s option_hits=%d option_misses=%d layout_hits=%d layout_misses=%d options=%d planned=%d cache=%d written=%d skipped=%d evicted=%d cpu=%s wall=%s", budget, hold, stage, r.Reuse.OptionHits, r.Reuse.OptionMisses, r.Reuse.LayoutHits, r.Reuse.LayoutMisses, r.Options, r.Planned.Bytes, window562Bytes(t, cache), r.Reuse.Written, r.Reuse.Skipped, r.Reuse.Evicted, spent, elapsed)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for i, b := range data {
					ent, m, e := s.headServed("b", fmt.Sprintf("ver/%02d", i))
					if e != nil || ent.size != int64(len(b)) {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, b) {
						t.Fatal("all unchanged bodies exact", i, e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep", e, v.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if e = os.RemoveAll(cache); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
	backlogGrace562 = false
}
