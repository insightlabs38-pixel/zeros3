package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

type gzipSwitch4128 struct {
	a, b    []byte
	second  bool
	started bool
}

func (r *gzipSwitch4128) ReadAt(p []byte, off int64) (int, error) {
	if off == 0 {
		if r.started {
			r.second = true
		}
		r.started = true
	}
	b := r.a
	if r.second {
		b = r.b
	}
	return bytes.NewReader(b).ReadAt(p, off)
}
func TestBacklogNativeExactGzipRanges4164(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	hash := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		must(e)
		if len(b) != 32 {
			t.Fatal("SHA")
		}
		var h [32]byte
		copy(h[:], b)
		return h
	}
	type archive struct {
		Name, RawPath, RawSHA, LiteralPath, LiteralSHA string
		RawBytes, LiteralBytes                         int64
		Spans                                          []struct {
			Kind, Member   string
			Offset, Length int64
		}
	}
	var fixture struct {
		Members map[string]struct {
			Path, SHA string
			Bytes     int64
		}
		Archives []archive
	}
	b, e := os.ReadFile(os.Getenv("ZS4164_MANIFEST"))
	must(e)
	must(json.Unmarshal(b, &fixture))
	load := func(p string, n int64, h string) []byte {
		t.Helper()
		v, e := os.ReadFile(filepath.Join(os.Getenv("ZS4164_INPUT"), p))
		must(e)
		if int64(len(v)) != n || sha256.Sum256(v) != hash(h) {
			t.Fatal("fixture source")
		}
		return v
	}
	var gzManifest struct {
		Results []struct {
			Name, WireSHA, DecodedSHA string
			WireBytes, DecodedBytes   int64
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4123/out/result.json")
	must(e)
	must(json.Unmarshal(b, &gzManifest))
	type orig struct {
		name              string
		wire              []byte
		wireSHA, plainSHA [32]byte
		plainSize         int64
	}
	var originals []orig
	var whole []byte
	for _, q := range gzManifest.Results {
		wire, e := os.ReadFile(filepath.Join(os.Getenv("ZS4164_ORIGINAL"), q.Name))
		must(e)
		if int64(len(wire)) != q.WireBytes || sha256.Sum256(wire) != hash(q.WireSHA) {
			t.Fatal("original wire")
		}
		r, e := gzip.NewReader(bytes.NewReader(wire))
		must(e)
		plain, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if int64(len(plain)) != q.DecodedBytes || sha256.Sum256(plain) != hash(q.DecodedSHA) {
			t.Fatal("independent plaintext")
		}
		if q.Name == "sacCer3.fa.gz" {
			whole = plain
		}
		originals = append(originals, orig{q.Name, wire, hash(q.WireSHA), hash(q.DecodedSHA), q.DecodedBytes})
	}
	if len(whole) == 0 || len(originals) != 3 || len(fixture.Archives) != 2 || len(fixture.Members) != 17 {
		t.Fatal("actual inventory")
	}
	names := make([]string, 0, len(fixture.Members))
	for k := range fixture.Members {
		names = append(names, k)
	}
	sort.Strings(names)
	mk := func() []FASTAFileImportSource {
		var src []FASTAFileImportSource
		for _, k := range names {
			q := fixture.Members[k]
			v := load(q.Path, q.Bytes, q.SHA)
			src = append(src, FASTAFileImportSource{k, bytes.NewReader(v), q.Bytes, hash(q.SHA)})
		}
		src = append(src, FASTAFileImportSource{"whole", bytes.NewReader(whole), int64(len(whole)), sha256.Sum256(whole)})
		return src
	}
	ctx := context.Background()
	ilim := FASTAFileImportLimits{FileBytes: 32 << 20, TotalFileBytes: 64 << 20, RecordBytes: 32 << 20, TotalEncodedBytes: 64 << 20, TotalLayoutBytes: 16 << 20, Files: 32, Records: 128, Runs: 100000, LineBytes: 1 << 20}
	fl := FASTAFileViewLimits{FileBytes: 32 << 20, LayoutBytes: 2 << 20, TotalEncodedBytes: 32 << 20, Records: 64, Runs: 100000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{32 << 20, 32 << 20, 1 << 20}}
	cl := CompositeByteLimits{OutputBytes: 32 << 20, ManifestBytes: 2 << 20, TotalSourceBytes: 64 << 20, Sources: 32, Spans: 1024, TotalFASTAEncodedBytes: 64 << 20, TotalFASTALayoutBytes: 8 << 20, TotalFASTAExceptions: 1 << 20, FASTA: fl}
	glim := ExactGzipSourceLimits{WireBytes: 16 << 20, RecipeBytes: 1 << 20, SourceBytes: 64 << 20, FASTA: fl, Composite: cl}
	alloc := func(dir string) int64 {
		var total int64
		must(filepath.Walk(dir, func(_ string, i os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if st, ok := i.Sys().(*syscall.Stat_t); ok {
				total += st.Blocks * 512
			}
			return nil
		}))
		return total
	}
	var allocations [2]int64
	for arm := 1; arm < 2; arm++ {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		imp, e := s.FileTreeImportExactFASTA(ctx, mk(), ilim)
		must(e)
		entries := map[string]FASTAFileImportEntry{}
		for _, r := range imp.Entries {
			entries[r.Name] = r
		}
		sources := map[string]CompositeByteSource{}
		w, e := s.FileTreeOpen(imp.Root.Tree, imp.Root.Gen)
		must(e)
		put := func(p string, b []byte) { op := FileTreeOp{Op: "put", Path: p, Data: b}; must(w.Apply(&op)) }
		for i, q := range fixture.Archives {
			raw := load(q.RawPath, q.RawBytes, q.RawSHA)
			lit := load(q.LiteralPath, q.LiteralBytes, q.LiteralSHA)
			lp := fmt.Sprintf("/literal-%d", i)
			put(lp, lit)
			m := CompositeByteManifest{Version: 1, Sources: []CompositeByteSource{{Kind: "raw", Path: lp, Size: q.LiteralBytes, SHA: hash(q.LiteralSHA)}}}
			idx := map[string]int{}
			for _, span := range q.Spans {
				if span.Kind == "literal" {
					m.Spans = append(m.Spans, CompositeByteSpan{0, span.Offset, span.Length})
					continue
				}
				j, ok := idx[span.Member]
				if !ok {
					r, ok := entries[span.Member]
					if !ok {
						t.Fatal("member")
					}
					j = len(m.Sources)
					idx[span.Member] = j
					m.Sources = append(m.Sources, CompositeByteSource{"fasta", r.LayoutPath, r.SourceSize, r.SourceSHA, r.LayoutSHA})
				}
				m.Spans = append(m.Spans, CompositeByteSpan{j, span.Offset, span.Length})
			}
			b, e := json.Marshal(m)
			must(e)
			p := fmt.Sprintf("/composite-%d", i)
			put(p, b)
			sources[q.Name] = CompositeByteSource{"composite", p, q.RawBytes, sha256.Sum256(raw), sha256.Sum256(b)}
		}
		x := entries["whole"]
		sources["sacCer3.fa.gz"] = CompositeByteSource{"fasta", x.LayoutPath, x.SourceSize, x.SourceSHA, x.LayoutSHA}
		paths := map[string]string{}
		recipeHashes := map[string][32]byte{}
		recipeBytes := 0
		started := time.Now()
		for i, o := range originals {
			src := sources[o.name]
			if src.Size != o.plainSize || src.SHA != o.plainSHA {
				t.Fatal("source binding")
			}
			p := fmt.Sprintf("/original-%d", i)
			paths[o.name] = p
			if arm == 0 {
				put(p, o.wire)
				continue
			}
			b, e := EncodeExactGzipSourceRecipe(ctx, bytes.NewReader(o.wire), int64(len(o.wire)), o.wireSHA, src, glim)
			must(e)
			put(p, b)
			recipeHashes[o.name] = sha256.Sum256(b)
			recipeBytes += len(b)
		}
		encoding := time.Since(started).Nanoseconds()
		root, e := w.Commit()
		must(e)
		must(w.Close())
		s.sealSegments()
		must(s.Close())
		allocations[arm] = alloc(dir)
		s, e = OpenStore(dir)
		must(e)
		start := time.Now()
		for _, o := range originals {
			p := paths[o.name]
			if arm == 0 {
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				f, e := rd.Open(p)
				must(e)
				b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				must(rd.Close())
				if !bytes.Equal(b, o.wire) {
					t.Fatal("baseline exact")
				}
				continue
			}
			v, e := s.FileTreeOpenExactGzipSource(ctx, root.Tree, root.Gen, p, root.Commitment(), recipeHashes[o.name], o.wireSHA, int64(len(o.wire)), glim)
			must(e)
			var b bytes.Buffer
			n, e := v.WriteTo(&b)
			must(e)
			if n != int64(len(o.wire)) || !bytes.Equal(b.Bytes(), o.wire) {
				t.Fatal("exact native original")
			}
			rng := rand.New(rand.NewSource(int64(len(o.wire))))
			h, e := repDFGzipHeader(bytes.NewReader(o.wire))
			must(e)
			for _, size := range []int{4096, 65536} {
				var traces [2]repCodecTrace
				var wall [2]time.Duration
				for j := 0; j < 32; j++ {
					off := rng.Intn(len(o.wire) - size + 1)
					if j == 0 {
						off = 0
					}
					if j == 1 {
						off = len(o.wire) - size
					}
					if j == 2 {
						off = max(0, len(h)-3)
					}
					for lane := 0; lane < 2; lane++ {
						arm := (lane + j) % 2
						var tr repCodecTrace
						p := make([]byte, size)
						now := time.Now()
						n, e := v.readAtTracePolicy(p, int64(off), &tr, arm == 1)
						wall[arm] += time.Since(now)
						if n != size || e != nil || !bytes.Equal(p, o.wire[off:off+size]) {
							t.Fatal("paired original wire", o.name, off, size, arm, n, e)
						}
						traces[arm].add(tr)
					}
				}
				t.Logf("actual %s selected=%d samples=32 baselinePlain=%d narrowPlain=%d baselineUnits=%d narrowUnits=%d baselineReplay=%d narrowReplay=%d baselineNS=%d narrowNS=%d", o.name, size, traces[0].PlainBytes, traces[1].PlainBytes, traces[0].Units, traces[1].Units, traces[0].OutBytes, traces[1].OutBytes, wall[0].Nanoseconds(), wall[1].Nanoseconds())
				if traces[0].Units != traces[1].Units || traces[0].OutBytes != traces[1].OutBytes {
					t.Fatal("unit/replay decisions changed")
				}
				if size == 4096 && traces[1].PlainBytes >= traces[0].PlainBytes {
					t.Fatal("no actual small-range demand benefit")
				}
			}
			for _, off := range []int{0, len(h) - 1, len(o.wire) - 8, len(o.wire) - 1} {
				p := make([]byte, min(1, len(o.wire)-off))
				var tr repCodecTrace
				n, e := v.readAtTrace(p, int64(off), &tr)
				if n != len(p) || e != nil || !bytes.Equal(p, o.wire[off:off+len(p)]) || tr.PlainBytes != 0 || tr.Units != 0 {
					t.Fatal("literal header/trailer", off, n, e, tr)
				}
			}
			edgeBuf := make([]byte, 7)
			edgeN, edgeErr := v.ReadAt(edgeBuf, int64(len(o.wire)-3))
			if edgeN != 3 || edgeErr != io.EOF || !bytes.Equal(edgeBuf[:edgeN], o.wire[len(o.wire)-3:]) {
				t.Fatal("EOF")
			}
			if edgeN, edgeErr = v.ReadAt(edgeBuf, -1); edgeN != 0 || edgeErr == nil {
				t.Fatal("negative range")
			}
			var wg sync.WaitGroup
			for j := 0; j < 4; j++ {
				wg.Add(1)
				go func(j int) {
					defer wg.Done()
					off := len(o.wire) * j / 4
					p := make([]byte, 4096)
					if n, e := v.ReadAt(p, int64(off)); n != len(p) || e != nil || !bytes.Equal(p, o.wire[off:off+len(p)]) {
						t.Error("concurrent compressed read", n, e)
					}
				}(j)
			}
			wg.Wait()

			c, cancel := context.WithCancel(ctx)
			cancel()
			b.Reset()
			if n, e := v.WriteToContext(c, &b); n != 0 || e == nil {
				t.Fatal("canceled writer")
			}
			must(v.Close())
			if n, e := v.ReadAt(make([]byte, 1), 0); n != 0 || e == nil {
				t.Fatal("closed compressed read")
			}
			b.Reset()
			if n, e := v.WriteTo(&b); n != 0 || e == nil {
				t.Fatal("closed writer")
			}
			if bad, e := s.FileTreeOpenExactGzipSource(ctx, root.Tree, root.Gen, p, root.Commitment(), recipeHashes[o.name], [32]byte{1}, int64(len(o.wire)), glim); e == nil {
				bad.Close()
				t.Fatal("wrong wire accepted")
			}
		}
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(s.Close())
		t.Logf("arm=%d actual allocated=%d recipeWireBytes=%d writeNS=%d readVerifyNS=%d", arm, allocations[arm], recipeBytes, encoding, time.Since(start).Nanoseconds())
	}
	t.Logf("three exact original gzip sources, 192 compressed selected ranges plus literal/EOF/concurrent controls, candidate native allocated=%d", allocations[1])
}
