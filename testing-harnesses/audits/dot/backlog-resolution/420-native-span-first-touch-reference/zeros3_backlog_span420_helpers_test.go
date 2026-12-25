package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type heat93Object struct {
	key       string
	raw       []byte
	sha       [32]byte
	canonical bool
}
type heat93Cost struct {
	extra                   int64
	rewrite, plain, archive time.Duration
	form                    byte
}
type heat93Event struct {
	epoch, i           int
	cpu                time.Duration
	hits, misses, kept int64
	replayNS           int64
}

func heat93CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func heat93Allocation(dir string) (int64, int64, error) {
	var logical, physical int64
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		logical += fi.Size()
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			physical += st.Blocks * 512
		}
		return nil
	})
	return logical, physical, e
}
func heat93Source(t *testing.T, root string) []heat93Object {
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var out []heat93Object
	for i, n := range names {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", n+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		var z bytes.Buffer
		w, e := gzip.NewWriterLevel(&z, gzip.BestCompression)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		p := bytes.Clone(z.Bytes())
		out = append(out, heat93Object{key: fmt.Sprintf("versions/%02d.gz", i), raw: p, sha: sha256.Sum256(p)})
	}
	return out
}
func heat93Verify(t *testing.T, s *Store) {
	t.Helper()
	r, e := s.Verify(true)
	if e != nil || !r.OK() {
		t.Fatal("native deep verify", e, r.Issues)
	}
}
