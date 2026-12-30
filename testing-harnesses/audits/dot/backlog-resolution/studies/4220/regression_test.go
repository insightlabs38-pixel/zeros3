package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogNativeCOPCPhysical4220(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type entry struct {
		Key          [4]int32
		Offset, Size int64
		Points       int32
	}
	type fixture struct {
		File, SourceSHA         string
		Points                  uint64
		Center                  [3]float64
		Half, Spacing           float64
		RootOffset, RootSize    int64
		AllNodes, PositiveNodes int
		AllChunkBytes           int64
		Pages                   []struct {
			Parent       [4]int32
			Offset, Size int64
			SHA          string
			Entries      []entry
		}
		Queries []struct {
			Mode                          string
			Level                         int32
			Min, Max                      [3]float64
			SelectedNodes, SelectedChunks int
			CompressedBytes               int64
		}
	}
	var a, b []fixture
	p, e := os.ReadFile("/tmp/zs-resume/studies/4218/out/result.json")
	must(e)
	must(json.Unmarshal(p, &a))
	p, e = os.ReadFile("/tmp/zs-resume/studies/4219/out/result.json")
	must(e)
	must(json.Unmarshal(p, &b))
	if len(a) != 4 || len(b) != 1 {
		t.Fatal("inventory")
	}
	type src struct {
		f    fixture
		raw  []byte
		path string
		h    [32]byte
	}
	var fs []src
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for j, items := range [][]fixture{a, b} {
		for _, f := range items {
			dir := os.Getenv("ZS4215_INPUT")
			if j == 1 {
				dir = os.Getenv("ZS4219_INPUT")
			}
			raw, e := os.ReadFile(filepath.Join(dir, f.File))
			must(e)
			h := sha256.Sum256(raw)
			if fmt.Sprintf("%x", h) != f.SourceSHA {
				t.Fatal("source")
			}
			path := fmt.Sprintf("/copc-%d", len(fs))
			op := FileTreeOp{Op: "put", Path: path, Data: raw}
			must(w.Apply(&op))
			fs = append(fs, src{f, raw, path, h})
		}
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	l := COPCPhysicalLimits{LAS: LASPhysicalLimits{SourceBytes: 128 << 20, PointRecords: 1 << 25, PointBytes: 65535, VLRs: 4096, EVLRs: 4096}, Pages: 4096, Entries: 1 << 18, Depth: 31, HierarchyBytes: 16 << 20, ChunkBytes: 8 << 20}
	key := func(k [4]int32) COPCVoxelKey { return COPCVoxelKey{k[0], k[1], k[2], k[3]} }
	queries, allNodes := 0, 0
	var totalWire int64
	var held *COPCPhysicalView
	var hold src
	var holdKey COPCVoxelKey
	var holdBytes []byte
	for _, x := range fs {
		v, e := s.FileTreeOpenCOPCPhysical(ctx, root.Tree, root.Gen, x.path, root.Commitment(), x.h, int64(len(x.raw)), l)
		must(e)
		f := x.f
		info, e := v.Info()
		must(e)
		if info.Center != f.Center || info.HalfSize != f.Half || info.Spacing != f.Spacing || info.RootOffset != f.RootOffset || info.RootSize != f.RootSize || info.Pages != len(f.Pages) || info.Nodes != f.AllNodes || info.Points != f.Points {
			t.Fatal("physical info", f.File)
		}
		m := map[COPCVoxelKey]entry{}
		for _, p := range f.Pages {
			if fmt.Sprintf("%x", sha256.Sum256(x.raw[p.Offset:p.Offset+p.Size])) != p.SHA {
				t.Fatal("hierarchy producer")
			}
			for _, e := range p.Entries {
				if e.Points >= 0 {
					m[key(e.Key)] = e
				}
			}
		}
		q := COPCPhysicalQuery{MinLevel: 0, MaxLevel: 31}
		for i := range q.Min {
			q.Min[i] = f.Center[i] - f.Half
			q.Max[i] = f.Center[i] + f.Half
		}
		nodes, e := v.QueryNodes(ctx, q, COPCPhysicalQueryLimits{len(m), f.AllChunkBytes})
		must(e)
		if len(nodes) != len(m) {
			t.Fatal("full geometry")
		}
		for _, n := range nodes {
			p, ok := m[n.Key]
			if !ok || n.Offset != p.Offset || n.Size != p.Size || n.Points != p.Points {
				t.Fatal("exact node")
			}
			delete(m, n.Key)
			allNodes++
			if n.Points > 0 {
				chunk, h, e := v.ReadChunk(ctx, n.Key)
				must(e)
				if !bytes.Equal(chunk, x.raw[n.Offset:n.Offset+n.Size]) || h != sha256.Sum256(chunk) {
					t.Fatal("original LAZ chunk")
				}
				totalWire += int64(len(chunk))
				if held == nil {
					held = v
					hold = x
					holdKey = n.Key
					holdBytes = bytes.Clone(chunk)
				}
			}
		}
		if len(m) != 0 {
			t.Fatal("coverage")
		}
		for _, p := range f.Queries {
			q2 := q
			if p.Mode == "level" {
				q2.MinLevel = p.Level
				q2.MaxLevel = p.Level
			} else {
				q2.Min = p.Min
				q2.Max = p.Max
			}
			r, e := v.QueryNodes(ctx, q2, COPCPhysicalQueryLimits{max(1, p.SelectedNodes), p.CompressedBytes})
			must(e)
			var count int
			var wire int64
			for _, x := range r {
				if x.Points > 0 {
					count++
				}
				wire += x.Size
			}
			if len(r) != p.SelectedNodes || count != p.SelectedChunks || wire != p.CompressedBytes {
				t.Fatalf("exact query %s mode=%s got=%d/%d/%d want=%d/%d/%d", f.File, p.Mode, len(r), count, wire, p.SelectedNodes, p.SelectedChunks, p.CompressedBytes)
			}
			queries++
		}
		if f.AllNodes > 1 {
			b, e := v.QueryNodes(ctx, q, COPCPhysicalQueryLimits{f.AllNodes - 1, f.AllChunkBytes})
			if e == nil || b != nil {
				t.Fatal("node budget")
			}
		}
		if f.AllChunkBytes > 0 {
			b, e := v.QueryNodes(ctx, q, COPCPhysicalQueryLimits{f.AllNodes, f.AllChunkBytes - 1})
			if e == nil || b != nil {
				t.Fatal("byte budget")
			}
		}
		if b, _, e := v.ReadChunk(ctx, COPCVoxelKey{-1, 0, 0, 0}); e == nil || b != nil {
			t.Fatal("invalid key")
		}
		if v != held {
			must(v.Close())
		}
	}
	if held == nil || allNodes != 488 || queries != 117 {
		t.Fatal("actual total", allNodes, queries)
	}
	// The original public root survives an actual subsequent overwrite.
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	op := FileTreeOp{Op: "put", Path: hold.path, Data: []byte("changed")}
	must(w.Apply(&op))
	_, e = w.Commit()
	must(e)
	must(w.Close())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, h, e := held.ReadChunk(ctx, holdKey)
			if e != nil || !bytes.Equal(b, holdBytes) || h != sha256.Sum256(holdBytes) {
				t.Error("pinned chunk")
			}
		}()
	}
	wg.Wait()
	c, cancel := context.WithCancel(ctx)
	cancel()
	if b, _, e := held.ReadChunk(c, holdKey); e == nil || b != nil {
		t.Fatal("cancel")
	}
	must(held.Close())
	if _, e := held.Info(); e == nil {
		t.Fatal("closed")
	}
	tight := l
	tight.HierarchyBytes = 1
	if v, e := s.FileTreeOpenCOPCPhysical(ctx, root.Tree, root.Gen, hold.path, root.Commitment(), hold.h, int64(len(hold.raw)), tight); e == nil {
		v.Close()
		t.Fatal("hierarchy budget")
	}
	wrong := hold.h
	wrong[0] ^= 1
	if v, e := s.FileTreeOpenCOPCPhysical(ctx, root.Tree, root.Gen, hold.path, root.Commitment(), wrong, int64(len(hold.raw)), l); e == nil {
		v.Close()
		t.Fatal("source digest")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual sources=%d nodes=%d queries=%d fullOriginalChunkBytes=%d", len(fs), allNodes, queries, totalWire)
}
