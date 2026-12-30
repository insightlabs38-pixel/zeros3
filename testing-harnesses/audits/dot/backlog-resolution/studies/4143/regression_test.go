package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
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

func TestBacklogNativeExactFASTQFile4143(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	lim := FASTQFileLimits{SourceBytes: 64 << 20, ManifestBytes: 4 << 20, TotalWireBytes: 64 << 20, RecordBytes: 4 << 20, TargetBlockBytes: 256 << 10, Blocks: 4096, Records: 1 << 20, Block: FASTQBlockLimits{RawBytes: 4 << 20, WireBytes: 8 << 20, WorkBytes: 16 << 20, Records: 4096, Runs: 1 << 18, LineBytes: 2 << 20}}
	a, e := os.ReadFile("/tmp/zs-resume/studies/4141/out/source.sha256")
	must(e)
	long, e := os.ReadFile("/tmp/zs-resume/studies/4144/out/source.sha256")
	must(e)
	a = append(a, long...)
	alloc := func(dir string) int64 {
		var n int64
		must(filepath.Walk(dir, func(_ string, f os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if s, ok := f.Sys().(*syscall.Stat_t); ok {
				n += s.Blocks * 512
			}
			return nil
		}))
		return n
	}
	for _, line := range strings.Split(strings.TrimSpace(string(a)), "\n") {
		p := strings.Fields(line)
		name := p[1]
		if !strings.HasSuffix(name, ".gz") && name != "wrapping_original_sanger.fastq" && name != "zero_length.fastq" && name != "example_dos.fastq" && name != "error_long_qual.fastq" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			source := os.Getenv("ZS4143_INPUT")
			if strings.HasPrefix(name, "chicken-") || strings.HasPrefix(name, "insect-") {
				source = os.Getenv("ZS4144_INPUT")
			}
			b, e := os.ReadFile(filepath.Join(source, name))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != p[0] {
				t.Fatal("input identity")
			}
			wireBytes := len(b)
			if strings.HasSuffix(name, ".gz") {
				r, e := gzip.NewReader(bytes.NewReader(b))
				must(e)
				b, e = io.ReadAll(r)
				must(e)
				must(r.Close())
			}
			h := sha256.Sum256(b)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			before, e := s.fileTreeHeads()
			must(e)
			if strings.HasPrefix(name, "error_") {
				if _, e := s.FileTreeImportExactFASTQ(ctx, bytes.NewReader(b), int64(len(b)), h, lim); e == nil {
					t.Fatal("invalid grammar publication")
				}
				after, e := s.fileTreeHeads()
				must(e)
				if len(after) != len(before) {
					t.Fatal("invalid published root")
				}
				must(s.Close())
				return
			}
			if name == "wrapping_original_sanger.fastq" {
				bad := h
				bad[0] ^= 1
				if _, e := s.FileTreeImportExactFASTQ(ctx, bytes.NewReader(b), int64(len(b)), bad, lim); e == nil {
					t.Fatal("bad source publication")
				}
				l := lim
				l.TotalWireBytes = 1
				if _, e := s.FileTreeImportExactFASTQ(ctx, bytes.NewReader(b), int64(len(b)), h, l); e == nil {
					t.Fatal("wire cap publication")
				}
				after, e := s.fileTreeHeads()
				must(e)
				if len(after) != len(before) {
					t.Fatal("failed import root")
				}
			}
			started := time.Now()
			out, e := s.FileTreeImportExactFASTQ(ctx, bytes.NewReader(b), int64(len(b)), h, lim)
			must(e)
			importNS := time.Since(started).Nanoseconds()
			after, e := s.fileTreeHeads()
			must(e)
			if len(after) != len(before)+1 {
				t.Fatal("one native generation")
			}
			s.sealSegments()
			must(s.Close())
			candidate := alloc(dir)
			s, e = OpenStore(dir)
			must(e)
			started = time.Now()
			v, e := s.FileTreeOpenFASTQFile(ctx, out.Root.Tree, out.Root.Gen, out.ManifestPath, out.Root.Commitment(), out.ManifestSHA, h, int64(len(b)), lim)
			must(e)
			openNS := time.Since(started).Nanoseconds()
			got := sha256.New()
			n, e := io.Copy(got, io.NewSectionReader(v, 0, v.Size()))
			must(e)
			if n != int64(len(b)) || !bytes.Equal(got.Sum(nil), h[:]) {
				t.Fatal("whole exact")
			}
			// Selected byte queries include the exact boundaries crossing blocks.
			rng := rand.New(rand.NewSource(4143))
			started = time.Now()
			for i := 0; i < 128; i++ {
				off := rng.Intn(len(b))
				if i < len(v.blocks) {
					off = max(0, int(v.blocks[i].info.Offset)-3)
				}
				want := min(4096, len(b)-off)
				p := make([]byte, want)
				n, e := v.ReadAt(p, int64(off))
				if n != want || e != nil || !bytes.Equal(p, b[off:off+want]) {
					t.Fatal("selected exact")
				}
			}
			selectedNS := time.Since(started).Nanoseconds()
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					off := len(b) * i / 8
					k := min(4096, len(b)-off)
					p := make([]byte, k)
					n, e := v.ReadAt(p, int64(off))
					if e != nil || n != k || !bytes.Equal(p, b[off:off+k]) {
						t.Error("concurrent selected exact")
					}
				}(i)
			}
			wg.Wait()
			if name == "wrapping_original_sanger.fastq" {
				bad := h
				bad[0] ^= 1
				if x, e := s.FileTreeOpenFASTQFile(ctx, out.Root.Tree, out.Root.Gen, out.ManifestPath, out.Root.Commitment(), out.ManifestSHA, bad, int64(len(b)), lim); e == nil {
					x.Close()
					t.Fatal("wrong source accepted")
				}
				// Keep older generation pinned through exact ordinary writer replacement.
				w, e := s.FileTreeOpen(out.Root.Tree, out.Root.Gen)
				must(e)
				op := FileTreeOp{Op: "put", Path: out.ManifestPath, Data: []byte("new generation")}
				must(w.Apply(&op))
				_, e = w.Commit()
				must(e)
				must(w.Close())
				p := make([]byte, len(b))
				n, e := v.ReadAt(p, 0)
				must(e)
				if n != len(b) || !bytes.Equal(p, b) {
					t.Fatal("old view changed")
				}
			}
			must(v.Close())
			if _, e := v.ReadAt(make([]byte, 1), 0); e == nil {
				t.Fatal("closed read")
			}
			receipt, e := s.Verify(true)
			must(e)
			if !receipt.OK() {
				t.Fatal(receipt.Issues)
			}
			must(s.Close())
			baseDir := t.TempDir()
			s, e = OpenStore(baseDir)
			must(e)
			w, e := s.fileTreeNew()
			must(e)
			op := FileTreeOp{Op: "put", Path: "/ordinary", Data: b}
			started = time.Now()
			must(w.Apply(&op))
			baseRoot, e := w.Commit()
			must(e)
			must(w.Close())
			baseNS := time.Since(started).Nanoseconds()
			s.sealSegments()
			must(s.Close())
			baseline := alloc(baseDir)
			s, e = OpenStore(baseDir)
			must(e)
			rd, e := s.FileTreeOpenReader(baseRoot.Tree, baseRoot.Gen)
			must(e)
			f, e := rd.Open("/ordinary")
			must(e)
			bh := sha256.New()
			nn, e := io.Copy(bh, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if nn != int64(len(b)) || !bytes.Equal(bh.Sum(nil), h[:]) {
				t.Fatal("ordinary source exact")
			}
			must(rd.Close())
			must(s.Close())
			t.Logf("actual %s raw=%d originalGzipOrFixture=%d records=%d blocks=%d ordinaryAllocated=%d exactBlockedAllocated=%d ordinaryImportNS=%d blockedImportNS=%d openProofNS=%d selected128NS=%d", name, len(b), wireBytes, out.Records, out.Blocks, baseline, candidate, baseNS, importNS, openNS, selectedNS)
		})
	}
}
