package main

// Exact owner test helper declarations extracted from zeros3_b5_test.go.
import (
	"bytes"
	"os"
	"math/rand/v2"
	"slices"
	"testing"
)

func b5Text(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 0xb5))
	vocab := make([]string, 4096)
	for i := range vocab {
		w := make([]byte, 3+r.IntN(9))
		for j := range w {
			w[j] = byte('a' + r.IntN(26))
		}
		vocab[i] = string(w)
	}
	var b bytes.Buffer
	for b.Len() < n {
		for k := r.IntN(10) + 2; k > 0; k-- {
			b.WriteString(vocab[int(r.ExpFloat64()*300)%len(vocab)])
			b.WriteByte(' ')
		}
		b.WriteString("= ")
		b.WriteString(vocab[r.IntN(len(vocab))])
		b.WriteString(";\n")
	}
	return b.Bytes()[:n]
}

func b5PutAll(t *testing.T, s *Store, objs map[string][]byte) {
	t.Helper()
	if err := s.CreateBucket("b"); err != nil && s.HeadBucket("b") != nil {
		t.Fatal(err)
	}
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range objs {
			if !yield(k) {
				return
			}
		}
	}) {
		if _, err := s.PutObject("b", k, objs[k], "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
	}
}

func b5CheckAll(t *testing.T, s *Store, objs map[string][]byte) {
	t.Helper()
	r := rand.New(rand.NewPCG(7, 7))
	for k, want := range objs {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: whole read inexact (%v)", k, err)
		}
		for range 24 {
			n := min(int64(len(want)), int64(1+r.IntN(80<<10)))
			off := r.Int64N(int64(len(want)) - n + 1)
			_, _, got, err := s.GetObjectRange("b", k, byteRange{off, off + n - 1})
			if err != nil || !bytes.Equal(got, want[off:off+n]) {
				t.Fatalf("%s: range %d+%d inexact (%v)", k, off, n, err)
			}
		}
	}
}

func b5Flip(t *testing.T, path string, off int64) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b [1]byte
	f.ReadAt(b[:], off)
	b[0] ^= 0x40
	if _, err := f.WriteAt(b[:], off); err != nil {
		t.Fatal(err)
	}
}
