package main

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"testing"
)

func seg541Gzip(t *testing.T, path, member string) []byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	if member == "" {
		b, e := io.ReadAll(g)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	r := tar.NewReader(g)
	for {
		h, e := r.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Name == member {
			b, e := io.ReadAll(r)
			if e != nil || int64(len(b)) != h.Size {
				t.Fatal(e)
			}
			if _, e = io.Copy(io.Discard, g); e != nil {
				t.Fatal(e)
			}
			return b
		}
	}
}
