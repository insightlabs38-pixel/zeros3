package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ts528Object struct {
	data []byte
	sum  [32]byte
}

func ts528Load(t *testing.T, version string) map[string]ts528Object {
	t.Helper()
	f, e := os.Open(filepath.Join("/tmp/zs-ts528-corpus", version+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	out := map[string]ts528Object{}
	var total int64
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		n := strings.TrimPrefix(h.Name, "package/")
		if n == h.Name || strings.Contains(n, "../") || h.Size < 0 || h.Size > 100<<20 {
			t.Fatalf("unexpected archive member %q", h.Name)
		}
		if _, ok := out[n]; ok {
			t.Fatal("duplicate archive member", n)
		}
		b, e := io.ReadAll(r)
		if e != nil || int64(len(b)) != h.Size {
			t.Fatal("exact member read", e)
		}
		out[n] = ts528Object{b, sha256.Sum256(b)}
		total += h.Size
	}
	if _, e = io.Copy(io.Discard, g); e != nil {
		t.Fatal("gzip completion", e)
	}
	t.Logf("registry package=%s files=%d bytes=%d", version, len(out), total)
	return out
}
func ts528CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
