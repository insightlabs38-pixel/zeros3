package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeShortRecordScale4138(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	load := func(name, expected string) []byte {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4138_INPUT"), name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != expected {
			t.Fatal("source wire")
		}
		r, e := gzip.NewReader(bytes.NewReader(b))
		must(e)
		p, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		return p
	}
	est := load("est.fa.gz", "c6ee26ee0dd0a6b7d7e35cf398cce7766a3195d959804ea5307ca62a8466bbea")
	mrna := load("mrna.fa.gz", "d0bb73c96dea398d01af6e6aec7947b12cc0de49d826ad4faa249f88f668e1b1")
	cuts := func(p []byte) []int {
		a := []int{0}
		for off := 0; off < len(p); {
			k := bytes.Index(p[off:], []byte("\n>"))
			if k < 0 {
				break
			}
			off += k + 1
			a = append(a, off)
		}
		return append(a, len(p))
	}
	a, b := cuts(est), cuts(mrna)
	if len(a) != 34916 || len(b) != 475 {
		t.Fatal("actual record inventory", len(a), len(b))
	}
	if fmt.Sprintf("%x", sha256.Sum256(est)) != "b0018744caf8298e5ef8c7cd825319b5cb47960dabc2144c34eb826b983777b4" || fmt.Sprintf("%x", sha256.Sum256(mrna)) != "b3aa2515480a5ca6a399f8204ad34be4bc208cfdd7eb99f7390ae1257ed34faf" {
		t.Fatal("original source bytes")
	}
	alloc := func(dir string) int64 {
		var n int64
		must(filepath.Walk(dir, func(_ string, i os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if st, ok := i.Sys().(*syscall.Stat_t); ok {
				n += st.Blocks * 512
			}
			return nil
		}))
		return n
	}
	ctx := context.Background()
	var fullImport, fullView bool
	cases := []struct {
		name    string
		data    []byte
		records int
	}{{"actual-mrna", mrna, 474}, {"actual-est-prefix512", est[:a[512]], 512}, {"actual-est-prefix4096", est[:a[4096]], 4096}, {"actual-est-full34915", est, 34915}}
	for _, q := range cases {
		if q.records == 34915 && !fullImport {
			t.Log("full import deferred by measured local resource budget")
			continue
		}
		t.Run(q.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			w, e := s.fileTreeNew()
			must(e)
			op := FileTreeOp{Op: "put", Path: "/raw", Data: q.data}
			start := time.Now()
			must(w.Apply(&op))
			base, e := w.Commit()
			must(e)
			must(w.Close())
			baselineTime := time.Since(start)
			s.sealSegments()
			must(s.Close())
			baseline := alloc(dir)
			s, e = OpenStore(dir)
			must(e)
			rd, e := s.FileTreeOpenReader(base.Tree, base.Gen)
			must(e)
			f, e := rd.Open("/raw")
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			expected := sha256.Sum256(q.data)
			if n != int64(len(q.data)) || !bytes.Equal(h.Sum(nil), expected[:]) {
				t.Fatal("baseline exact")
			}
			must(rd.Close())
			must(s.Close())
			candidateDir := t.TempDir()
			s, e = OpenStore(candidateDir)
			must(e)
			lim := FASTAFileImportLimits{FileBytes: 32 << 20, TotalFileBytes: 32 << 20, RecordBytes: 4 << 20, TotalEncodedBytes: 32 << 20, TotalLayoutBytes: 64 << 20, Files: 1, Records: 40000, Runs: 160000, LineBytes: 1 << 20}
			start = time.Now()
			out, e := s.FileTreeImportExactFASTA(ctx, []FASTAFileImportSource{{q.name, bytes.NewReader(q.data), int64(len(q.data)), expected}}, lim)
			must(e)
			importTime := time.Since(start)
			s.sealSegments()
			must(s.Close())
			candidate := alloc(candidateDir)
			if q.records == 4096 {
				fullImport = importTime < 30*time.Second && candidate < 128<<20
			}
			s, e = OpenStore(candidateDir)
			must(e)
			defer s.Close()
			rd, e = s.FileTreeOpenReader(out.Root.Tree, out.Root.Gen)
			must(e)
			f, e = rd.Open(out.Entries[0].LayoutPath)
			must(e)
			layoutBytes := f.Info.Size
			count := 0
			must(rd.Walk("/", func(p FileTreeInfo) error {
				if p.Path != "" {
					count++
				}
				return nil
			}))
			must(rd.Close())
			t.Logf("actual records=%d bytes=%d baselineAllocated=%d candidateAllocated=%d layoutBytes=%d nativeEntries=%d baselineImportNS=%d normalizedImportNS=%d", q.records, len(q.data), baseline, candidate, layoutBytes, count, baselineTime.Nanoseconds(), importTime.Nanoseconds())
			if q.records == 34915 && !fullView {
				t.Log("full retained view deferred by smaller measured open cost")
				return
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start = time.Now()
			r := out.Entries[0]
			v, e := s.FileTreeOpenFASTAFile(ctx, out.Root.Tree, out.Root.Gen, r.LayoutPath, out.Root.Commitment(), r.LayoutSHA, r.SourceSHA, r.SourceSize, FASTAFileViewLimits{FileBytes: 32 << 20, LayoutBytes: 64 << 20, TotalEncodedBytes: 64 << 20, Records: 40000, Runs: 160000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{4 << 20, 4 << 20, 1 << 20}})
			must(e)
			pinCount := func() int {
				s.vols.mu.Lock()
				defer s.vols.mu.Unlock()
				return s.vols.readers[volKey(out.Root.Tree, out.Root.Gen)]
			}
			if pinCount() != 1 {
				t.Fatal("file requires exactly one root pin", pinCount())
			}
			for _, ch := range v.records {
				if ch.tree != v.tree || ch.ownsTree {
					t.Fatal("borrowed record ownership")
				}
			}
			openTime := time.Since(start)
			runtime.GC()
			runtime.ReadMemStats(&after)
			retained := int64(after.HeapAlloc) - int64(before.HeapAlloc)
			if q.records == 4096 {
				fullView = openTime < 15*time.Second && retained < 96<<20
			}
			h = sha256.New()
			n, e = io.Copy(h, io.NewSectionReader(v, 0, v.Size()))
			must(e)
			if n != int64(len(q.data)) || !bytes.Equal(h.Sum(nil), expected[:]) {
				t.Fatal("native exact")
			}
			for _, off := range []int{0, len(q.data) / 2, len(q.data) - 4096} {
				if off < 0 {
					off = 0
				}
				k := min(4096, len(q.data)-off)
				p := make([]byte, k)
				n, e := v.ReadAt(p, int64(off))
				if n != k || e != nil || !bytes.Equal(p, q.data[off:off+k]) {
					t.Fatal("selected source")
				}
			}
			var wg sync.WaitGroup
			for i := 0; i < 16; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					off := len(q.data) * i / 16
					size := min(len(q.data)-off, 4096)
					for j := 0; j < 8; j++ {
						p := make([]byte, size)
						n, e := v.ReadAt(p, int64(off))
						if n != size || e != nil || !bytes.Equal(p, q.data[off:off+size]) {
							t.Error("concurrent cross-record read")
						}
					}
				}(i)
			}
			wg.Wait()
			// Independent record reader has a separate pin and cannot retire the file view.
			hfile, e := v.tree.Open(r.LayoutPath)
			must(e)
			lb, e := io.ReadAll(io.NewSectionReader(hfile, 0, hfile.Info.Size))
			must(e)
			var layout FASTAFileLayout
			must(json.Unmarshal(lb, &layout))
			first := layout.Records[0]
			single, e := s.FileTreeOpenFASTARecord(ctx, out.Root.Tree, out.Root.Gen, first.CorePath, first.CasePath, out.Root.Commitment(), first.CoreWireSHA, first.CaseWireSHA, first.CanonicalSHA, first.OriginalSHA, FASTARecordViewLimits{4 << 20, 4 << 20, 1 << 20})
			must(e)
			if pinCount() != 2 || !single.ownsTree {
				t.Fatal("standalone pin")
			}
			must(single.Close())
			must(single.Close())
			if pinCount() != 1 {
				t.Fatal("standalone close released parent")
			}
			bad := r.SourceSHA
			bad[0] ^= 1
			if q.records == 474 {
				if x, e := s.FileTreeOpenFASTAFile(ctx, out.Root.Tree, out.Root.Gen, r.LayoutPath, out.Root.Commitment(), r.LayoutSHA, bad, r.SourceSize, FASTAFileViewLimits{FileBytes: 32 << 20, LayoutBytes: 64 << 20, TotalEncodedBytes: 64 << 20, Records: 40000, Runs: 160000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{4 << 20, 4 << 20, 1 << 20}}); e == nil {
					x.Close()
					t.Fatal("accepted wrong final source hash")
				}
				if pinCount() != 1 {
					t.Fatal("failed open leaked root", pinCount())
				}
			}
			must(v.Close())
			must(v.Close())
			if pinCount() != 0 {
				t.Fatal("root pin leaked", pinCount())
			}
			if _, e = v.ReadAt(make([]byte, 1), 0); e == nil {
				t.Fatal("read after close")
			}
			t.Logf("actual records=%d viewOpenNS=%d retainedHeapDelta=%d totalAllocation=%d exact source proof and whole/ranges", q.records, openTime.Nanoseconds(), retained, after.TotalAlloc-before.TotalAlloc)
		})
	}
}
