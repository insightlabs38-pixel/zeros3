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

// Separate reference. Never caches across a reader/operation and never substitutes
// a tree commitment for a flat digest. A native deep verification runs separately.
func tree710Digest(r *FileTreeReader, memo bool) (sum [32]byte, read int64, err error) {
	h := sha256.New()
	first := map[uint64]int{}
	type entry struct {
		sum       [32]byte
		remaining uint32
	}
	var cache map[uint64]entry
	buf := make([]byte, 1<<20)
	n := 0
	err = r.Walk("", func(i FileTreeInfo) error {
		var data [32]byte
		if i.Type == 0 {
			if e, ok := cache[i.Ino]; ok {
				data = e.sum
				if e.remaining == 1 {
					delete(cache, i.Ino)
				} else {
					e.remaining--
					cache[i.Ino] = e
				}
			} else {
				f, e := r.openInfo(i)
				if e != nil {
					return e
				}
				d := sha256.New()
				got, e := io.CopyBuffer(d, io.NewSectionReader(f, 0, i.Size), buf)
				read += got
				if e != nil {
					return fmt.Errorf("%s: %w", i.Path, e)
				}
				d.Sum(data[:0])
				if memo && i.Nlink > 1 && len(cache) < 4096 {
					if cache == nil {
						cache = map[uint64]entry{}
					}
					cache[i.Ino] = entry{data, i.Nlink - 1}
				}
			}
		}
		same, ok := first[i.Ino]
		if !ok {
			first[i.Ino], same = n, n
		}
		n++
		fmt.Fprintf(h, "%q %d %o %d %d %d %d.%09d %q %x %d\n", i.Path, uint32(i.Type), i.Mode, i.UID, i.GID, i.Size, i.Mtime.Unix(), i.Mtime.Nanosecond(), i.Target, data, same)
		return nil
	})
	h.Sum(sum[:0])
	return
}
func TestBacklogNativeTreeDigest712(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_712_ROOT")
	sources := []string{filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"), filepath.Join(root, "fused684-study/qkv.safetensors")}
	for fi, src := range sources {
		raw, e := os.ReadFile(src)
		if e != nil || len(raw) < 4*(480<<10) {
			t.Fatal(len(raw), e)
		}
		for _, links := range []int{1, 4, 16, 64} {
			t.Run(fmt.Sprintf("source%d/links%d", fi, links), func(t *testing.T) {
				s, e := OpenStore(filepath.Join(t.TempDir(), "store"))
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				if e = w.Mkdir("first", 0700); e != nil {
					t.Fatal(e)
				}
				if e = w.Mkdir("last", 0700); e != nil {
					t.Fatal(e)
				}
				for j := 0; j < 4; j++ {
					name := fmt.Sprintf("first/%02d", j)
					h, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					data := raw[j*(480<<10) : (j+1)*(480<<10)]
					if n, e := h.WriteAt(data, 0); n != len(data) || e != nil {
						t.Fatal(n, e)
					}
					if e = h.Close(); e != nil {
						t.Fatal(e)
					}
					for k := 1; k < links; k++ {
						if e = w.Link(name, fmt.Sprintf("last/%02d-%03d", j, k)); e != nil {
							t.Fatal(e)
						}
					}
				}
				// Unique equal-content inodes are not aliases; symlink and empty file included.
				h, e := w.OpenFile("unique", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if n, e := h.WriteAt(raw[:480<<10], 0); e != nil || n != 480<<10 {
					t.Fatal(n, e)
				}
				if e = h.Close(); e != nil {
					t.Fatal(e)
				}
				h, e = w.OpenFile("empty", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if e = h.Close(); e != nil {
					t.Fatal(e)
				}
				if e = w.Symlink("unique", "symlink"); e != nil {
					t.Fatal(e)
				}
				r, e := w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				defer rd.Close()
				want, _, e := tree710Digest(rd, false)
				if e != nil {
					t.Fatal(e)
				}
				if e = rd.Check(); e != nil {
					t.Fatal(e)
				}
				for rep := 0; rep < 4; rep++ {
					for a := 0; a < 2; a++ {
						memo := (a+rep)%2 == 1
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						st := time.Now()
						var got [32]byte
						var read int64
						var e error
						if memo {
							got, e = rd.Digest()
							read = -1
						} else {
							got, read, e = tree710Digest(rd, false)
						}
						elapsed := time.Since(st)
						runtime.ReadMemStats(&y)
						if e != nil || got != want {
							t.Fatal(got, want, e)
						}
						expected := int64(4*links+1) * (480 << 10)
						if memo {
							expected = 5 * (480 << 10)
						}
						if !memo && read != expected {
							t.Fatal(read, expected)
						}
						t.Logf("tree712 src=%d links=%d rep=%d memo=%v bytes=%d alloc=%d ns=%d", fi, links, rep, memo, read, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds())
					}
				}
				for j := 0; j < 4; j++ {
					name := fmt.Sprintf("last/%02d-%03d", j, links-1)
					if links == 1 {
						name = fmt.Sprintf("first/%02d", j)
					}
					f, e := rd.Open(name)
					if e != nil {
						t.Fatal(e)
					}
					b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
					if e != nil || !bytes.Equal(b, raw[j*(480<<10):(j+1)*(480<<10)]) {
						t.Fatal(name, len(b), e)
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal(v, e)
				}
			})
		}
	}
}
