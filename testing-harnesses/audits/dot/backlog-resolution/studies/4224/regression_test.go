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
)

func TestBacklogNativeLASPointQuery4224(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type arm struct {
		RowsPerGroup, Groups, SelectedGroups int
		CandidateRows                        uint64
		CandidateBytes                       int64
	}
	type query struct {
		Mode, OrdinalRowSHA string
		Min, Max            [3]int32
		OutputRows          int
		OutputBytes         int64
		Queries             []arm
		Arms                []arm
	}
	var files []struct {
		File, SourceSHA string
		Derived         bool
		Size            int64
		Rows            uint64
		Width           int
		Queries         []query
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4223/out/result.json")
	must(e)
	must(json.Unmarshal(b, &files))
	if len(files) != 59 {
		t.Fatal("source inventory")
	}
	type item struct {
		raw  []byte
		h    [32]byte
		path string
	}
	var items []item
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for i, f := range files {
		dir := os.Getenv("ZS4215_INPUT")
		if f.Derived {
			dir = os.Getenv("ZS4216_INPUT")
		}
		b, e := os.ReadFile(filepath.Join(dir, f.File))
		must(e)
		h := sha256.Sum256(b)
		if fmt.Sprintf("%x", h) != f.SourceSHA || int64(len(b)) != f.Size {
			t.Fatal("source")
		}
		p := fmt.Sprintf("/source-%d", i)
		op := FileTreeOp{Op: "put", Path: p, Data: b}
		must(w.Apply(&op))
		items = append(items, item{b, h, p})
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	l := LASPointIndexLimits{LAS: LASPhysicalLimits{SourceBytes: 64 << 20, PointRecords: 1 << 24, PointBytes: 65535, VLRs: 4096, EVLRs: 4096}, Groups: 8192, GroupBytes: 4 << 20}
	totals := [3]struct {
		queries       int
		bytes, output int64
	}{}
	var held *LASPointIndex
	var hold item
	var holdBox LASPointBox
	var holdHash string
	var holdLimits LASPointQueryLimits
	for i, f := range files {
		for j, width := range []int{128, 1024, 4096} {
			q := items[i]
			pl := l
			if j > 0 {
				pl.GroupRows = width
			}
			v, e := s.FileTreeOpenLASPointIndex(ctx, root.Tree, root.Gen, q.path, root.Commitment(), q.h, int64(len(q.raw)), pl)
			must(e)
			actualWidth, n, e := v.Geometry()
			must(e)
			if actualWidth != width {
				t.Fatal("group geometry")
			}
			for _, x := range f.Queries {
				a := x.Arms[j]
				if a.RowsPerGroup != width || a.Groups != n {
					t.Fatal("independent group geometry")
				}
				box := LASPointBox{x.Min, x.Max}
				ql := LASPointQueryLimits{Rows: max(1, x.OutputRows), CandidateBytes: a.CandidateBytes, OutputBytes: x.OutputBytes}
				out, st, e := v.QueryRawBox(ctx, box, ql)
				must(e)
				if len(out) != x.OutputRows || st.Groups != a.SelectedGroups || st.CandidateBytes != a.CandidateBytes || st.CandidateRows != a.CandidateRows || st.OutputBytes != x.OutputBytes {
					t.Fatalf("actual exact stats %s %s %+v expected %+v", f.File, x.Mode, st, a)
				}
				h := sha256.New()
				var prior uint64
				for j, y := range out {
					if len(y.Raw) != f.Width || y.Ordinal >= f.Rows || j > 0 && y.Ordinal <= prior {
						t.Fatal("physical order")
					}
					prior = y.Ordinal
					var id [8]byte
					binary.LittleEndian.PutUint64(id[:], y.Ordinal)
					h.Write(id[:])
					h.Write(y.Raw)
				}
				if fmt.Sprintf("%x", h.Sum(nil)) != x.OrdinalRowSHA {
					t.Fatal("independent exact row bytes")
				}
				totals[j].queries++
				totals[j].bytes += st.CandidateBytes
				totals[j].output += st.OutputBytes
				if held == nil && x.Mode == "point-neighborhood" && x.OutputRows > 0 && width == 128 {
					held = v
					hold = q
					holdBox = box
					holdHash = x.OrdinalRowSHA
					holdLimits = ql
					for _, bad := range []LASPointQueryLimits{{ql.Rows, ql.CandidateBytes - 1, ql.OutputBytes}, {ql.Rows, ql.CandidateBytes, ql.OutputBytes - 1}} {
						o, z, e := v.QueryRawBox(ctx, box, bad)
						if e == nil || o != nil || z != (LASPointQueryStats{}) {
							t.Fatal("insufficient cap")
						}
					}
					if ql.Rows > 1 {
						o, z, e := v.QueryRawBox(ctx, box, LASPointQueryLimits{ql.Rows - 1, ql.CandidateBytes, ql.OutputBytes})
						if e == nil || o != nil || z != (LASPointQueryStats{}) {
							t.Fatal("row cap")
						}
					}
				}
			}
			if v != held {
				must(v.Close())
			}
		}
	}
	for j, t0 := range totals {
		if t0.queries != 872 {
			t.Fatal("actual queries")
		}
		t.Logf("actual width=%d queries=%d candidateBytes=%d output=%d", []int{128, 1024, 4096}[j], t0.queries, t0.bytes, t0.output)
	}
	if held == nil {
		t.Fatal("held root")
	}
	// Auto width grows to meet descriptor budget, within explicit bytes cap.
	g := l
	g.Groups = 1
	g.GroupBytes = 64 << 20
	v, e := s.FileTreeOpenLASPointIndex(ctx, root.Tree, root.Gen, hold.path, root.Commitment(), hold.h, int64(len(hold.raw)), g)
	must(e)
	_, nn, e := v.Geometry()
	must(e)
	if nn != 1 {
		t.Fatal("adaptive group count")
	}
	must(v.Close())
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	op := FileTreeOp{Op: "put", Path: hold.path, Data: []byte("changed")}
	must(w.Apply(&op))
	_, e = w.Commit()
	must(e)
	must(w.Close())
	out, _, e := held.QueryRawBox(ctx, holdBox, holdLimits)
	must(e)
	h := sha256.New()
	for _, x := range out {
		var id [8]byte
		binary.LittleEndian.PutUint64(id[:], x.Ordinal)
		h.Write(id[:])
		h.Write(x.Raw)
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != holdHash {
		t.Fatal("old generation")
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if x, z, e := held.QueryRawBox(c, holdBox, holdLimits); e == nil || x != nil || z != (LASPointQueryStats{}) {
		t.Fatal("cancel")
	}
	must(held.Close())
	if _, _, e := held.Geometry(); e == nil {
		t.Fatal("closed")
	}
	// Actual compressed LAS file explicitly cannot be interpreted as raw XYZ.
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4215_INPUT"), "laspy/simple.laz"))
	must(e)
	w, e = s.fileTreeNew()
	must(e)
	op = FileTreeOp{Op: "put", Path: "/compressed", Data: raw}
	must(w.Apply(&op))
	cr, e := w.Commit()
	must(e)
	must(w.Close())
	if x, e := s.FileTreeOpenLASPointIndex(ctx, cr.Tree, cr.Gen, "/compressed", cr.Commitment(), sha256.Sum256(raw), int64(len(raw)), l); e == nil {
		x.Close()
		t.Fatal("compressed query accepted")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
