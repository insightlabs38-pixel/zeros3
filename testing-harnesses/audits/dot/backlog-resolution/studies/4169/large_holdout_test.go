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
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeCBORWire4166(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var mf struct {
		SourceSHA    string `json:"source_sha"`
		SourceBytes  int64  `json:"source_bytes"`
		DirectorySHA string `json:"directory_sha"`
		Roots        []int
		Items        int
		Provenance   []struct {
			Name, SHA, Kind string
			Bytes           int
		}
	}
	a, e := os.ReadFile("/tmp/zs-resume/studies/4165/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(a, &mf))
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4165_FIXTURES"), "sequence.cbor"))
	must(e)
	h := sha256.Sum256(raw)
	if fmt.Sprintf("%x", h) != mf.SourceSHA || int64(len(raw)) != mf.SourceBytes {
		t.Fatal("actual source identity")
	}
	d, e := os.ReadFile(filepath.Join(os.Getenv("ZS4165_FIXTURES"), "directory.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(d)) != mf.DirectorySHA {
		t.Fatal("oracle directory")
	}
	var expected []struct {
		Offset, Size, Head           int64
		Major, Additional            byte
		Argument                     uint64
		Indefinite                   bool
		Parent, Children, SubtreeEnd int
		SHA                          string
	}
	must(json.Unmarshal(d, &expected))
	if len(expected) != 43459 || mf.Items != 43459 || len(mf.Roots) != 133 {
		t.Fatal("actual inventory")
	}
	l := CBORWireLimits{SourceBytes: 4 << 20, ItemBytes: 4 << 20, ReadBytes: 4 << 20, Items: 100000, Roots: 1000, Depth: 256}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	put := func(path string, b []byte) { op := FileTreeOp{Op: "put", Path: path, Data: b}; must(w.Apply(&op)) }
	put("/sequence", raw)
	put("/empty", nil)
	put("/single", []byte{1})
	text := append(bytes.Repeat([]byte("x"), 32766), []byte("🌎")...)
	wide := []byte{0x7a}
	wide = binary.BigEndian.AppendUint32(wide, uint32(len(text)))
	wide = append(wide, text...)
	put("/wide", wide)
	malformed := []string{"f818", "bf6161ff", "5f6161ff", "61ff", "4201", "ff", "1c", "c0", "9bffffffffffffffff", "7f61f0619fff"}
	for i, h := range malformed {
		b, e := hex.DecodeString(h)
		must(e)
		put(fmt.Sprintf("/bad-%d", i), b)
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	start := time.Now()
	v, e := s.FileTreeOpenCBORWire(ctx, root.Tree, root.Gen, "/sequence", root.Commitment(), h, int64(len(raw)), false, l)
	must(e)
	openNS := time.Since(start).Nanoseconds()
	if v.Items() != len(expected) || v.Roots() != len(mf.Roots) {
		t.Fatal("directory counts")
	}
	for i, q := range expected {
		got, e := v.Info(i)
		must(e)
		expected := CBORWireItem{q.Offset, q.Size, q.Head, q.Major, q.Additional, q.Argument, q.Indefinite, q.Parent, q.Children, q.SubtreeEnd}
		if got != expected {
			t.Fatal("independent wire directory", i, got, expected)
		}
	}
	for i, index := range mf.Roots {
		id, e := v.Root(i)
		must(e)
		if id != index {
			t.Fatal("root ordinal")
		}
		p, e := v.ReadItem(ctx, id)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(p)) != mf.Provenance[i].SHA {
			t.Fatal("root wire exact")
		}
	}
	rng := rand.New(rand.NewSource(4166))
	for i := 0; i < 1024; i++ {
		index := rng.Intn(len(expected))
		q := expected[index]
		p, e := v.ReadItem(ctx, index)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(p)) != q.SHA {
			t.Fatal("selected item exact")
		}
		off := rng.Int63n(q.Size)
		n := min(int64(128), q.Size-off)
		p, e = v.ReadItemRange(ctx, index, off, n)
		must(e)
		if !bytes.Equal(p, raw[q.Offset+off:q.Offset+off+n]) {
			t.Fatal("selected range")
		}
		if q.Children > 0 {
			ordinal := rng.Intn(q.Children)
			j := index + 1
			for k := 0; k < ordinal; k++ {
				j = expected[j].SubtreeEnd
			}
			c, e := v.Child(index, ordinal)
			must(e)
			if c != j {
				t.Fatal("direct child ordinal")
			}
		}
	}
	for i, p := range mf.Provenance {
		if p.Name == "control-2" {
			idx := mf.Roots[i]
			matches, e := v.FindEncodedMapKey(ctx, idx, []byte{0x61, 'a'}, 2)
			must(e)
			if len(matches) != 2 {
				t.Fatal("raw duplicate keys")
			}
			for k, id := range matches {
				b, e := v.ReadItem(ctx, id)
				must(e)
				if !bytes.Equal(b, []byte{byte(k + 1)}) {
					t.Fatal("duplicate key values")
				}
			}
			if _, e = v.FindEncodedMapKey(ctx, idx, []byte{0x61, 'a'}, 1); e == nil {
				t.Fatal("matches cap")
			}
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			q := expected[i*1000]
			p, e := v.ReadItem(ctx, i*1000)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != q.SHA {
				t.Error("concurrent selected")
			}
		}(i)
	}
	wg.Wait()
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	op := FileTreeOp{Op: "put", Path: "/sequence", Data: []byte("new generation")}
	must(w.Apply(&op))
	_, e = w.Commit()
	must(e)
	must(w.Close())
	p, e := v.ReadItem(ctx, mf.Roots[0])
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(p)) != mf.Provenance[0].SHA {
		t.Fatal("old generation")
	}
	must(v.Close())
	if _, e = v.ReadItem(ctx, 0); e == nil {
		t.Fatal("closed read")
	}
	if x, e := s.FileTreeOpenCBORWire(ctx, root.Tree, root.Gen, "/sequence", root.Commitment(), h, int64(len(raw)), true, l); e == nil {
		x.Close()
		t.Fatal("multiple root single claim")
	}
	bad := l
	bad.Items = 10
	if x, e := s.FileTreeOpenCBORWire(ctx, root.Tree, root.Gen, "/sequence", root.Commitment(), h, int64(len(raw)), false, bad); e == nil {
		x.Close()
		t.Fatal("item cap")
	}
	bad = l
	bad.ItemBytes = 1
	if x, e := s.FileTreeOpenCBORWire(ctx, root.Tree, root.Gen, "/sequence", root.Commitment(), h, int64(len(raw)), false, bad); e == nil {
		x.Close()
		t.Fatal("item bytes cap")
	}
	for i, str := range malformed {
		b, e := hex.DecodeString(str)
		must(e)
		if x, e := s.FileTreeOpenCBORWire(ctx, root.Tree, root.Gen, fmt.Sprintf("/bad-%d", i), root.Commitment(), sha256.Sum256(b), int64(len(b)), false, l); e == nil {
			x.Close()
			t.Fatal("invalid syntax accepted", str)
		}
	}
	for _, q := range []struct {
		name   string
		b      []byte
		single bool
		roots  int
	}{{"/empty", nil, false, 0}, {"/single", []byte{1}, true, 1}, {"/wide", wide, true, 1}} {
		x, e := s.FileTreeOpenCBORWire(ctx, root.Tree, root.Gen, q.name, root.Commitment(), sha256.Sum256(q.b), int64(len(q.b)), q.single, l)
		must(e)
		if x.Roots() != q.roots {
			t.Fatal("empty/single/wide roots")
		}
		if q.roots != 0 {
			p, e := x.ReadItem(ctx, 0)
			must(e)
			if !bytes.Equal(p, q.b) {
				t.Fatal("wide exact")
			}
		}
		must(x.Close())
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual derived sequence %d bytes, %d roots, %d independent exact wire directory entries, 1024 selected item and range queries, openNS=%d", len(raw), len(mf.Roots), len(expected), openNS)
}
