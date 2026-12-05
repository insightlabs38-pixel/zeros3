package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type ma53FileReads struct {
	f     *os.File
	ops   int
	bytes int64
}

func (r *ma53FileReads) ReadAt(p []byte, pos int64) (int, error) {
	n, e := r.f.ReadAt(p, pos)
	r.ops++
	r.bytes += int64(n)
	return n, e
}
func ma53PostingFile(tb testing.TB, n int) (*os.File, int64, [32]byte) {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "postings.audit")
	f, e := os.Create(path)
	if e != nil {
		tb.Fatal(e)
	}
	if e := writeAuthSimilarityRun(f, 83, ma53PostEntries(n)); e != nil {
		f.Close()
		tb.Fatal(e)
	}
	if e := f.Close(); e != nil {
		tb.Fatal(e)
	}
	data, e := os.ReadFile(path)
	if e != nil {
		tb.Fatal(e)
	}
	f, e = os.Open(path)
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { f.Close() })
	return f, int64(len(data)), sha256.Sum256(data)
}
func TestMA53DirFile(t *testing.T) {
	for _, n := range []int{64, 1041, 65537, 260000} {
		f, size, sha := ma53PostingFile(t, n)
		seen := &ma53FileReads{f: f}
		x, e := openAuthSimilarityRun(seen, size)
		if e != nil || x.digest != sha || int(x.count) != n {
			t.Fatalf("file n=%d err=%v", n, e)
		}
		t.Logf("MA53FILE n=%d bytes=%d digest=%x", n, size, sha)
		t.Logf("MA53IO n=%d ReadAt=%d bytes=%d", n, seen.ops, seen.bytes)
	}
}
func BenchmarkMA53OpenPostingFile(b *testing.B) {
	for _, n := range []int{64, 1041, 65537, 260000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			f, size, sha := ma53PostingFile(b, n)
			b.ReportAllocs()
			for b.Loop() {
				x, e := openAuthSimilarityRun(f, size)
				if e != nil || x.digest != sha {
					b.Fatalf("open verified posting file: %v", e)
				}
			}
		})
	}
}
