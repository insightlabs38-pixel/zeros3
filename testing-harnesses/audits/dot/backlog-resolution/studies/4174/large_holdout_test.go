package main

import (
	"bytes"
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
	"testing"
	"time"
)

func TestBacklogNativeCompositeTar4125(t *testing.T) {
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
			t.Fatal("identity")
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
	b, e := os.ReadFile(os.Getenv("ZS4125_MANIFEST"))
	must(e)
	must(json.Unmarshal(b, &fixture))
	load := func(p string, n int64, h string) []byte {
		t.Helper()
		v, e := os.ReadFile(filepath.Join(os.Getenv("ZS4125_INPUT"), p))
		must(e)
		if int64(len(v)) != n || sha256.Sum256(v) != hash(h) {
			t.Fatal("fixture identity")
		}
		return v
	}
	if len(fixture.Members) != 17 || len(fixture.Archives) != 2 {
		t.Fatal("actual inventory")
	}
	names := make([]string, 0, len(fixture.Members))
	for k := range fixture.Members {
		names = append(names, k)
	}
	sort.Strings(names)
	var sources []FASTAFileImportSource
	for _, k := range names {
		q := fixture.Members[k]
		v := load(q.Path, q.Bytes, q.SHA)
		sources = append(sources, FASTAFileImportSource{k, bytes.NewReader(v), q.Bytes, hash(q.SHA)})
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	ctx := context.Background()
	lim := FASTAFileImportLimits{FileBytes: 32 << 20, TotalFileBytes: 64 << 20, RecordBytes: 32 << 20, TotalEncodedBytes: 64 << 20, TotalLayoutBytes: 16 << 20, Files: 32, Records: 128, Runs: 100000, LineBytes: 1 << 20}
	out, e := s.FileTreeImportExactFASTA(ctx, sources, lim)
	must(e)
	entries := map[string]FASTAFileImportEntry{}
	for _, r := range out.Entries {
		entries[r.Name] = r
	}
	w, e := s.FileTreeOpen(out.Root.Tree, out.Root.Gen)
	must(e)
	type check struct {
		raw         []byte
		path        string
		manifestSHA [32]byte
	}
	var checks []check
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
			if span.Kind != "member" {
				t.Fatal("span kind")
			}
			j, ok := idx[span.Member]
			if !ok {
				r, ok := entries[span.Member]
				if !ok {
					t.Fatal("source member")
				}
				j = len(m.Sources)
				idx[span.Member] = j
				m.Sources = append(m.Sources, CompositeByteSource{"fasta", r.LayoutPath, r.SourceSize, r.SourceSHA, r.LayoutSHA})
			}
			m.Spans = append(m.Spans, CompositeByteSpan{j, span.Offset, span.Length})
		}
		var b []byte
		if i==0 {b,e=EncodeCompositeByteManifest(m)} else {b,e=json.Marshal(m)}
		must(e)
		p := fmt.Sprintf("/composite-%d", i)
		put(p, b)
		checks = append(checks, check{raw, p, sha256.Sum256(b)})
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	if root.Gen != out.Root.Gen+1 {
		t.Fatal("atomic augmentation")
	}
	old, e := s.FileTreeOpenReader(root.Tree, out.Root.Gen)
	must(e)
	if _, e := old.Open(checks[0].path); e == nil {
		t.Fatal("previous generation changed")
	}
	must(old.Close())
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	vlim := CompositeByteLimits{OutputBytes: 32 << 20, ManifestBytes: 2 << 20, TotalSourceBytes: 64 << 20, Sources: 32, Spans: 1024, TotalFASTAEncodedBytes: 64 << 20, TotalFASTALayoutBytes: 8 << 20, TotalFASTAExceptions: 1 << 20, FASTA: FASTAFileViewLimits{FileBytes: 32 << 20, LayoutBytes: 2 << 20, TotalEncodedBytes: 32 << 20, Records: 64, Runs: 100000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{32 << 20, 32 << 20, 1 << 20}}}
	queries := 0
	var openNS, readNS time.Duration
	for i, q := range checks {
		h := sha256.Sum256(q.raw)
		start := time.Now()
		v, e := s.FileTreeOpenCompositeBytes(ctx, root.Tree, root.Gen, q.path, root.Commitment(), q.manifestSHA, h, int64(len(q.raw)), vlim)
		must(e)
		openNS += time.Since(start)
		got := sha256.New()
		n, e := io.Copy(got, io.NewSectionReader(v, 0, v.Size()))
		must(e)
		if n != int64(len(q.raw)) || !bytes.Equal(got.Sum(nil), h[:]) {
			t.Fatal("whole original archive")
		}
		rng := rand.New(rand.NewSource(int64(4125 + i)))
		for _, size := range []int{1, 4096, 65536, 1048576} {
			for j := 0; j < 32; j++ {
				off := rng.Intn(len(q.raw) - size + 1)
				if j == 0 {
					off = 0
				}
				if j == 1 {
					off = len(q.raw) - size
				}
				p := make([]byte, size)
				start = time.Now()
				n, e := v.ReadAt(p, int64(off))
				readNS += time.Since(start)
				if n != size || e != nil || !bytes.Equal(p, q.raw[off:off+size]) {
					t.Fatal("range archive identity")
				}
				queries++
			}
		}
		must(v.Close())
		refuse := func(r, man, sha [32]byte, l CompositeByteLimits) {
			t.Helper()
			if bad, e := s.FileTreeOpenCompositeBytes(ctx, root.Tree, root.Gen, q.path, r, man, sha, int64(len(q.raw)), l); e == nil {
				bad.Close()
				t.Fatal("identity/limit accepted")
			}
		}
		refuse([32]byte{1}, q.manifestSHA, h, vlim)
		refuse(root.Commitment(), [32]byte{1}, h, vlim)
		refuse(root.Commitment(), q.manifestSHA, [32]byte{1}, vlim)
		short := vlim
		short.Spans = 1
		refuse(root.Commitment(), q.manifestSHA, h, short)
		short = vlim
		short.TotalFASTAEncodedBytes = 1
		refuse(root.Commitment(), q.manifestSHA, h, short)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("two actual distinct original raw tar containers, 17 unique verified file-layout sources, %d exact selected ranges, full source hash/reopen/generation/caps; openNS=%d readNS=%d", queries, openNS.Nanoseconds(), readNS.Nanoseconds())
}
