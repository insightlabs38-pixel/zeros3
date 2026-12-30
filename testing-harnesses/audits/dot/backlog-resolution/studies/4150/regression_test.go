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
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeGLBFamilyReference4150(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Name, SHA string
		Size      int64
		Segments  []struct {
			Offset, Size int64
			SHA          string
		}
	}
	a, e := os.ReadFile("/tmp/zs-resume/studies/4150/out/partition-manifest.json")
	must(e)
	must(json.Unmarshal(a, &m))
	if len(m) != 29 {
		t.Fatal("actual source inventory")
	}
	data := map[string][]byte{}
	for _, q := range m {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4147_INPUT"), q.Name))
		must(e)
		if int64(len(b)) != q.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
			t.Fatal("exact actual source")
		}
		data[q.Name] = b
	}
	alloc := func(dir string) int64 {
		var count int64
		must(filepath.Walk(dir, func(_ string, f os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if x, ok := f.Sys().(*syscall.Stat_t); ok {
				count += x.Blocks * 512
			}
			return nil
		}))
		return count
	}
	for _, split := range []bool{false, true} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		w, e := s.fileTreeNew()
		must(e)
		start := time.Now()
		seen := map[[32]byte]bool{}
		manifest := map[string][32]byte{}
		manifestTotal := 0
		occ := 0
		put := func(path string, b []byte) { op := FileTreeOp{Op: "put", Path: path, Data: b}; must(w.Apply(&op)) }
		for i, q := range m {
			b := data[q.Name]
			if !split {
				put(fmt.Sprintf("/raw-%d", i), b)
				continue
			}
			cm := CompositeByteManifest{Version: 1}
			idx := map[[32]byte]int{}
			var off int64
			for _, span := range q.Segments {
				if span.Offset != off || span.Size <= 0 || span.Size > q.Size-off {
					t.Fatal("partition extent")
				}
				p := b[off : off+span.Size]
				digest := sha256.Sum256(p)
				if fmt.Sprintf("%x", digest) != span.SHA {
					t.Fatal("partition identity")
				}
				path := fmt.Sprintf("/part-%x", digest)
				if !seen[digest] {
					put(path, p)
					seen[digest] = true
				}
				k, ok := idx[digest]
				if !ok {
					k = len(cm.Sources)
					idx[digest] = k
					cm.Sources = append(cm.Sources, CompositeByteSource{Kind: "raw", Path: path, Size: span.Size, SHA: digest})
				}
				cm.Spans = append(cm.Spans, CompositeByteSpan{Source: k, Length: span.Size})
				off += span.Size
				occ++
			}
			if off != q.Size {
				t.Fatal("complete partition")
			}
			wire, e := json.Marshal(cm)
			must(e)
			manifest[q.Name] = sha256.Sum256(wire)
			manifestTotal += len(wire)
			put(fmt.Sprintf("/manifest-%d", i), wire)
		}
		root, e := w.Commit()
		must(e)
		must(w.Close())
		elapsed := time.Since(start).Nanoseconds()
		s.sealSegments()
		must(s.Close())
		physical := alloc(dir)
		s, e = OpenStore(dir)
		must(e)
		start = time.Now()
		queries := 0
		rng := rand.New(rand.NewSource(4150))
		for i, q := range m {
			source := data[q.Name]
			h := sha256.Sum256(source)
			var rr io.ReaderAt
			var closer io.Closer
			if split {
				l := CompositeByteLimits{OutputBytes: 16 << 20, ManifestBytes: 4 << 20, TotalSourceBytes: 32 << 20, Sources: 10000, Spans: 10000}
				v, e := s.FileTreeOpenCompositeBytes(ctx, root.Tree, root.Gen, fmt.Sprintf("/manifest-%d", i), root.Commitment(), manifest[q.Name], h, q.Size, l)
				must(e)
				rr = v
				closer = v
			} else {
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				f, e := rd.Open(fmt.Sprintf("/raw-%d", i))
				must(e)
				rr = f
				closer = rd
			}
			hh := sha256.New()
			n, e := io.Copy(hh, io.NewSectionReader(rr, 0, q.Size))
			must(e)
			if n != q.Size || !bytes.Equal(hh.Sum(nil), h[:]) {
				t.Fatal("full source exact")
			}
			for k := 0; k < 32; k++ {
				off := rng.Int63n(q.Size)
				if k < len(q.Segments) {
					off = max(int64(0), q.Segments[k].Offset-3)
				}
				length := min(int64(4096), q.Size-off)
				b := make([]byte, length)
				n, e := rr.ReadAt(b, off)
				if n != len(b) || e != nil || !bytes.Equal(b, source[off:off+length]) {
					t.Fatal("selected exact")
				}
				queries++
			}
			must(closer.Close())
		}
		verifyNS := time.Since(start).Nanoseconds()
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(s.Close())
		t.Logf("actual split=%t sources=%d uniquePart=%d partOccurrences=%d manifestBytes=%d allocated=%d publishNS=%d exactOpenReadNS=%d selected=%d", split, len(m), len(seen), occ, manifestTotal, physical, elapsed, verifyNS, queries)
	}
}
