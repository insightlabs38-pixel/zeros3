package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeVerifiedGeometryIndex3172(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var xs []struct {
		File              string
		Native, Spherical bool
		FullGeometryWire  int64 `json:"full_geometry_wire"`
		Queries           []struct {
			Query        [4]float64
			Selected     []int
			GeometryWire int64 `json:"geometry_wire"`
			MatchCount   int   `json:"match_count"`
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3120/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(dir, file string, want string) {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, file))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			t.Fatal("actual source identity")
		}
		h, e := w.OpenFile("/"+file, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	var pins struct {
		Sources []struct {
			File              string
			WireSHA           string `json:"wire_sha"`
			Native, Spherical bool
		}
	}
	p, e = os.ReadFile("/tmp/zs-resume/studies/3118/out/result.json")
	must(e)
	must(json.Unmarshal(p, &pins))
	for _, x := range pins.Sources {
		if x.Native && !x.Spherical {
			add("zs-geoparquet3118", x.File, x.WireSHA)
		}
	}
	add("zs-geo-unknown3174", "partial.parquet", "92223408c2110649f7dfc9a5fc00534e409321bc01ad01ea0a5afd6b2b12fb94")
	root, e = w.Commit()
	must(e)
	must(w.Close())
	ctx := context.Background()
	l := ParquetGeometryVerificationLimits{Metadata: ParquetGeoMetadataLimits{1 << 20, 100, 100, 10000, 10, 1000, 10000, 10000}, MaxWireRead: 64 << 20, MaxDecodedPageWork: 64 << 20, MaxWKBBytes: 32 << 20, MaxRows: 100000, MaxPages: 10000, MaxHeader: 1 << 20, MaxPageBytes: 4 << 20, MaxValueBytes: 1 << 20, MaxNodes: 100000, MaxCoords: 1000000, MaxRings: 100000}
	n := 0
	for _, x := range xs {
		if !x.Native || x.Spherical {
			continue
		}
		ix, e := s.FileTreeOpenVerifiedParquetGeometryIndex(ctx, root.Tree, root.Gen, "/"+x.File, 2, l)
		must(e)
		var selected int64
		for _, q := range x.Queries {
			box := ParquetPlanarBBox{q.Query[0], q.Query[1], q.Query[2], q.Query[3]}
			got, e := ix.Plan(box, 100)
			must(e)
			if got.Root != root.Commitment() || got.Generation != root.Gen || got.Tree != root.Tree || got.Path != "/"+x.File || got.Column != 2 || got.AllGeometryBytes != x.FullGeometryWire || got.GeometryBytes != q.GeometryWire || got.ProofWireRead <= 0 || got.DirectoryWireRead <= 0 {
				t.Fatal("actual verified plan source/bytes", x.File, got, q)
			}
			ids := make([]int, 0, len(got.Candidates))
			for _, r := range got.Candidates {
				ids = append(ids, r.Group)
				if r.Start < 0 || r.Bytes < 0 || r.Rows <= 0 {
					t.Fatal("range geometry")
				}
			}
			if !slices.Equal(ids, q.Selected) {
				t.Fatal("actual OGR group selection", x.File, box, ids, q.Selected)
			}
			if len(got.Candidates) > 0 {
				got.Candidates[0].Group = -1
				again, e := ix.Plan(box, 100)
				must(e)
				if again.Candidates[0].Group != q.Selected[0] {
					t.Fatal("mutable plan aliases index")
				}
				if _, e = ix.Plan(box, len(got.Candidates)-1); e == nil {
					t.Fatal("plan budget")
				}
			}
			selected += got.GeometryBytes
			n++
		}
		t.Logf("actual %s 84 queries selected geometry wire=%d proof wire=%d directory=%d", x.File, selected, ix.proofRead, ix.directoryRead)
		bad := l
		bad.MaxWireRead = ix.proofRead + ix.directoryRead - 1
		if _, e = s.FileTreeOpenVerifiedParquetGeometryIndex(ctx, root.Tree, root.Gen, "/"+x.File, 2, bad); e == nil {
			t.Fatal("combined read budget")
		}
	}
	if n != 168 {
		t.Fatal("actual query coverage", n)
	}
	ix, e := s.FileTreeOpenVerifiedParquetGeometryIndex(ctx, root.Tree, root.Gen, "/partial.parquet", 0, l)
	must(e)
	plan, e := ix.Plan(ParquetPlanarBBox{100, 100, 101, 101}, 10)
	must(e)
	if len(plan.Candidates) != 1 || plan.Candidates[0].Group != 0 || ix.entries[0].unknownXY != 1 || ix.entries[1].nonnull != ix.entries[1].empty {
		t.Fatal("unknown XY conservative fallback", plan)
	}
	for _, q := range []ParquetPlanarBBox{{math.NaN(), 0, 1, 1}, {2, 0, 1, 1}} {
		if _, e = ix.Plan(q, 10); e == nil {
			t.Fatal("invalid query")
		}
	}
	var zero ParquetVerifiedGeometryIndex
	if _, e = zero.Plan(ParquetPlanarBBox{}, 10); e == nil {
		t.Fatal("unverified zero index")
	}
	t.Logf("actual partial-XY unknown retained; all empty/null excluded")
}
