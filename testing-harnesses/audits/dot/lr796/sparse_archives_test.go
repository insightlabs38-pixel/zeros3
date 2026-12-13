package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestLR796SparseArchiveSchedules(t *testing.T) {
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
			sizes := make([]int64, tbl.len())
			missing := 0
			snap := s.packSnap()
			for i, d := range tbl.keys {
				sizes[i] = tbl.lens[i]
				if l, ok := s.packLookup(d); ok {
					sizes[i] = int64(l.stored) + snap.locEntry(d, l).recHdr()
				} else {
					missing++
				}
			}
			seqM, seqC, matched, cells := lr794Aligned(members[0].refs, members[1].refs, sizes)
			sparseM, sparseC, score, pairs, nodes, ok := lr796Sparse(members[0].refs, members[1].refs, sizes, 1<<17)
			if !ok || score != matched {
				t.Fatal("matching weight differs", lane.name, matched, score, pairs)
			}
			t.Logf("LR796 %s sparse_pairs=%d sparse_nodes=%d dense_cells=%d", lane.name, pairs, nodes, cells)
			t.Logf("LR796 %s refs=%d unique=%d nonpacked=%d matched_weight=%d table_cells=%d", lane.name, len(noReuse.seqR), tbl.len(), missing, matched, cells)
			for _, budget := range []int64{8 << 20, 32 << 20, 64 << 20, 128 << 20} {
				baseline := planWhole(tbl, members, at, budget)
				for _, run := range []struct {
					name string
					p    *wholePlan
				}{
					{"stock", baseline}, {"aligned", lr794SamePolicy(tbl, seqM, seqC, budget)}, {"sparse", lr794SamePolicy(tbl, sparseM, sparseC, budget)},
				} {
					p := run.p
					if p.peak > budget || len(p.seqM) != len(baseline.seqM) {
						t.Fatal("budget/order", run.name, p.peak, budget)
					}
					var bytes int64
					for _, d := range p.reads {
						bytes += sizes[d]
					}
					var at [2]int
					for q, j := range p.seqM {
						if at[j] >= len(members[j].refs) || p.reads[p.seqR[q]] != members[j].refs[at[j]] {
							t.Fatal("logical member order changed", j, q)
						}
						at[j]++
					}
					if at[0] != len(members[0].refs) || at[1] != len(members[1].refs) {
						t.Fatal("incomplete member verification")
					}
					t.Logf("LR796 %s budget=%d policy=%s reads=%d stored_plan_bytes=%d peak=%d", lane.name, budget, run.name, len(p.reads), bytes, p.peak)
					if budget == 64<<20 {
						s.runWhole(tbl, members, p, 2, func(j int, kind, detail string) {
							t.Errorf("verification %s: member %d %s %s", run.name, j, kind, detail)
						})
					}
				}
			}
		})
	}
}
