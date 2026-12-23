package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogBundle152Reset(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	p, e := os.ReadFile(filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	p = p[:3<<20]
	// An interrupted attempt has its own hash and incomplete tail. A new
	// attempt starts fresh, with the original exact length contract.
	abandoned := newRemoteBundleTail(sha256.New(), int64(len(p)))
	if n, e := abandoned.Write(p[:1<<20+17]); e != nil || n != (1<<20)+17 {
		t.Fatal("partial writer", e)
	}
	h := sha256.New()
	w := newRemoteBundleTail(h, int64(len(p)))
	for off := 0; off < len(p); {
		end := min(len(p), off+17317)
		n, e := w.Write(p[off:end])
		if e != nil || n != end-off {
			t.Fatal("write", e)
		}
		off = end
	}
	sum := sha256.Sum256(p)
	if !bytes.Equal(h.Sum(nil), sum[:]) || !bytes.Equal(w.end(1<<20), p[len(p)-(1<<20):]) {
		t.Fatal("fresh exact hash and tail")
	}
}
