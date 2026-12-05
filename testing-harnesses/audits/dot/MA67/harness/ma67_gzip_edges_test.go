package main

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMA67GzipProofOnly(t *testing.T) {
	l := newAuthLab(t)
	plain := b5Text(912, 512<<10)
	l.put("wrapped", ma67Wrapped(t, plain, 2))
	man := l.man("wrapped")
	sum := sha256.Sum256(plain)
	c, err := l.s.canonInflateMode(man, sum, int64(len(plain)), false)
	if err != nil || c.File != nil || c.Size != int64(len(plain)) || c.SHA != sum {
		t.Fatalf("proof-only result %+v %v", c, err)
	}
	c.close()
	before, err := os.ReadDir(filepath.Join(l.dir, "tmp"))
	mustOK(t, err)
	for _, keep := range []bool{false, true} {
		for _, bad := range []struct {
			sum [32]byte
			n   int64
		}{
			{sha256.Sum256(plain[1:]), int64(len(plain))}, {sum, int64(len(plain)) - 1}, {sum, int64(len(plain)) + 1},
		} {
			if c, err := l.s.canonInflateMode(man, bad.sum, bad.n, keep); c != nil || !errors.Is(err, errRepUnsupported) {
				t.Fatalf("accepted wrong plaintext identity (keep=%v): %+v %v", keep, c, err)
			}
		}
	}
	after, err := os.ReadDir(filepath.Join(l.dir, "tmp"))
	mustOK(t, err)
	if len(after) != len(before) {
		t.Fatal("rejected stream leaked temporary file")
	}
}
