package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestLR798PairedVerificationPlanningAndReads(t *testing.T) {
	paths := []string{os.Getenv("LR790_CMAKE_0"), os.Getenv("LR790_CMAKE_1"), os.Getenv("LR790_CURL_1")}
	parts := make([][]byte, len(paths))
	for i, p := range paths {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		z, e := gzip.NewReader(f)
		if e != nil {
			f.Close()
			t.Fatal(e)
		}
		parts[i], e = io.ReadAll(z)
		z.Close()
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, lane := range []struct {
		name   string
		orders [][]int
	}{
		{"rotated-2", [][]int{{0, 1}, {1, 0}}},
		{"rotated-3-blocks", [][]int{{0, 1, 2}, {2, 0, 1}}},
		{"aligned-control", [][]int{{0, 1}, {0, 1}}},
		{"prefix-shift", [][]int{{0, 1}, {2, 0, 1}}},
	} {
		if lane.name != "rotated-2" && lane.name != "aligned-control" {
			continue
		}
		rotations := lane.orders
		t.Run(lane.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var members []wholeMember
			tbl := newDigestTable(0)
			for j, seq := range rotations {
				var readers []io.Reader
				var n int64
				for _, i := range seq {
					readers = append(readers, bytes.NewReader(parts[i]))
					n += int64(len(parts[i]))
				}
				h := sha256.New()
				ing, e := s.ingestStream(io.TeeReader(io.MultiReader(readers...), h), true, ingestOptions{size: n, overlapFlush: true})
				if e != nil {
					t.Fatal(e)
				}
				obj, e := s.commitIngested("b", fmt.Sprint(j), ing, "application/octet-stream", nil, putCondition{})
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				w := wholeMember{total: n}
				copy(w.want[:], h.Sum(nil))
				for _, c := range m.Chunks {
					d, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					k, _ := tbl.add(d, c.Length)
					w.refs = append(w.refs, uint32(k))
				}
				members = append(members, w)
			}
			at := s.wholeOrder(tbl, members)
			noReuse := planWhole(tbl, members, at, 0)
			cost := make([]int64, tbl.len())
			view := s.packSnap()
			for i, d := range tbl.keys {
				cost[i] = tbl.lens[i]
				if l, ok := s.packLookup(d); ok {
					cost[i] = int64(l.stored) + view.locEntry(d, l).recHdr()
				}
			}
			size := func(p *wholePlan) int64 {
				var n int64
				for _, k := range p.reads {
					n += cost[k]
				}
				return n
			}
			budget := int64(64 << 20)
			baseline := func() *wholePlan { return planWhole(tbl, members, at, budget) }
			choose := func() (*wholePlan, bool) {
				p := baseline()
				if len(p.reads)*100 < tbl.len()*105 {
					return p, false
				}
				m, c, _, _, _, ok := lr796Sparse(members[0].refs, members[1].refs, cost, 1<<17)
				if !ok {
					return p, false
				}
				q := lr794SamePolicy(tbl, m, c, budget)
				if len(q.reads) <= len(p.reads) && size(q)*10 <= size(p)*9 {
					return q, true
				}
				return p, false
			}
			for _, mode := range []string{"stock", "guarded"} {
				p := baseline()
				if mode == "guarded" {
					p, _ = choose()
				}
				s.runWhole(tbl, members, p, 2, func(j int, kind, detail string) { t.Errorf("warmup %s: %d %s %s", mode, j, kind, detail) })
			}
			for i := 0; i < 6; i++ {
				order := []string{"stock", "guarded"}
				if i%2 == 1 {
					order[0], order[1] = order[1], order[0]
				}
				for _, mode := range order {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var p *wholePlan
					chosen := false
					if mode == "guarded" {
						p, chosen = choose()
					} else {
						p = baseline()
					}
					planned := time.Since(start)
					s.runWhole(tbl, members, p, 2, func(j int, kind, detail string) { t.Errorf("%s: member %d %s %s", mode, j, kind, detail) })
					total := time.Since(start)
					runtime.ReadMemStats(&b)
					if p.peak > budget || len(p.seqM) != len(noReuse.seqM) {
						t.Fatal("invalid schedule", mode)
					}
					t.Logf("LR798 %s pair=%d policy=%s aligned=%v reads=%d stored_est=%d plan_ns=%d pass_ns=%d allocated=%d", lane.name, i, mode, chosen, len(p.reads), size(p), planned.Nanoseconds(), total.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
