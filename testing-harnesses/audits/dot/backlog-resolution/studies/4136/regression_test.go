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
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeCompactFastaLayout4136(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Minimal independent wire controls exercise both compatible encodings.
	core := sha256.Sum256([]byte("core"))
	body := sha256.Sum256([]byte("body"))
	layout := FASTAFileLayout{Version: 1, Records: []FASTAFileRecordLayout{{Header: []byte(">x\n"), CorePath: fmt.Sprintf("/core-%x", core), CoreWireSHA: core, CanonicalSHA: body, OriginalSHA: body, Runs: []FASTAFileLineRun{{4, 1, "\r\n"}}}}}
	wire, e := EncodeFASTAFileLayout(layout)
	must(e)
	if string(wire[:4]) != "FAL2" {
		t.Fatal("compact mode")
	}
	decoded, e := decodeFASTAFileLayout(wire, 1, 1)
	must(e)
	if !reflect.DeepEqual(layout, decoded) {
		t.Fatal("codec identity")
	}
	for n := 4; n < len(wire); n++ {
		if _, e := decodeFASTAFileLayout(wire[:n], 1, 1); e == nil {
			t.Fatal("truncated layout accepted", n)
		}
	}
	for _, bad := range [][]byte{append(bytes.Clone(wire), 0), append(append([]byte("FAL2"), 0x81, 0), wire[5:]...)} {
		if _, e := decodeFASTAFileLayout(bad, 1, 1); e == nil {
			t.Fatal("noncanonical layout")
		}
	}
	if _, e := decodeFASTAFileLayout(wire, 0, 1); e == nil {
		t.Fatal("record cap")
	}
	custom := layout
	custom.Records = append([]FASTAFileRecordLayout(nil), layout.Records...)
	custom.Records[0].CorePath = "/custom"
	wire, e = EncodeFASTAFileLayout(custom)
	must(e)
	if wire[0] != '{' {
		t.Fatal("explicit path compatibility")
	}
	decoded, e = decodeFASTAFileLayout(wire, 1, 1)
	must(e)
	if !reflect.DeepEqual(custom, decoded) {
		t.Fatal("legacy JSON identity")
	}
	load := func(name, expected string) []byte {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4136_INPUT"), name))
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
	cuts := []int{0}
	for off := 0; off < len(est); {
		k := bytes.Index(est[off:], []byte("\n>"))
		if k < 0 {
			break
		}
		off += k + 1
		cuts = append(cuts, off)
	}
	if len(cuts) != 34915 {
		t.Fatal("actual source count")
	}
	for _, q := range []struct {
		name    string
		raw     []byte
		records int
	}{{"actual-mrna", mrna, 474}, {"actual-est-prefix512", est[:cuts[512]], 512}, {"actual-est-prefix4096", est[:cuts[4096]], 4096}, {"actual-est-full34915", est, 34915}} {
		t.Run(q.name, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			h := sha256.Sum256(q.raw)
			lim := FASTAFileImportLimits{FileBytes: 32 << 20, TotalFileBytes: 32 << 20, RecordBytes: 4 << 20, TotalEncodedBytes: 32 << 20, TotalLayoutBytes: 64 << 20, Files: 1, Records: 40000, Runs: 160000, LineBytes: 1 << 20}
			start := time.Now()
			out, e := s.FileTreeImportExactFASTA(ctx, []FASTAFileImportSource{{q.name, bytes.NewReader(q.raw), int64(len(q.raw)), h}}, lim)
			must(e)
			importNS := time.Since(start).Nanoseconds()
			s.sealSegments()
			must(s.Close())
			var allocated int64
			must(filepath.Walk(dir, func(_ string, i os.FileInfo, e error) error {
				if e != nil {
					return e
				}
				if st, ok := i.Sys().(*syscall.Stat_t); ok {
					allocated += st.Blocks * 512
				}
				return nil
			}))
			s, e = OpenStore(dir)
			must(e)
			defer s.Close()
			r := out.Entries[0]
			rd, e := s.FileTreeOpenReader(out.Root.Tree, out.Root.Gen)
			must(e)
			fl, e := rd.Open(r.LayoutPath)
			must(e)
			b, e := io.ReadAll(io.NewSectionReader(fl, 0, fl.Info.Size))
			must(e)
			must(rd.Close())
			if string(b[:4]) != "FAL2" || sha256.Sum256(b) != r.LayoutSHA {
				t.Fatal("stored compact layout")
			}
			layout, e := decodeFASTAFileLayout(b, q.records, 160000)
			must(e)
			if len(layout.Records) != q.records {
				t.Fatal("record count")
			}
			legacy, e := json.Marshal(layout)
			must(e)
			if len(b) >= len(legacy) {
				t.Fatal("compact byte benefit")
			}
			if q.records == 474 && (len(b) != 69936 || fmt.Sprintf("%x", sha256.Sum256(b)) != "c39781f0bf704fcf685e2e45efb9a5a9e8b281cafa8bd822a83943e071a79f12") {
				t.Fatal("independent compact model", len(b), fmt.Sprintf("%x", sha256.Sum256(b)))
			}
			if q.records == 34915 && (len(b) != 5193979 || fmt.Sprintf("%x", sha256.Sum256(b)) != "ee021fb28383910b072a2ae881da01365a1ac27671ff3be4f97a8284652717cc") {
				t.Fatal("full independent compact model", len(b))
			}
			compactBytes, legacyBytes := len(b), len(legacy)
			b = nil
			layout = FASTAFileLayout{}
			// On the large actual file, qualify one complete compact source view,
			// not redundant extra full JSON generations; smaller controls cover
			// backward-readable old manifests and old-generation access.
			if q.records == 34915 {
				legacy = nil
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			started := time.Now()

			vlim := FASTAFileViewLimits{FileBytes: 32 << 20, LayoutBytes: 64 << 20, TotalEncodedBytes: 64 << 20, Records: 40000, Runs: 160000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{4 << 20, 4 << 20, 1 << 20}}
			v, e := s.FileTreeOpenFASTAFile(ctx, out.Root.Tree, out.Root.Gen, r.LayoutPath, out.Root.Commitment(), r.LayoutSHA, r.SourceSHA, r.SourceSize, vlim)
			must(e)
			openTime := time.Since(started)
			runtime.GC()
			runtime.ReadMemStats(&after)
			t.Logf("actual records=%d compact=%d legacyJSON=%d nativeAllocated=%d openNS=%d retainedHeapDelta=%d totalAllocation=%d", q.records, compactBytes, legacyBytes, allocated, openTime.Nanoseconds(), int64(after.HeapAlloc)-int64(before.HeapAlloc), after.TotalAlloc-before.TotalAlloc)
			verify := func(v *FASTAFileView) {
				t.Helper()
				got := sha256.New()
				n, e := io.Copy(got, io.NewSectionReader(v, 0, v.Size()))
				must(e)
				if n != int64(len(q.raw)) || !bytes.Equal(got.Sum(nil), h[:]) {
					t.Fatal("full source")
				}
				off := len(q.raw) / 2
				p := make([]byte, min(4096, len(q.raw)-off))
				n2, e := v.ReadAt(p, int64(off))
				if n2 != len(p) || e != nil || !bytes.Equal(p, q.raw[off:off+len(p)]) {
					t.Fatal("selected source")
				}
			}
			verify(v)
			if q.records == 34915 {
				must(v.Close())
				z, e := s.Verify(true)
				must(e)
				if !z.OK() {
					t.Fatal(z.Issues)
				}
				return
			}
			w, e := s.FileTreeOpen(out.Root.Tree, out.Root.Gen)
			must(e)
			op := FileTreeOp{Op: "put", Path: r.LayoutPath, Data: legacy}
			must(w.Apply(&op))
			next, e := w.Commit()
			must(e)
			must(w.Close())
			verify(v)
			must(v.Close())
			old, e := s.FileTreeOpenFASTAFile(ctx, next.Tree, next.Gen, r.LayoutPath, next.Commitment(), sha256.Sum256(legacy), r.SourceSHA, r.SourceSize, vlim)
			must(e)
			verify(old)
			must(old.Close())
			z, e := s.Verify(true)
			must(e)
			if !z.OK() {
				t.Fatal(z.Issues)
			}
			t.Logf("actual source records=%d raw=%d compact=%d legacyJSON=%d importerNS=%d, whole/selected old and new generations exact", q.records, len(q.raw), compactBytes, legacyBytes, importNS)
		})
	}
}
