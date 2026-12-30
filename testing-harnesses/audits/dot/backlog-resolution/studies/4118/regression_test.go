package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeCSIBED4118(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		SourceSHA, IndexSHA string
		CoordinateCapacity  int64
		Depth, MinShift     int
		Cases               []struct {
			Reference, SHA   string
			Start, End, Rows int64
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4108/out/result.json")
	must(e)
	must(json.Unmarshal(b, &m))
	input := os.Getenv("ZS4118_CSI")
	raw, e := os.ReadFile(filepath.Join(input, "intervals.bed.gz"))
	must(e)
	idx, e := os.ReadFile(filepath.Join(input, "intervals.bed.gz.csi"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != m.SourceSHA || fmt.Sprintf("%x", sha256.Sum256(idx)) != m.IndexSHA {
		t.Fatal("exact sources")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, q := range []struct {
		Path string
		Data []byte
	}{{"/data", raw}, {"/index", idx}} {
		op := FileTreeOp{Op: "put", Path: q.Path, Data: q.Data}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	ctx := context.Background()
	lim := TabixBEDLimits{SourceDecodedBytes: 64 << 20, IndexDecodedBytes: 8 << 20, BGZFIndexBytes: 1 << 20, IndexEntries: 1000000, LineBytes: 4096}
	now := time.Now()
	v, e := s.FileTreeOpenTabixBED(ctx, root.Tree, root.Gen, "/data", "/index", root.Commitment(), lim)
	must(e)
	defer v.Close()
	openNS := time.Since(now).Nanoseconds()
	if v.geometry.capacity != m.CoordinateCapacity || int(v.geometry.shift) != m.MinShift || int(v.geometry.depth) != m.Depth {
		t.Fatal("CSI capacity and geometry")
	}
	var n, wide int
	var rows, scanned int64
	now = time.Now()
	for _, q := range m.Cases {
		r, e := v.Query(ctx, q.Reference, q.Start, q.End, 64<<20, 32<<20)
		must(e)
		if r.Rows != q.Rows || fmt.Sprintf("%x", sha256.Sum256(r.Bytes)) != q.SHA || r.Root != root.Commitment() || fmt.Sprintf("%x", r.SourceSHA) != m.SourceSHA || fmt.Sprintf("%x", r.IndexSHA) != m.IndexSHA {
			t.Fatal("exact actual CSI query", q, r.Rows)
		}
		n++
		rows += r.Rows
		scanned += r.CandidateDecodedBytes
		if q.Start == 0 && q.End == m.CoordinateCapacity {
			wide++
		}
	}
	if n != 168 || wide != 6 {
		t.Fatal("query coverage", n, wide)
	}
	elapsed := time.Since(now).Nanoseconds()
	t.Logf("native CSI capacity=%d depth=%d queries=%d wholeDomain=%d rows=%d candidateDecoded=%d openNS=%d queryNS=%d", m.CoordinateCapacity, m.Depth, n, wide, rows, scanned, openNS, elapsed)
	if z, e := v.Query(ctx, m.Cases[0].Reference, 0, m.CoordinateCapacity+1, 64<<20, 32<<20); e == nil || len(z.Bytes) != 0 {
		t.Fatal("capacity refusal")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}

func TestBacklogNativeTabixLineBorrow4118(t *testing.T) {
	for _, width := range []int{16, 4096, 65536} {
		for _, n := range []int{0, 1, 15, 16, 17, 4095, 4096, 4097, 65535, 65536, 65537, 131073} {
			for _, terminated := range []bool{false, true} {
				first := strings.Repeat("x", n)
				if terminated {
					first += "\n"
				}
				second := "ref\t0\t1\n"
				source := first
				if terminated {
					source += second
				}
				r := bufio.NewReaderSize(strings.NewReader(source), width)
				line, e := tabixBEDLine(r, len(first))
				if len(first) == 0 && !terminated {
					if e != io.EOF {
						t.Fatal("empty EOF")
					}
					continue
				}
				if e != nil || string(line) != first {
					t.Fatal(width, n, terminated, e, len(line))
				}
				// Only copies may live past the next read, including query append.
				copyLine := append([]byte(nil), line...)
				if terminated {
					line, e = tabixBEDLine(r, len(second))
					if e != nil || string(line) != second {
						t.Fatal("next row", width, n, e)
					}
				}
				if !bytes.Equal(copyLine, []byte(first)) {
					t.Fatal("copied row lifetime")
				}
				if line, e = tabixBEDLine(r, 0); e != io.EOF || len(line) != 0 {
					t.Fatal("EOF", e)
				}
				r = bufio.NewReaderSize(strings.NewReader(source), width)
				if line, e = tabixBEDLine(r, len(first)-1); e == nil || len(line) != 0 {
					t.Fatal("row cap", width, n, terminated, e)
				}
			}
		}
	}
}
