package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeFASTARecordView4115(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		Sources []struct{ Raw, Map struct{ Path, SHA string } }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4094/out/result.json")
	must(e)
	must(json.Unmarshal(b, &m))
	load := func(p string) []byte {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4115_MASKED"), p))
		must(e)
		return b
	}
	type item struct {
		raw                                 []byte
		cp, sp                              string
		wire, caseWire, canonical, original [32]byte
	}
	var items []item
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	put := func(path string, data []byte) {
		t.Helper()
		op := FileTreeOp{Op: "put", Path: path, Data: data}
		must(w.Apply(&op))
	}
	add := func(raw, core, side []byte) {
		enc, e := EncodeExactFASTARecord(raw, int64(len(raw))+1)
		must(e)
		if core != nil && !bytes.Equal(enc.Core, core) || side != nil && !bytes.Equal(enc.Case, side) {
			t.Fatal("independent producer wire")
		}
		it := item{raw: raw, cp: fmt.Sprintf("/core-%d", len(items)), wire: sha256.Sum256(enc.Core), canonical: enc.CoreSHA, original: enc.OriginalSHA}
		put(it.cp, enc.Core)
		if len(enc.Case) > 0 {
			it.sp = fmt.Sprintf("/case-%d", len(items))
			it.caseWire = sha256.Sum256(enc.Case)
			put(it.sp, enc.Case)
		}
		items = append(items, it)
	}
	for _, q := range m.Sources {
		body := load(q.Raw.Path)
		if fmt.Sprintf("%x", sha256.Sum256(body)) != q.Raw.SHA {
			t.Fatal("source identity")
		}
		raw := bytes.ReplaceAll(body[bytes.IndexByte(body, '\n')+1:], []byte{'\n'}, nil)
		raw = bytes.ReplaceAll(raw, []byte{'\r'}, nil)
		var mv struct{ Core, Case string }
		must(json.Unmarshal(load(q.Map.Path), &mv))
		core := load("core/" + mv.Core + ".fas")
		var side []byte
		if mv.Case != "" {
			side = load("side/" + mv.Case + ".case")
		}
		add(raw, core, side)
	}
	// Independent native source is dense in non-ACGT symbols and exercises raw fallback.
	owner, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	add(owner[:256<<10], nil, nil)
	add(nil, nil, nil)
	add([]byte("aCGtn-N\x00\xff\nZz"), nil, nil)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	lim := FASTARecordViewLimits{RecordBytes: 16 << 20, EncodedBytes: 32 << 20, MaxExceptions: 1 << 20}
	open := func(ctx context.Context, it item, r, wire, side, canonical, orig [32]byte, l FASTARecordViewLimits) (*FASTARecordView, error) {
		return s.FileTreeOpenFASTARecord(ctx, root.Tree, root.Gen, it.cp, it.sp, r, wire, side, canonical, orig, l)
	}
	ctx := context.Background()
	nsel := 0
	var openNS, queryNS time.Duration
	for i, it := range items {
		start := time.Now()
		v, e := open(ctx, it, root.Commitment(), it.wire, it.caseWire, it.canonical, it.original, lim)
		must(e)
		openNS += time.Since(start)
		if v.Size() != int64(len(it.raw)) {
			t.Fatal("size")
		}
		rng := rand.New(rand.NewSource(int64(4115 + i)))
		for _, size := range []int{1, 7, 4096, 65536, 131077} {
			if len(it.raw) == 0 {
				break
			}
			size = min(size, len(it.raw))
			for j := 0; j < 24; j++ {
				off := rng.Intn(len(it.raw) - size + 1)
				if j == 0 {
					off = 0
				}
				if j == 1 {
					off = len(it.raw) - size
				}
				p := make([]byte, size)
				start = time.Now()
				n, e := v.ReadAt(p, int64(off))
				queryNS += time.Since(start)
				if n != size || e != nil || !bytes.Equal(p, it.raw[off:off+size]) {
					t.Fatal("selected", i, off, size, n, e)
				}
				nsel++
			}
		}
		p := make([]byte, 7)
		off := max(0, len(it.raw)-3)
		n, e := v.ReadAt(p, int64(off))
		if n != len(it.raw)-off || e != io.EOF || !bytes.Equal(p[:n], it.raw[off:]) {
			t.Fatal("EOF", n, e)
		}
		if n, e := v.ReadAt(p, -1); n != 0 || e == nil {
			t.Fatal("negative")
		}
		if n, e := v.ReadAt(nil, 0); n != 0 || e != nil {
			t.Fatal("zero-length")
		}
		if len(it.raw) > 0 {
			var wg sync.WaitGroup
			for j := 0; j < 4; j++ {
				wg.Add(1)
				go func(j int) {
					defer wg.Done()
					off := len(it.raw) * j / 4
					want := min(4096, len(it.raw)-off)
					p := make([]byte, want)
					n, e := v.ReadAt(p, int64(off))
					if n != want || e != nil || !bytes.Equal(p, it.raw[off:off+want]) {
						t.Error("concurrent read", n, e)
					}
				}(j)
			}
			wg.Wait()
		}
		if i == 0 {
			// New generation changes the encoded object. Existing pinned reader remains exact.
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			op := FileTreeOp{Op: "put", Path: it.cp, Data: []byte("replacement")}
			must(w.Apply(&op))
			next, e := w.Commit()
			must(e)
			must(w.Close())
			if next.Gen <= root.Gen {
				t.Fatal("generation")
			}
			p := make([]byte, 4096)
			if n, e := v.ReadAt(p, 11); n != len(p) || e != nil || !bytes.Equal(p, it.raw[11:11+len(p)]) {
				t.Fatal("old pin", n, e)
			}
			if bad, e := s.FileTreeOpenFASTARecord(ctx, root.Tree, next.Gen, it.cp, it.sp, next.Commitment(), it.wire, it.caseWire, it.canonical, it.original, lim); e == nil {
				bad.Close()
				t.Fatal("new generation accepted wrong wire")
			}
		}
		must(v.Close())
		must(v.Close())
		if n, e := v.ReadAt(p, 0); n != 0 || e == nil {
			t.Fatal("closed")
		}
	}
	it := items[0]
	reject := func(label string, ctx context.Context, r, wire, side, canonical, orig [32]byte, l FASTARecordViewLimits) {
		t.Helper()
		v, e := open(ctx, it, r, wire, side, canonical, orig, l)
		if e == nil {
			v.Close()
			t.Fatal(label)
		}
	}
	r := root.Commitment()
	bad := [32]byte{1}
	reject("root", ctx, bad, it.wire, it.caseWire, it.canonical, it.original, lim)
	reject("wire", ctx, r, bad, it.caseWire, it.canonical, it.original, lim)
	reject("case", ctx, r, it.wire, bad, it.canonical, it.original, lim)
	reject("canonical", ctx, r, it.wire, it.caseWire, bad, it.original, lim)
	reject("original", ctx, r, it.wire, it.caseWire, it.canonical, bad, lim)
	smaller := lim
	smaller.RecordBytes = int64(len(it.raw)) - 1
	reject("record limit", ctx, r, it.wire, it.caseWire, it.canonical, it.original, smaller)
	smaller = lim
	smaller.EncodedBytes = 5
	reject("encoded limit", ctx, r, it.wire, it.caseWire, it.canonical, it.original, smaller)
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	reject("cancellation", cctx, r, it.wire, it.caseWire, it.canonical, it.original, lim)
	t.Logf("actual six producer records plus native owner raw fallback, empty and arbitrary byte controls; %d exact ranges, openNS=%d queryNS=%d, old-generation, identity, budget and concurrency controls", nsel, openNS.Nanoseconds(), queryNS.Nanoseconds())
}
