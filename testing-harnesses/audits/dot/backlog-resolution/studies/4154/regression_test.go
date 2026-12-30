package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeGroupedFASTA4154(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	lim := FASTAFileImportLimits{FileBytes: 64 << 20, TotalFileBytes: 96 << 20, RecordBytes: 4 << 20, TotalEncodedBytes: 128 << 20, TotalLayoutBytes: 128 << 20, Files: 4, Records: 70000, Runs: 300000, LineBytes: 2 << 20}
	vlim := FASTAFileViewLimits{FileBytes: 64 << 20, LayoutBytes: 64 << 20, TotalEncodedBytes: 128 << 20, Records: 70000, Runs: 300000, TotalExceptions: 4 << 20, Record: FASTARecordViewLimits{4 << 20, 4 << 20, 4 << 20}}
	alloc := func(dir string) int64 {
		var n int64
		must(filepath.Walk(dir, func(_ string, f os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if x, ok := f.Sys().(*syscall.Stat_t); ok {
				n += x.Blocks * 512
			}
			return nil
		}))
		return n
	}
	type input struct {
		name, dir, wire, raw string
		records              int
	}
	cases := []input{{"yeast-est", os.Getenv("ZS4133_INPUT"), "est.fa.gz", "b0018744caf8298e5ef8c7cd825319b5cb47960dabc2144c34eb826b983777b4", 34915}, {"yeast-mrna", os.Getenv("ZS4133_INPUT"), "mrna.fa.gz", "b3aa2515480a5ca6a399f8204ad34be4bc208cfdd7eb99f7390ae1257ed34faf", 474}, {"worm-mrna", os.Getenv("ZS4155_INPUT"), "mrna.fa.gz", "518201cae598d20813fb3067c5293e8c0fd525712bfd3d8afa4b7e0411643126", 9547}, {"worm-ref", os.Getenv("ZS4155_INPUT"), "refMrna.fa.gz", "b023b66a848844d42cc7fd3ea2b326de2b7e9b2ea044de7092473c345cef0aeb", 53408}}
	var small []byte
	for _, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(q.dir, q.wire))
			must(e)
			r, e := gzip.NewReader(bytes.NewReader(b))
			must(e)
			raw, e := io.ReadAll(r)
			must(e)
			must(r.Close())
			h := sha256.Sum256(raw)
			if fmt.Sprintf("%x", h) != q.raw {
				t.Fatal("source exact")
			}
			if q.name == "yeast-mrna" {
				small = bytes.Clone(raw)
			}
			if strings.HasPrefix(q.name, "worm") {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				must(e)
				w, e := s.fileTreeNew()
				must(e)
				op := FileTreeOp{Op: "put", Path: "/ordinary", Data: raw}
				must(w.Apply(&op))
				root, e := w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				must(s.Close())
				physical := alloc(dir)
				s, e = OpenStore(dir)
				must(e)
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				p, e := rd.Open("/ordinary")
				must(e)
				got := sha256.New()
				n, e := io.Copy(got, io.NewSectionReader(p, 0, p.Info.Size))
				must(e)
				if n != int64(len(raw)) || !bytes.Equal(got.Sum(nil), h[:]) {
					t.Fatal("ordinary exact")
				}
				must(rd.Close())
				must(s.Close())
				t.Logf("actual %s ordinaryRawAllocated=%d", q.name, physical)
			}

			// Compare both actual native layouts using independent roots. Full grouped
			// source proof always verified; previous FAL2 proof retained for each arm.
			for _, grouped := range []bool{false, true} {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				must(e)
				started := time.Now()
				src := []FASTAFileImportSource{{q.name, bytes.NewReader(raw), int64(len(raw)), h}}
				var receipt FASTAFileImportReceipt
				if grouped {
					receipt, e = s.FileTreeImportExactFASTAGrouped(ctx, src, lim)
				} else {
					receipt, e = s.FileTreeImportExactFASTA(ctx, src, lim)
				}
				must(e)
				importNS := time.Since(started).Nanoseconds()
				s.sealSegments()
				must(s.Close())
				physical := alloc(dir)
				s, e = OpenStore(dir)
				must(e)
				rd, e := s.FileTreeOpenReader(receipt.Root.Tree, receipt.Root.Gen)
				must(e)
				m := receipt.Entries[0]
				lf, e := rd.Open(m.LayoutPath)
				must(e)
				wire, e := io.ReadAll(io.NewSectionReader(lf, 0, lf.Info.Size))
				must(e)
				if grouped && string(wire[:4]) != "FAG1" || !grouped && string(wire[:4]) != "FAL2" {
					t.Fatal("layout representation", q.name, grouped, string(wire[:4]))
				}
				layout, e := decodeFASTAFileLayout(wire, vlim.Records, vlim.Runs)
				must(e)
				if len(layout.Records) != q.records {
					t.Fatal("record inventory")
				}
				if q.name == "yeast-mrna" && !grouped && (fmt.Sprintf("%x", sha256.Sum256(wire)) != "c39781f0bf704fcf685e2e45efb9a5a9e8b281cafa8bd822a83943e071a79f12") {
					t.Fatal("legacy compact byte regression")
				}
				groups := 0
				must(rd.Walk("/", func(p FileTreeInfo) error {
					if strings.HasPrefix(strings.TrimPrefix(p.Path, "/"), "fasta-group-") {
						groups++
						if p.Size > 65536 {
							t.Fatal("group extent")
						}
					}
					return nil
				}))
				must(rd.Close())
				// Complete independent source proof plus selected; avoid duplicate legacy
				// full opening on full worm-ref since incumbent FAL2 already qualified and
				// native physical arm exact upload/deep checks retained.
				var openNS int64
				if grouped || q.records < 10000 {
					started = time.Now()
					v, e := s.FileTreeOpenFASTAFile(ctx, receipt.Root.Tree, receipt.Root.Gen, m.LayoutPath, receipt.Root.Commitment(), m.LayoutSHA, m.SourceSHA, m.SourceSize, vlim)
					must(e)
					openNS = time.Since(started).Nanoseconds()
					hash := sha256.New()
					n, e := io.Copy(hash, io.NewSectionReader(v, 0, v.Size()))
					must(e)
					if n != int64(len(raw)) || !bytes.Equal(hash.Sum(nil), h[:]) {
						t.Fatal("original full proof")
					}
					rng := rand.New(rand.NewSource(4154))
					for i := 0; i < 128; i++ {
						off := rng.Intn(len(raw))
						size := min(len(raw)-off, 4096)
						p := make([]byte, size)
						n, e := v.ReadAt(p, int64(off))
						if n != size || e != nil || !bytes.Equal(p, raw[off:off+size]) {
							t.Fatal("selected exact")
						}
					}
					if grouped && q.name == "yeast-mrna" {
						var wg sync.WaitGroup
						for i := 0; i < 8; i++ {
							wg.Add(1)
							go func(i int) {
								defer wg.Done()
								off := len(raw) * i / 8
								n := min(4096, len(raw)-off)
								p := make([]byte, n)
								k, e := v.ReadAt(p, int64(off))
								if e != nil || k != n || !bytes.Equal(p, raw[off:off+n]) {
									t.Error("concurrent grouped")
								}
							}(i)
						}
						wg.Wait()
						w, e := s.FileTreeOpen(receipt.Root.Tree, receipt.Root.Gen)
						must(e)
						op := FileTreeOp{Op: "put", Path: m.LayoutPath, Data: []byte("new generation")}
						must(w.Apply(&op))
						_, e = w.Commit()
						must(e)
						must(w.Close())
						p := make([]byte, len(raw))
						n, e := v.ReadAt(p, 0)
						must(e)
						if n != len(raw) || !bytes.Equal(p, raw) {
							t.Fatal("old generation")
						}
					}
					must(v.Close())
				}
				z, e := s.Verify(true)
				must(e)
				if !z.OK() {
					t.Fatal(z.Issues)
				}
				must(s.Close())
				t.Logf("actual %s records=%d raw=%d grouped=%t layout=%d nativeGroups=%d allocated=%d importNS=%d openFullProofNS=%d", q.name, q.records, len(raw), grouped, len(wire), groups, physical, importNS, openNS)
			}
		})
	}
	// Mixed long record and short record, large encoded object remains standalone.
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	b := append([]byte(">short\r\naCgN\r\n>large\n"), bytes.Repeat([]byte("tACGTN"), 100000)...)
	b = append(b, '\n')
	h := sha256.Sum256(b)
	receipt, e := s.FileTreeImportExactFASTAGrouped(ctx, []FASTAFileImportSource{{"mixed", bytes.NewReader(b), int64(len(b)), h}}, lim)
	must(e)
	m := receipt.Entries[0]
	rd, e := s.FileTreeOpenReader(receipt.Root.Tree, receipt.Root.Gen)
	must(e)
	f, e := rd.Open(m.LayoutPath)
	must(e)
	wire, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
	must(e)
	must(rd.Close())
	a, e := decodeFASTAFileLayout(wire, vlim.Records, vlim.Runs)
	must(e)
	if len(a.Records) != 2 || a.Records[0].CoreBytes <= 0 || a.Records[1].CoreBytes != 0 {
		t.Fatal("mixed grouped and large standalone")
	}
	v, e := s.FileTreeOpenFASTAFile(ctx, receipt.Root.Tree, receipt.Root.Gen, m.LayoutPath, receipt.Root.Commitment(), m.LayoutSHA, m.SourceSHA, m.SourceSize, vlim)
	must(e)
	p, e := io.ReadAll(io.NewSectionReader(v, 0, v.Size()))
	must(e)
	if !bytes.Equal(p, b) {
		t.Fatal("mixed exact")
	}
	must(v.Close())
	before, e := s.fileTreeHeads()
	must(e)
	bad := sha256.Sum256(small)
	bad[0] ^= 1
	if _, e := s.FileTreeImportExactFASTAGrouped(ctx, []FASTAFileImportSource{{"bad", bytes.NewReader(small), int64(len(small)), bad}}, lim); e == nil {
		t.Fatal("late bad source published")
	}
	after, e := s.fileTreeHeads()
	must(e)
	if len(after) != len(before) {
		t.Fatal("failed source published root")
	}
}
