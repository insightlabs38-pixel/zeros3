package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestActualMatrixMarket3352(t *testing.T) {
	type fixture struct {
		Name, File, SHA  string
		Rows, Dimensions uint64
		Declared         uint64 `json:"declared_entries"`
		Canonical        uint64 `json:"canonical_nonzero"`
		SourceSHA        string `json:"source_sha"`
	}
	var f0 struct{ Receipts []fixture }
	b, e := os.ReadFile("../3351/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &f0); e != nil {
		t.Fatal(e)
	}
	l := mmLimits{maxRows: 1 << 50, maxCols: 1 << 50, maxEntries: 2 << 20, maxExpanded: 4 << 20, maxLine: 4096, maxMemory: 4096, maxOpen: 8, maxSpool: 128 << 20}
	for _, x := range f0.Receipts {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-mm3351", x.File))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual producer pin", x.Name, e)
		}
		gz, e := gzip.NewReader(bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		h.Write([]byte("ZeroS3 sparse count values v1\x00"))
		var head [16]byte
		binary.LittleEndian.PutUint64(head[:8], x.Rows)
		binary.LittleEndian.PutUint64(head[8:], x.Dimensions)
		h.Write(head[:])
		parent := t.TempDir()
		var prev mmRecord
		seen := false
		s, e := mmCanonical(context.Background(), gz, parent, l, func(v mmRecord) error {
			if seen && !mmLess(prev, v) {
				return fmt.Errorf("noncanonical output")
			}
			var q [24]byte
			binary.LittleEndian.PutUint64(q[:8], v.col)
			binary.LittleEndian.PutUint64(q[8:16], v.row)
			binary.LittleEndian.PutUint64(q[16:], v.val)
			h.Write(q[:])
			prev = v
			seen = true
			return nil
		})
		if e != nil {
			t.Fatal(x.Name, e)
		}
		gz.Close()
		if s.shape.rows != x.Rows || s.shape.cols != x.Dimensions || s.shape.declared != x.Declared || s.nonzero != x.Canonical || fmt.Sprintf("%x", h.Sum(nil)) != x.SourceSHA {
			t.Fatal("independent canonical source", x.Name, s, fmt.Sprintf("%x", h.Sum(nil)), x.SourceSHA)
		}
		files, e := os.ReadDir(parent)
		if e != nil || len(files) != 0 {
			t.Fatal("spool cleanup", files, e)
		}
		t.Logf("actual %s declared=%d expanded=%d canonical=%d initial runs=%d merge passes=%d peak spool=%d", x.Name, s.shape.declared, s.expanded, s.nonzero, s.runs, s.passes, s.peakSpool)
	}
}
func TestMatrixMarketControls3352(t *testing.T) {
	l := mmLimits{maxRows: 100, maxCols: 100, maxEntries: 100, maxExpanded: 100, maxLine: 1024, maxMemory: 1, maxOpen: 2, maxSpool: 4096}
	base := "%%MatrixMarket matrix coordinate integer general\n2 2 3\n2 1 2\n1 1 1\n2 1 3\n"
	var a []mmRecord
	s, e := mmCanonical(context.Background(), strings.NewReader(base), t.TempDir(), l, func(r mmRecord) error { a = append(a, r); return nil })
	if e != nil || s.nonzero != 2 || len(a) != 2 || a[1].val != 5 {
		t.Fatal("duplicate exact", a, s, e)
	}
	for _, v := range []string{"%%MatrixMarket matrix coordinate real general\n1 1 1\n1 1 1.0\n", "%%MatrixMarket matrix coordinate integer general\n1 1 1\n1 1 -2\n", "%%MatrixMarket matrix coordinate integer symmetric\n2 2 1\n1 2 1\n", "%%MatrixMarket matrix coordinate integer general\n1 1 2\n1 1 18446744073709551615\n1 1 1\n", "%%MatrixMarket matrix coordinate integer general\n1 1 1\n1 1 1\n1 1 2\n", "%%MatrixMarket matrix coordinate integer general\n1 1 2\n1 1 1\n"} {
		if _, e = mmCanonical(context.Background(), strings.NewReader(v), t.TempDir(), l, func(mmRecord) error { return nil }); e == nil {
			t.Fatal("bad matrix accepted", v)
		}
	}
	low := l
	low.maxSpool = 24
	if _, e = mmCanonical(context.Background(), strings.NewReader(base), t.TempDir(), low, func(mmRecord) error { return nil }); e == nil {
		t.Fatal("spool budget ignored")
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = mmCanonical(c, strings.NewReader(base), t.TempDir(), l, func(mmRecord) error { return io.ErrClosedPipe }); e == nil {
		t.Fatal("cancel ignored")
	}
}
func TestMatrixMarketRunDigest3353(t *testing.T) {
	var live, peak int64
	w, e := mmNewRun(t.TempDir(), &live, &peak, 1024)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []mmRecord{{1, 1, 1}, {1, 2, 3}, {2, 0, 1}} {
		if e = w.put(x); e != nil {
			t.Fatal(e)
		}
	}
	r, e := w.close()
	if e != nil {
		t.Fatal(e)
	}
	if e = mmMerge(context.Background(), []mmRun{r}, func(mmRecord) error { return nil }); e != nil {
		t.Fatal(e)
	}
	f, e := os.OpenFile(r.path, os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte{9}, 16); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if e = mmMerge(context.Background(), []mmRun{r}, func(mmRecord) error { return nil }); e == nil {
		t.Fatal("same-length sorted modified value accepted")
	}
	if e = os.Truncate(r.path, r.n-1); e != nil {
		t.Fatal(e)
	}
	if e = mmMerge(context.Background(), []mmRun{r}, func(mmRecord) error { return nil }); e == nil {
		t.Fatal("truncated run accepted")
	}
}
