package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeMeshoptTriangles4153(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Name, Kind, Wire, Decoded, WireSHA, DecodedSHA string
		WireBytes, DecodedBytes, Count                 int64
		Stride                                         int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4153/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m) != 30 {
		t.Fatal("actual producer inventory")
	}
	l := MeshoptTriangleLimits{WireBytes: 4 << 20, DecodedBytes: 4 << 20, ReadBytes: 4 << 20, RestartTriangles: 1024, Checkpoints: 1024}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	type input struct{ wire, decoded []byte }
	items := make([]input, len(m))
	prefix := []byte("unrelated prefix bytes")
	for i, q := range m {
		a, e := os.ReadFile(filepath.Join(os.Getenv("ZS4153_FIXTURES"), q.Wire))
		must(e)
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4153_FIXTURES"), q.Decoded))
		must(e)
		if int64(len(a)) != q.WireBytes || int64(len(b)) != q.DecodedBytes || fmt.Sprintf("%x", sha256.Sum256(a)) != q.WireSHA || fmt.Sprintf("%x", sha256.Sum256(b)) != q.DecodedSHA {
			t.Fatal("producer identities")
		}
		items[i] = input{a, b}
		p := append(bytes.Clone(prefix), a...)
		p = append(p, []byte("other suffix")...)
		op := FileTreeOp{Op: "put", Path: fmt.Sprintf("/%d", i), Data: p}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	total, queries := int64(0), 0
	var openNS, queryNS int64
	for i, q := range m {
		a, b := items[i].wire, items[i].decoded
		started := time.Now()
		v, e := s.FileTreeOpenMeshoptTriangles(ctx, root.Tree, root.Gen, fmt.Sprintf("/%d", i), root.Commitment(), sha256.Sum256(a), sha256.Sum256(b), int64(len(prefix)), int64(len(a)), q.Count, q.Stride, l)
		must(e)
		openNS += time.Since(started).Nanoseconds()
		if v.Count() != q.Count || len(v.checkpoints) != int((q.Count/3-1)/l.RestartTriangles+1) {
			t.Fatal("directory count")
		}
		got, e := v.ReadIndices(ctx, 0, q.Count)
		must(e)
		if !bytes.Equal(got, b) {
			t.Fatal("full decoded producer proof")
		}
		rng := rand.New(rand.NewSource(4153))
		started = time.Now()
		for k := 0; k < 128; k++ {
			off := rng.Int63n(q.Count)
			if k < len(v.checkpoints) {
				off = max(int64(0), v.checkpoints[k].tri*3-2)
			}
			n := min(q.Count-off, []int64{1, 2, 32, 1024}[rng.Intn(4)])
			p, e := v.ReadIndices(ctx, off, n)
			must(e)
			if !bytes.Equal(p, b[off*int64(q.Stride):(off+n)*int64(q.Stride)]) {
				t.Fatal("selected exact", q.Name, k)
			}
			queries++
		}
		queryNS += time.Since(started).Nanoseconds()
		total += q.Count
		if i == 0 {
			var wg sync.WaitGroup
			for j := 0; j < 8; j++ {
				wg.Add(1)
				go func(j int) {
					defer wg.Done()
					off := q.Count * int64(j) / 8
					n := min(int64(32), q.Count-off)
					p, e := v.ReadIndices(ctx, off, n)
					if e != nil || !bytes.Equal(p, b[off*int64(q.Stride):(off+n)*int64(q.Stride)]) {
						t.Error("concurrent exact")
					}
				}(j)
			}
			wg.Wait()
			wrong := sha256.Sum256(b)
			wrong[0] ^= 1
			if x, e := s.FileTreeOpenMeshoptTriangles(ctx, root.Tree, root.Gen, "/0", root.Commitment(), sha256.Sum256(a), wrong, int64(len(prefix)), int64(len(a)), q.Count, q.Stride, l); e == nil {
				x.Close()
				t.Fatal("wrong decoded proof")
			}
			bad := l
			bad.Checkpoints = 1
			if x, e := s.FileTreeOpenMeshoptTriangles(ctx, root.Tree, root.Gen, "/0", root.Commitment(), sha256.Sum256(a), sha256.Sum256(b), int64(len(prefix)), int64(len(a)), q.Count, q.Stride, bad); e == nil {
				x.Close()
				t.Fatal("checkpoint cap")
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			if _, e := v.ReadIndices(c, 1, 1); e == nil {
				t.Fatal("canceled selected")
			}
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			op := FileTreeOp{Op: "put", Path: "/0", Data: []byte("new")}
			must(w.Apply(&op))
			_, e = w.Commit()
			must(e)
			must(w.Close())
			p, e := v.ReadIndices(ctx, 0, 32)
			must(e)
			if !bytes.Equal(p, b[:32*q.Stride]) {
				t.Fatal("old generation")
			}
		}
		must(v.Close())
		if _, e = v.ReadIndices(ctx, 0, 1); e == nil {
			t.Fatal("closed read")
		}
	}
	if total != 1180830 || queries != 3840 {
		t.Fatal("actual index inventory", total, queries)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual 30 original triangle index streams: %d exact scalar indices, %d selected queries, openNS=%d queryNS=%d", total, queries, openNS, queryNS)
	// Independent specification controls: recent edge, next indices and
	// explicit restart. Invalid undefined FIFO access and table geometry
	// fail without interpreting unwritten entries.
	wire := []byte{0xe1, 0xf0, 0x00}
	wire = append(wire, make([]byte, 16)...)
	decoded := []byte{}
	for _, n := range []uint16{0, 1, 2, 0, 2, 3} {
		decoded = binary.LittleEndian.AppendUint16(decoded, n)
	}
	bad := bytes.Clone(wire)
	bad[1] = 0x00
	tableBad := bytes.Clone(wire)
	tableBad[len(tableBad)-1] = 1
	w, e = s.fileTreeNew()
	must(e)
	for i, p := range [][]byte{wire, bad, tableBad} {
		op := FileTreeOp{Op: "put", Path: fmt.Sprintf("/control-%d", i), Data: p}
		must(w.Apply(&op))
	}
	zroot, e := w.Commit()
	must(e)
	must(w.Close())
	v, e := s.FileTreeOpenMeshoptTriangles(ctx, zroot.Tree, zroot.Gen, "/control-0", zroot.Commitment(), sha256.Sum256(wire), sha256.Sum256(decoded), 0, int64(len(wire)), 6, 2, l)
	must(e)
	p, e := v.ReadIndices(ctx, 0, 6)
	must(e)
	if !bytes.Equal(p, decoded) {
		t.Fatal("spec recent edge")
	}
	must(v.Close())
	for i, p := range [][]byte{bad, tableBad} {
		if x, e := s.FileTreeOpenMeshoptTriangles(ctx, zroot.Tree, zroot.Gen, fmt.Sprintf("/control-%d", i+1), zroot.Commitment(), sha256.Sum256(p), sha256.Sum256(decoded), 0, int64(len(p)), 6, 2, l); e == nil {
			x.Close()
			t.Fatal("invalid FIFO or table accepted")
		}
	}
}
