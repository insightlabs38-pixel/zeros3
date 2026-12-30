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

func TestBacklogNativeMeshoptIndexSequence4152(t *testing.T) {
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
	b, e := os.ReadFile("/tmp/zs-resume/studies/4152/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m) != 14 {
		t.Fatal("actual producer inventory")
	}
	l := MeshoptIndexSequenceLimits{WireBytes: 4 << 20, DecodedBytes: 4 << 20, ReadBytes: 4 << 20, RestartEvery: 4096, Checkpoints: 1024}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	type input struct{ wire, decoded []byte }
	items := make([]input, len(m))
	prefix := []byte("unrelated prefix bytes")
	for i, q := range m {
		a, e := os.ReadFile(filepath.Join(os.Getenv("ZS4152_FIXTURES"), q.Wire))
		must(e)
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4152_FIXTURES"), q.Decoded))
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
		v, e := s.FileTreeOpenMeshoptIndexSequence(ctx, root.Tree, root.Gen, fmt.Sprintf("/%d", i), root.Commitment(), sha256.Sum256(a), sha256.Sum256(b), int64(len(prefix)), int64(len(a)), q.Count, q.Stride, l)
		must(e)
		openNS += time.Since(started).Nanoseconds()
		if v.Count() != q.Count || len(v.checkpoints) != int((q.Count-1)/l.RestartEvery+1) {
			t.Fatal("directory count")
		}
		got, e := v.ReadIndices(ctx, 0, q.Count)
		must(e)
		if !bytes.Equal(got, b) {
			t.Fatal("full decoded producer proof")
		}
		rng := rand.New(rand.NewSource(4152))
		started = time.Now()
		for k := 0; k < 128; k++ {
			off := rng.Int63n(q.Count)
			if k < len(v.checkpoints) {
				off = max(int64(0), v.checkpoints[k].index-2)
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
			if x, e := s.FileTreeOpenMeshoptIndexSequence(ctx, root.Tree, root.Gen, "/0", root.Commitment(), sha256.Sum256(a), wrong, int64(len(prefix)), int64(len(a)), q.Count, q.Stride, l); e == nil {
				x.Close()
				t.Fatal("wrong decoded proof")
			}
			bad := l
			bad.Checkpoints = 1
			if x, e := s.FileTreeOpenMeshoptIndexSequence(ctx, root.Tree, root.Gen, "/0", root.Commitment(), sha256.Sum256(a), sha256.Sum256(b), int64(len(prefix)), int64(len(a)), q.Count, q.Stride, bad); e == nil {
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
	if total != 1180254 || queries != 1792 {
		t.Fatal("actual index inventory", total, queries)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual 8 original and 6 official generated index sequences: %d exact scalar indices, %d selected queries, openNS=%d queryNS=%d", total, queries, openNS, queryNS)
	// Independent specification controls: unsigned wraparound and 16-bit
	// narrowing, overlong-but-permitted varint, ignored high bits, tail proof.
	wire := []byte{0xd1}
	wire = binary.AppendUvarint(wire, 280000)
	wire = append(wire, 2, 0x80, 0x80, 0x80, 0x80, 0x70)
	wire = append(wire, 9, 8, 7, 6)
	decoded := []byte{}
	decoded = binary.LittleEndian.AppendUint16(decoded, uint16(70000%65536))
	decoded = binary.LittleEndian.AppendUint16(decoded, uint16(69999%65536))
	decoded = binary.LittleEndian.AppendUint16(decoded, uint16(69999%65536))
	w, e = s.fileTreeNew()
	must(e)
	op := FileTreeOp{Op: "put", Path: "/wrap", Data: wire}
	must(w.Apply(&op))
	zroot, e := w.Commit()
	must(e)
	must(w.Close())
	v, e := s.FileTreeOpenMeshoptIndexSequence(ctx, zroot.Tree, zroot.Gen, "/wrap", zroot.Commitment(), sha256.Sum256(wire), sha256.Sum256(decoded), 0, int64(len(wire)), 3, 2, l)
	must(e)
	p, e := v.ReadIndices(ctx, 0, 3)
	must(e)
	if !bytes.Equal(p, decoded) {
		t.Fatal("spec wrap control")
	}
	must(v.Close())
}
