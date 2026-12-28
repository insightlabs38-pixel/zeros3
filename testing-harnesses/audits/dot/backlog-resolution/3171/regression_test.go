package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
)

func TestBacklogNativeParquetNestedGeometry3171(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var x struct {
		File    string
		WireSHA string `json:"wire_sha"`
		Groups  []struct {
			Group                int
			Rows, NonNull, Empty int64
			ValueSHA             string `json:"value_sha"`
			LevelsSHA            string `json:"levels_sha"`
			Types                []uint32
			Bounds               [8]*float64
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3170/out/result.json")
	must(e)
	must(json.Unmarshal(b, &x))
	b, e = os.ReadFile("/workspace/scratch/59970b1bf780/zs-geocomplex3141/" + x.File)
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
		t.Fatal("actual nested source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	h, e := w.OpenFile("/complex.parquet", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = h.WriteAt(b, 0)
	must(e)
	must(h.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	l := ParquetGeometryVerificationLimits{Metadata: ParquetGeoMetadataLimits{1 << 20, 100, 100, 10000, 10, 1000, 10000, 10000}, MaxWireRead: 64 << 20, MaxDecodedPageWork: 64 << 20, MaxWKBBytes: 32 << 20, MaxRows: 100000, MaxPages: 10000, MaxHeader: 1 << 20, MaxPageBytes: 4 << 20, MaxValueBytes: 1 << 20, MaxNodes: 100000, MaxCoords: 1000000, MaxRings: 100000}
	g, e := s.FileTreeVerifyParquetGeometry(context.Background(), root.Tree, root.Gen, "/complex.parquet", 0, l)
	must(e)
	if g.Root != root.Commitment() || len(g.Groups) != 4 {
		t.Fatal("source identity")
	}
	var nn, empty int64
	for i, z := range g.Groups {
		q := x.Groups[i]
		var mask uint16
		var bounds [8]float64
		for j, v := range q.Bounds {
			if v != nil {
				mask |= 1 << j
				bounds[j] = *v
			}
		}
		if z.Group != q.Group || z.Rows != q.Rows || z.NonNull != q.NonNull || z.Empty != q.Empty || z.Nulls != q.Rows-q.NonNull || fmt.Sprintf("%x", z.ValuesSHA) != q.ValueSHA || fmt.Sprintf("%x", z.LevelsSHA) != q.LevelsSHA || z.BoundsMask != mask || z.Bounds != bounds || !slices.Equal(z.Types, q.Types) || !z.DeclaredPresent || !z.DeclaredTypesExact || !z.DeclaredBoundsExact {
			t.Fatal("actual OGR nested group", i, z, q)
		}
		nn += z.NonNull
		empty += z.Empty
	}
	// Iterative depth control: a valid nested chain with a single leaf,
	// then exact caller node budget. No recursive stack is needed.
	const depth = 2048
	raw := make([]byte, 0, depth*9+21)
	for i := 0; i < depth; i++ {
		raw = append(raw, 1, 7, 0, 0, 0, 1, 0, 0, 0)
	}
	raw = append(raw, 1, 1, 0, 0, 0)
	raw = binary.LittleEndian.AppendUint64(raw, math.Float64bits(1))
	raw = binary.LittleEndian.AppendUint64(raw, math.Float64bits(2))
	c := parquetGeoWKBCursor{p: raw, nodes: depth + 1, coords: 1}
	kind, e := c.geometry()
	must(e)
	if kind != 7 || c.nodes != 0 || len(c.p) != 0 || c.box.mask != 3 || c.box.lo[0] != 1 || c.box.lo[1] != 2 {
		t.Fatal("iterative geometry")
	}
	c = parquetGeoWKBCursor{p: raw, nodes: depth, coords: 1}
	if _, e = c.geometry(); e == nil {
		t.Fatal("node budget")
	}
	// MultiPoint must not claim a collection child.
	wrong := append([]byte{1, 4, 0, 0, 0, 1, 0, 0, 0}, raw...)
	c = parquetGeoWKBCursor{p: wrong, nodes: depth + 2, coords: 1}
	if _, e = c.geometry(); e == nil {
		t.Fatal("multipart child type")
	}
	t.Logf("actual nested GEOMETRY groups=%d nonnull=%d empty=%d logical requested=%d, depth control=%d", len(g.Groups), nn, empty, g.WireRead, depth)
}
