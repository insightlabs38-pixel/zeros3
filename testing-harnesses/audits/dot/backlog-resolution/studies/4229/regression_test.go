package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeLASOccupancy4229(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var files []struct {
		File, SourceSHA string
		Derived         bool
		Size            int64
		Rows            uint64
		Width           int
		Queries         []struct {
			Mode, OrdinalRowSHA string
			Min, Max            [3]int32
			OutputRows          int
			OutputBytes         int64
		}
	}
	var expected []struct {
		File    string
		Derived bool
		Modes   []struct {
			Width, Grid, Groups int
			Queries             []struct {
				Mode                 string
				OldBytes, NewBytes   int64
				OldGroups, NewGroups int
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4223/out/result.json")
	must(e)
	must(json.Unmarshal(b, &files))
	b, e = os.ReadFile("/tmp/zs-resume/studies/4228/out/result.json")
	must(e)
	must(json.Unmarshal(b, &expected))
	if len(files) != 59 || len(expected) != 59 {
		t.Fatal("actual inventory")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	var hashes [][32]byte
	for i, f := range files {
		dir := os.Getenv("ZS4215_INPUT")
		if f.Derived {
			dir = os.Getenv("ZS4216_INPUT")
		}
		b, e := os.ReadFile(filepath.Join(dir, f.File))
		must(e)
		h := sha256.Sum256(b)
		if fmt.Sprintf("%x", h) != f.SourceSHA {
			t.Fatal("source")
		}
		hashes = append(hashes, h)
		op := FileTreeOp{Op: "put", Path: fmt.Sprintf("/source-%d", i), Data: b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	base := LASPointIndexLimits{LAS: LASPhysicalLimits{SourceBytes: 64 << 20, PointRecords: 1 << 24, PointBytes: 65535, VLRs: 4096, EVLRs: 4096}, Groups: 8192, GroupBytes: 4 << 20}
	type tally struct {
		bytes, output, charge, openNS, queryNS int64
		groups, queries                        int
	}
	var totals [3][2]tally
	for i, f := range files {
		if f.File != expected[i].File || f.Derived != expected[i].Derived {
			t.Fatal("model source order")
		}
		for j, width := range []int{128, 1024, 4096} {
			m := expected[i].Modes[j*3+1]
			if m.Grid != 8 || m.Width != width || len(m.Queries) != len(f.Queries) {
				t.Fatal("model geometry")
			}
			for arm := 0; arm < 2; arm++ {
				p := base
				p.GroupRows = width
				if arm == 0 {
					p.OccupancyBytes = -1
				} else {
					p.OccupancyBytes = 1 << 20
				}
				start := time.Now()
				v, e := s.FileTreeOpenLASPointIndex(ctx, root.Tree, root.Gen, fmt.Sprintf("/source-%d", i), root.Commitment(), hashes[i], f.Size, p)
				must(e)
				openNS := time.Since(start).Nanoseconds()
				charge, e := v.OccupancyCharge()
				must(e)
				wantCharge := int64(0)
				if arm == 1 {
					wantCharge = int64(m.Groups) * 64
				}
				if charge != wantCharge {
					t.Fatal("occupancy backing", charge, wantCharge)
				}
				t0 := &totals[j][arm]
				t0.charge += charge
				t0.openNS += openNS
				for k, x := range f.Queries {
					q := m.Queries[k]
					if q.Mode != x.Mode {
						t.Fatal("query order")
					}
					want, wantGroups := q.OldBytes, q.OldGroups
					if arm == 1 {
						want, wantGroups = q.NewBytes, q.NewGroups
					}
					l := LASPointQueryLimits{Rows: max(1, x.OutputRows), CandidateBytes: want, OutputBytes: x.OutputBytes}
					box := LASPointBox{x.Min, x.Max}
					start = time.Now()
					a, st, e := v.QueryRawBox(ctx, box, l)
					must(e)
					elapsed := time.Since(start).Nanoseconds()
					if len(a) != x.OutputRows || st.CandidateBytes != want || st.Groups != wantGroups || st.OutputBytes != x.OutputBytes {
						t.Fatal("actual occupancy geometry", f.File, x.Mode, st, want, wantGroups)
					}
					h := sha256.New()
					for _, row := range a {
						var id [8]byte
						binary.LittleEndian.PutUint64(id[:], row.Ordinal)
						h.Write(id[:])
						h.Write(row.Raw)
					}
					if fmt.Sprintf("%x", h.Sum(nil)) != x.OrdinalRowSHA {
						t.Fatal("original exact rows")
					}
					t0.bytes += st.CandidateBytes
					t0.output += st.OutputBytes
					t0.groups += st.Groups
					t0.queries++
					t0.queryNS += elapsed
					if arm == 1 && k == 0 && want > 0 {
						bad := l
						bad.CandidateBytes--
						o, z, e := v.QueryRawBox(ctx, box, bad)
						if e == nil || o != nil || z != (LASPointQueryStats{}) {
							t.Fatal("actual under budget")
						}
					}
				}
				must(v.Close())
			}
		}
	}
	for j, w := range []int{128, 1024, 4096} {
		t.Logf("actual width=%d old=%+v occupancy=%+v", w, totals[j][0], totals[j][1])
	}
	// Declared tiny occupancy memory falls back without changing old geometry.
	for i, f := range files {
		if f.Rows == 0 {
			continue
		}
		p := base
		p.OccupancyBytes = 1
		v, e := s.FileTreeOpenLASPointIndex(ctx, root.Tree, root.Gen, fmt.Sprintf("/source-%d", i), root.Commitment(), hashes[i], f.Size, p)
		must(e)
		c, e := v.OccupancyCharge()
		must(e)
		if c != 0 {
			t.Fatal("budget fallback")
		}
		must(v.Close())
		for _, width := range []int{128, 1024} {
			p := base
			p.GroupRows = width
			v, e := s.FileTreeOpenLASPointIndex(ctx, root.Tree, root.Gen, fmt.Sprintf("/source-%d", i), root.Commitment(), hashes[i], f.Size, p)
			must(e)
			c, e := v.OccupancyCharge()
			must(e)
			if width == 128 && c != 0 || width == 1024 && c == 0 {
				t.Fatal("scoped default")
			}
			must(v.Close())
		}
		break
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
