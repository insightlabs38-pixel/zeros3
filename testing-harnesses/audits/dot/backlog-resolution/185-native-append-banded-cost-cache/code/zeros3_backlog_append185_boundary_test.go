package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogAppend185Boundary(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = 3072
	const step = 1024
	const initial = (128 << 10) - step
	add := func(key string, off, n int) {
		done := s.beginOp()
		o, e := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(off), size: int64(n), id: fmt.Sprint(off)}, bytes.NewReader(raw[off:off+n]))
		done()
		if e != nil || o.size != int64(off+n) {
			t.Fatal("append", key, e)
		}
	}
	for i := range n {
		key := fmt.Sprintf("old/%04d", i)
		add(key, 0, initial)
		add(key, initial, step)
	}
	for i := range n {
		add(fmt.Sprintf("new/%04d", i), 0, initial)
	}
	for j := range 2 {
		at := time.Now()
		before := s.appendRereads.Load()
		for i := range n {
			add(fmt.Sprintf("new/%04d", i), initial+j*step, step)
		}
		t.Logf("boundary round=%d streams=%d rereads=%d wall=%s", j, n, s.appendRereads.Load()-before, time.Since(at))
	}
	if len(s.appendStates.idx) > appendStateEntries {
		t.Fatal("cache bound")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for i := range n {
		for _, g := range []struct {
			p string
			n int
		}{{"old", initial + step}, {"new", initial + 2*step}} {
			_, m, e := s.headServed("b", fmt.Sprintf("%s/%04d", g.p, i))
			if e != nil {
				t.Fatal(e)
			}
			if m.man.TotalLength != int64(g.n) {
				t.Fatal("size")
			}
			want := sha256.Sum256(raw[:g.n])
			if m.man.ObjectSHA256 != hex.EncodeToString(want[:]) {
				t.Fatal("recorded digest mismatch")
			}

			// Entire expected immutable body via authoritative native digest, independently
			// reopened; also read first/last range for every root and whole data for samples.
			first, e := s.readServedRange(m, 0, 1024)
			if e != nil || !bytes.Equal(first, raw[:1024]) {
				t.Fatal("first range", e)
			}
			last, e := s.readServedRange(m, int64(g.n-1024), int64(g.n))
			if e != nil || !bytes.Equal(last, raw[g.n-1024:g.n]) {
				t.Fatal("last range", e)
			}
			if i%127 == 0 {
				got, e := s.readServedRange(m, 0, int64(g.n))
				if e != nil || !bytes.Equal(got, raw[:g.n]) {
					t.Fatal("whole sample", e)
				}
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
