package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogAppend174(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, err := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{1 << 20, 8 << 20, 24 << 20} {
		for rep := 0; rep < 2; rep++ {
			t.Run(fmt.Sprintf("%d/%d", size, rep), func(t *testing.T) {
				dir, err := os.MkdirTemp("", "append174-")
				if err != nil {
					t.Fatal(err)
				}
				defer os.RemoveAll(dir)
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { s.Close() }()
				if err = s.CreateBucket("b"); err != nil {
					t.Fatal(err)
				}
				add := func(off int, p []byte, id string) {
					done := s.beginOp()
					e, err := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(off), size: int64(len(p)), id: id, contentType: "application/octet-stream"}, bytes.NewReader(p))
					done()
					if err != nil || e.size != int64(off+len(p)) {
						t.Fatal("append", off, err)
					}
				}
				add(0, raw[:size], "initial")
				_, m, err := s.headServed("b", "log")
				if err != nil {
					t.Fatal(err)
				}
				startRows := m.chunkCount()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				const steps = 128
				off := size
				for i := 0; i < steps; i++ {
					n := 512 + (i%4)*256
					add(off, raw[off:off+n], fmt.Sprintf("i%d", i))
					off += n
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&after)
				_, m, err = s.headServed("b", "log")
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("size=%d initial_rows=%d final_rows=%d rep=%d appends=%d wall=%s allocation_bytes=%d allocations=%d", size, startRows, m.chunkCount(), rep, steps, elapsed, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
				if err = s.Close(); err != nil {
					t.Fatal(err)
				}
				s, err = OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				_, m, err = s.headServed("b", "log")
				if err != nil {
					t.Fatal(err)
				}
				reader := s.openBodyReaderFor(m, byteRange{0, int64(off) - 1}, false)
				h := sha256.New()
				for {
					p, e := reader.next()
					if e == io.EOF {
						break
					}
					if e != nil {
						reader.close()
						t.Fatal(e)
					}
					h.Write(p)
				}
				reader.close()
				want := sha256.Sum256(raw[:off])
				if !bytes.Equal(h.Sum(nil), want[:]) {
					t.Fatal("body mismatch")
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}

func TestBacklogAppend174Concurrent(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, err := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	if err = s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	const writers = 4
	const initial = 1 << 20
	const steps = 32
	const piece = 1024
	errs := make(chan error, writers)
	for w := range writers {
		go func() {
			key := fmt.Sprintf("stream%d", w)
			start := w * (2 << 20)
			for i := -1; i < steps; i++ {
				off, n := 0, initial
				if i >= 0 {
					off, n = initial+i*piece, piece
				}
				done := s.beginOp()
				e, err := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(off), size: int64(n), id: fmt.Sprintf("%d/%d", w, i)}, bytes.NewReader(raw[start+off:start+off+n]))
				done()
				if err != nil {
					errs <- err
					return
				}
				if e.size != int64(off+n) {
					errs <- fmt.Errorf("size mismatch")
					return
				}
			}
			errs <- nil
		}()
	}
	for range writers {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for w := range writers {
		_, m, err := s.headServed("b", fmt.Sprintf("stream%d", w))
		if err != nil {
			t.Fatal(err)
		}
		end := initial + steps*piece
		got, err := s.readServedRange(m, 0, int64(end))
		if err != nil {
			t.Fatal(err)
		}
		start := w * (2 << 20)
		if !bytes.Equal(got, raw[start:start+end]) {
			t.Fatal("concurrent stream body mismatch", w)
		}
	}
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatal(err, v.Issues)
	}
}
