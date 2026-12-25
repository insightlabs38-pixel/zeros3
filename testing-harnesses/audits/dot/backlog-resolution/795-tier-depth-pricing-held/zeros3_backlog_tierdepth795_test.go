package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func td795Read(t *testing.T, version string) map[string][]byte {
	t.Helper()
	f, e := os.Open(filepath.Join("/tmp/zs-ts528-corpus", version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	out := map[string][]byte{}
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 8192 || h.Size > 512<<10 || !strings.HasSuffix(h.Name, ".d.ts") {
			continue
		}
		b, e := io.ReadAll(r)
		if e != nil || int64(len(b)) != h.Size {
			t.Fatal("member", e)
		}
		out[h.Name] = b
	}
	if _, e = io.Copy(io.Discard, g); e != nil {
		t.Fatal(e)
	}
	return out
}
func TestBacklogTierDepth795(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	for _, versions := range [][]string{{"2.0.9", "2.0.10", "2.1.1", "2.1.4"}, {"3.9.10", "4.0.8", "4.3.2", "4.3.3"}} {
		t.Run(strings.Join(versions, "_"), func(t *testing.T) {
			all := make([]map[string][]byte, len(versions))
			for i, v := range versions {
				all[i] = td795Read(t, v)
			}
			var keys []string
			for k := range all[len(all)-1] {
				n := 0
				for _, v := range all {
					if v[k] != nil {
						n++
					}
				}
				if n >= 3 {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			if len(keys) > 24 {
				keys = keys[:24]
			}
			if len(keys) < 8 {
				t.Fatal("not enough native members", len(keys))
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			want := map[string][32]byte{}
			hist := map[string][][32]byte{}
			for _, v := range all {
				for _, k := range keys {
					b := v[k]
					if b == nil {
						continue
					}
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					if old, ok := want[k]; ok {
						hist[k] = append(hist[k], old)
					}
					want[k] = sha256.Sum256(b)
				}
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
				t.Fatal(e)
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 4}, Profile: "mixed", FastReencode: true, Locality: []int{0, 32}, analyze: true}
			var baseline OptimizeReport
			for i, penalty := range []float64{0, 2000, 20000, 80000, 0} {
				backlog795RTT = penalty
				start := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), pol)
				if e != nil || r.Failed != 0 || r.Applied != 0 {
					t.Fatal("planning", e, r.Failed, r.Applied)
				}
				if i == 0 {
					baseline = r
				}
				if i == 4 && (baseline.Planned != r.Planned || baseline.Options != r.Options || !reflect.DeepEqual(baseline.Changes, r.Changes)) {
					t.Fatal("zero-price replay differs")
				}
				different := !reflect.DeepEqual(baseline.Changes, r.Changes)
				t.Logf("tierdepth795 penalty_us=%.0f keys=%d nodes=%d options=%d planned_bytes=%d mean_depth=%.6f sparse_us=%.6f whole_us=%.6f changed_plan=%t elapsed=%s", penalty, len(keys), r.Nodes, r.Options, r.Planned.Bytes, r.Planned.MeanDepth, r.Planned.SparseUS, r.Planned.WholeUS, different, time.Since(start))
			}
			backlog795RTT = 0
			// Native current and historical content proof; no plan applied.
			count := 0
			for _, k := range keys {
				ent, m, e := s.headServed("b", k)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || sha256.Sum256(got) != want[k] {
					t.Fatal("exact current", k, e)
				}
				count++
				hs, _, e := s.ListVersions("b", k)
				if e != nil {
					t.Fatal(e)
				}
				counts := map[[32]byte]int{}
				for _, sum := range hist[k] {
					counts[sum]++
				}
				for _, v := range hs {
					m, e := s.servedManifest(v.manifestUUID, v.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					b, e := s.readServedRange(m, 0, m.man.TotalLength)
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.Sum256(b)
					if counts[sum] <= 0 {
						t.Fatal("exact history", k)
					}
					counts[sum]--
					count++
				}
				for _, n := range counts {
					if n != 0 {
						t.Fatal("missing history", k)
					}
				}
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("deep proof", e, q.Issues)
			}
			t.Logf("verified current and history=%d", count)

		})
	}
}
