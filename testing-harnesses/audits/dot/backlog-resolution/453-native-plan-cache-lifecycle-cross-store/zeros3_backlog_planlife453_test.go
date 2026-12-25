package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func pc453Dir(t *testing.T, root string) map[string]int64 {
	t.Helper()
	m := map[string]int64{}
	if e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		k := strings.SplitN(rel, string(os.PathSeparator), 2)[0]
		st, ok := i.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("stat blocks not available")
		}
		m[k] += st.Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return m
}
func TestBacklogPlanLife453(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, fam := range []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}},
	} {
		t.Run(fam.name, func(t *testing.T) {
			var data [][]byte
			for _, p := range fam.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
				t.Logf("fixture=%s size=%d sha=%x", p, len(b), sha256.Sum256(b))
			}
			type receipt struct {
				applied int
				plan    OptimizeState
			}
			var baseline []receipt
			// Separate stores, identical operation ordering; cache disabled only by
			// existing exact private control, no deletion of any cached or live file.
			for _, nocache := range []bool{false, true} {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				if e = s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
				pol.noPlanCache = nocache
				for i, b := range data {
					key := fmt.Sprintf("ver/%02d", i)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
						t.Fatal(e)
					}
					at := time.Now()
					r, e := s.AuthorityOptimize(t.Context(), pol)
					cost := time.Since(at)
					if e != nil || r.Failed != 0 {
						t.Fatal(e, r.Failed)
					}
					if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
						t.Fatal(e)
					}
					actual := receipt{r.Applied, r.Planned}
					if !nocache {
						baseline = append(baseline, actual)
					} else if actual != baseline[i] {
						t.Fatalf("cache changed exact plan: epoch %d %v vs %v", i, actual, baseline[i])
					}
					for j := 0; j <= i; j++ {
						o447Check(t, s, fmt.Sprintf("ver/%02d", j), data[j])
					}
					footprint := pc453Dir(t, dir)
					var total int64
					for _, x := range footprint {
						total += x
					}
					t.Logf("no_cache=%t epoch=%d opt_wall=%s planned=%d applied=%d encodes=%d work=%d cache_alloc=%d physical=%d noncache=%d reuse=%+v", nocache, i, cost, r.Planned.Bytes, r.Applied, r.Encodes, r.WorkBytes, footprint["plan-cache"], total, total-footprint["plan-cache"], r.Reuse)
					// Same immutable logical history, two repeated dry-run plans.
					if i == len(data)-1 {
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						dry := pol
						dry.Apply = false
						for k := 0; k < 2; k++ {
							at = time.Now()
							r, e = s.AuthorityOptimize(t.Context(), dry)
							if e != nil || r.Failed != 0 {
								t.Fatal(e, r.Failed)
							}
							t.Logf("no_cache=%t reopen_dry=%d wall=%s planned=%d work=%d encodes=%d reuse=%+v", nocache, k, time.Since(at), r.Planned.Bytes, r.WorkBytes, r.Encodes, r.Reuse)
						}
					}
				}
				o447Deep(t, s)
			}
		})
	}
}
