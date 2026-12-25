package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"io/fs"
	"path/filepath"
	"syscall"
	"testing"
)

func o447Bytes(t *testing.T, dir string) (int64, int64) {
	t.Helper()
	var l, p int64
	if e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		l += f.Size()
		p += f.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return l, p
}
func o447Check(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	o, e := s.lookupObject("b", key)
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.servedManifest(o.manifestUUID, o.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(m, byteRange{0, int64(len(want)) - 1}, false)
	defer r.close()
	h := sha256.New()
	n := 0
	for {
		b, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h.Write(b)
		n += len(b)
	}
	sum := sha256.Sum256(want)
	if n != len(want) || !bytes.Equal(h.Sum(nil), sum[:]) {
		t.Fatal("body mismatch", key, n)
	}
}
func o447Deep(t *testing.T, s *Store) {
	t.Helper()
	r, e := s.Verify(true)
	if e != nil || !r.OK() {
		t.Fatal(e, r.Issues)
	}
}
