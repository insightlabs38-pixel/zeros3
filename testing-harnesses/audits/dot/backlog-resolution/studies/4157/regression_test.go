package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeGLBAccessor4148(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	lim := GLBAccessorLimits{SourceBytes: 32 << 20, JSONBytes: 8 << 20, AccessorBytes: 32 << 20, ReadBytes: 16 << 20, JSONDepth: 256, Accessors: 10000, BufferViews: 10000, SparseEntries: 1 << 20}
	type expect struct {
		SHA             string
		Bytes, Elements int64
		Type            string
		Component       int
		Normalized      bool
		Sparse          int
		Opaque          string
	}
	var result struct {
		Sources []struct {
			Name, SHA   string
			SourceBytes int64
			Accessors   []expect
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4147/out/result.json")
	must(e)
	must(json.Unmarshal(b, &result))
	type item struct {
		name      string
		b         []byte
		h         [32]byte
		accessors []expect
	}
	var items []item
	var sparse []expect
	add := func(name, dir, expected string, aa []expect) {
		p, e := os.ReadFile(filepath.Join(dir, name))
		must(e)
		h := sha256.Sum256(p)
		if fmt.Sprintf("%x", h) != expected {
			t.Fatal("source identity", name)
		}
		items = append(items, item{name, p, h, aa})
	}
	for _, r := range result.Sources {
		if strings.HasSuffix(r.Name, ".glb") {
			add(r.Name, os.Getenv("ZS4147_INPUT"), r.SHA, r.Accessors)
		}
		if strings.HasPrefix(r.Name, "SimpleSparseAccessor") {
			sparse = r.Accessors
		}
	}
	var fixtures struct {
		Fixtures []struct {
			Name, SHA string
			Bytes     int64
		}
		MatrixAccessorSHA string
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4148/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &fixtures))
	for _, f := range fixtures.Fixtures {
		aa := sparse
		if strings.HasPrefix(f.Name, "matrix") {
			aa = []expect{{SHA: fixtures.MatrixAccessorSHA, Bytes: 36, Elements: 2, Type: "MAT3", Component: 5123}}
		}
		add(f.Name, os.Getenv("ZS4148_FIXTURES"), f.SHA, aa)
	}
	if len(items) != 10 {
		t.Fatal("actual source inventory")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, q := range items {
		op := FileTreeOp{Op: "put", Path: "/" + q.name, Data: q.b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	total, queries := 0, 0
	var totalBytes int64
	for _, q := range items {
		started := time.Now()
		v, e := s.FileTreeOpenGLBAccessors(ctx, root.Tree, root.Gen, "/"+q.name, root.Commitment(), q.h, int64(len(q.b)), lim)
		must(e)
		if v.Accessors() != len(q.accessors) {
			t.Fatal("actual accessor count", q.name, v.Accessors(), len(q.accessors))
		}
		rng := rand.New(rand.NewSource(4148))
		var bytesRead int64
		for i, want := range q.accessors {
			info, e := v.Info(i)
			must(e)
			if info.Opaque || want.Opaque != "" || info.Count != want.Elements || info.ComponentType != want.Component || info.Type != want.Type || info.Sparse != want.Sparse || info.Normalized != want.Normalized {
				t.Fatal("accessor descriptor", q.name, i, info, want)
			}
			full, e := v.ReadElements(ctx, i, 0, info.Count)
			must(e)
			id, e := hex.DecodeString(want.SHA)
			must(e)
			h := sha256.Sum256(full)
			if !bytes.Equal(h[:], id) || int64(len(full)) != want.Bytes {
				t.Fatal("independent NumPy scalar proof", q.name, i)
			}
			bytesRead += int64(len(full))
			total++
			for k := 0; k < 32; k++ {
				off := rng.Int63n(info.Count)
				n := min(info.Count-off, []int64{1, 2, 4, 16, 64}[rng.Intn(5)])
				p, e := v.ReadElements(ctx, i, off, n)
				must(e)
				if !bytes.Equal(p, full[off*info.ElementBytes:(off+n)*info.ElementBytes]) {
					t.Fatal("selected exact", q.name, i)
				}
				queries++
			}
		}
		if strings.HasPrefix(q.name, "Box--") {
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					a := i % v.Accessors()
					info, e := v.Info(a)
					if e != nil {
						t.Error(e)
						return
					}
					p, e := v.ReadElements(ctx, a, 0, info.Count)
					if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != q.accessors[a].SHA {
						t.Error("concurrent exact")
					}
				}(i)
			}
			wg.Wait()
			bad := q.h
			bad[0] ^= 1
			if x, e := s.FileTreeOpenGLBAccessors(ctx, root.Tree, root.Gen, "/"+q.name, root.Commitment(), bad, int64(len(q.b)), lim); e == nil {
				x.Close()
				t.Fatal("wrong source identity")
			}
			l := lim
			l.JSONBytes = 1
			if x, e := s.FileTreeOpenGLBAccessors(ctx, root.Tree, root.Gen, "/"+q.name, root.Commitment(), q.h, int64(len(q.b)), l); e == nil {
				x.Close()
				t.Fatal("JSON bound")
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			if _, e := v.ReadElements(c, 0, 0, 1); e == nil {
				t.Fatal("canceled projection")
			}
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			op := FileTreeOp{Op: "put", Path: "/" + q.name, Data: []byte("changed")}
			must(w.Apply(&op))
			_, e = w.Commit()
			must(e)
			must(w.Close())
			info, e := v.Info(0)
			must(e)
			p, e := v.ReadElements(ctx, 0, 0, info.Count)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(p)) != q.accessors[0].SHA {
				t.Fatal("old pinned source")
			}
		}
		totalBytes += bytesRead
		must(v.Close())
		if _, e = v.ReadElements(ctx, 0, 0, 1); e == nil {
			t.Fatal("closed selection")
		}
		t.Logf("actual/control GLB %s accessors=%d exact full projection bytes=%d openAndSelectedNS=%d", q.name, len(q.accessors), bytesRead, time.Since(started).Nanoseconds())
	}
	if total != 631 || queries != 20192 {
		t.Fatal("actual accessor inventory", total, queries)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual 8 GLB plus 2 explicit derived/padding controls, %d accessors, %d exact selected, %d full projected bytes", total, queries, totalBytes)
	// Exact parser controls, no broad schema-validation claim.
	for _, b := range [][]byte{[]byte(`{"asset":{"version":"2.0","version":"2.0"}}`), []byte(`{"asset":{"version":"2.0"}}{}`)} {
		if glbJSONUnique(b, 256) == nil {
			t.Fatal("ambiguous JSON accepted")
		}
	}
	if glbCoreJSONKeys([]byte(`{"asset":{"Version":"2.0"}}`)) == nil {
		t.Fatal("ambiguous geometry member")
	}
	if glbGridFits(46, 0, 2, 24, 22) != true || glbGridFits(45, 0, 2, 24, 22) {
		t.Fatal("matrix padding extent")
	}
}

// Very large logical sparse geometry is a controlled envelope, not a claim
// that these bytes are an independent upstream GLB producer workload.
func TestBacklogNativeGLBSparseScale4148(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const count int64 = 1 << 30
	positions := []uint32{0, 1 << 29, uint32(count - 1)}
	values := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	makeSource := func(indices []uint32, required bool) []byte {
		bin := []byte{}
		for _, i := range indices {
			bin = binary.LittleEndian.AppendUint32(bin, i)
		}
		bin = append(bin, values...)
		d := map[string]any{"asset": map[string]any{"version": "2.0"}, "buffers": []any{map[string]int{"byteLength": len(bin)}}, "bufferViews": []any{map[string]int{"buffer": 0, "byteOffset": 0, "byteLength": len(indices) * 4}, map[string]int{"buffer": 0, "byteOffset": len(indices) * 4, "byteLength": len(values)}}, "accessors": []any{map[string]any{"componentType": 5125, "count": count, "type": "SCALAR", "sparse": map[string]any{"count": len(indices), "indices": map[string]int{"bufferView": 0, "componentType": 5125}, "values": map[string]int{"bufferView": 1}}}}}
		if required {
			d["extensionsRequired"] = []string{"VENDOR_unmodeled_storage"}
		}
		j, e := json.Marshal(d)
		must(e)
		for len(j)%4 != 0 {
			j = append(j, ' ')
		}
		for len(bin)%4 != 0 {
			bin = append(bin, 0)
		}
		b := append([]byte("glTF"), binary.LittleEndian.AppendUint32(nil, 2)...)
		b = binary.LittleEndian.AppendUint32(b, uint32(12+8+len(j)+8+len(bin)))
		b = binary.LittleEndian.AppendUint32(b, uint32(len(j)))
		b = binary.LittleEndian.AppendUint32(b, 0x4e4f534a)
		b = append(b, j...)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(bin)))
		b = binary.LittleEndian.AppendUint32(b, 0x004e4942)
		return append(b, bin...)
	}
	valid := makeSource(positions, false)
	bad := makeSource([]uint32{0, 0, uint32(count - 1)}, false)
	opaque := makeSource(positions, true)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for i, b := range [][]byte{valid, bad, opaque} {
		op := FileTreeOp{Op: "put", Path: fmt.Sprintf("/%d", i), Data: b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	l := GLBAccessorLimits{SourceBytes: 1 << 20, JSONBytes: 1 << 20, AccessorBytes: 8 << 30, ReadBytes: 64, JSONDepth: 64, Accessors: 4, BufferViews: 4, SparseEntries: 3}
	open := func(i int, b []byte) (*GLBAccessorView, error) {
		return s.FileTreeOpenGLBAccessors(ctx, root.Tree, root.Gen, fmt.Sprintf("/%d", i), root.Commitment(), sha256.Sum256(b), int64(len(b)), l)
	}
	v, e := open(0, valid)
	must(e)
	info, e := v.Info(0)
	must(e)
	if info.Count != count || info.Sparse != 3 {
		t.Fatal("virtual metadata")
	}
	for i, p := range positions {
		got, e := v.ReadElements(ctx, 0, int64(p), 1)
		must(e)
		if !bytes.Equal(got, values[i*4:i*4+4]) {
			t.Fatal("sparse point")
		}
	}
	gap, e := v.ReadElements(ctx, 0, 1, 16)
	must(e)
	if !bytes.Equal(gap, make([]byte, 64)) {
		t.Fatal("virtual zero extent")
	}
	if _, e = v.ReadElements(ctx, 0, 0, count); e == nil {
		t.Fatal("selected byte budget")
	}
	must(v.Close())
	if x, e := open(1, bad); e == nil {
		x.Close()
		t.Fatal("nonascending sparse coordinates")
	}
	x, e := open(2, opaque)
	must(e)
	inf, e := x.Info(0)
	must(e)
	if !inf.Opaque {
		t.Fatal("unknown required extension not opaque")
	}
	if _, e = x.ReadElements(ctx, 0, 0, 1); e == nil {
		t.Fatal("opaque typed read")
	}
	must(x.Close())
	t.Logf("controlled virtual sparse accessor %d scalar elements, %d logical bytes, %d actual GLB source bytes, three exact values and zero ranges", count, count*4, len(valid))
}
