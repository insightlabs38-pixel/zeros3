package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var tree720Zero [64 << 10]byte
var tree720Limit = errors.New("reference extent list exceeds fixed cap")

type tree720Stats struct{ read, zeros, ranges, used int64 }

func tree720FileHash(f *FileTreeFileReader, buf []byte, sparse bool, st *tree720Stats) (sum [32]byte, err error) {
	h := sha256.New()
	size := f.Info.Size
	if sparse && size >= 8<<20 {
		var ex []FileTreeExtent
		var stored, last int64
		e := f.Extents(func(x FileTreeExtent) error {
			if x.Off < last || x.Len <= 0 || x.Off > size || x.Len > size-x.Off {
				return fmt.Errorf("invalid extent order")
			}
			if len(ex) >= 4096 {
				return tree720Limit
			}
			ex = append(ex, x)
			stored += x.Len
			last = x.Off + x.Len
			return nil
		})
		if e != nil && !errors.Is(e, tree720Limit) {
			return sum, e
		}
		if e == nil && stored <= size/2 {
			at := int64(0)
			st.used++
			st.ranges += int64(len(ex))
			zeros := func(n int64) {
				st.zeros += n
				for n > 0 {
					k := min(n, int64(len(tree720Zero)))
					h.Write(tree720Zero[:k])
					n -= k
				}
			}
			for _, x := range ex {
				zeros(x.Off - at)
				n, e := io.CopyBuffer(h, io.NewSectionReader(f, x.Off, x.Len), buf)
				st.read += n
				if e != nil || n != x.Len {
					return sum, fmt.Errorf("selected file extent: %d/%d: %w", n, x.Len, e)
				}
				at = x.Off + x.Len
			}
			zeros(size - at)
			h.Sum(sum[:0])
			return sum, nil
		}
	}
	n, e := io.CopyBuffer(h, io.NewSectionReader(f, 0, size), buf)
	st.read += n
	if e != nil {
		return sum, e
	}
	h.Sum(sum[:0])
	return sum, nil
}
func tree720Digest(r *FileTreeReader, sparse bool) (sum [32]byte, st tree720Stats, err error) {
	h := sha256.New()
	first := map[uint64]int{}
	buf := make([]byte, 1<<20)
	n := 0
	err = r.Walk("", func(i FileTreeInfo) error {
		var data [32]byte
		if i.Type == 0 {
			f, e := r.openInfo(i)
			if e != nil {
				return e
			}
			if data, e = tree720FileHash(f, buf, sparse, &st); e != nil {
				return e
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

type tree720Write struct {
	off  int64
	body []byte
}

func TestBacklogNativeTreeSparse720(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_720_ROOT")
	for _, src := range []string{filepath.Join(root, "fused684-study/qkv.safetensors"), filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")} {
		raw, e := os.ReadFile(src)
		if e != nil || len(raw) < 1<<20 {
			t.Fatal(e)
		}
		for _, profile := range []string{"empty-hole", "very-sparse", "quarter-data", "dense", "fragment-cap"} {
			t.Run(fmt.Sprintf("%s/%s", filepath.Base(src), profile), func(t *testing.T) {
				size := int64(128 << 20)
				var edits []tree720Write
				switch profile {
				case "very-sparse":
					for j := 0; j < 64; j++ {
						off := int64(j)*(2<<20) + 137
						from := j * 27179 % (len(raw) - 4096 + 1)
						edits = append(edits, tree720Write{off, raw[from : from+4096]})
					}
				case "quarter-data":
					size = 64 << 20
					for j := 0; j < 16; j++ {
						off := int64(j)*(4<<20) + 123
						from := j * 39113 % (len(raw) - (1 << 20) + 1)
						edits = append(edits, tree720Write{off, raw[from : from+(1<<20)]})
					}
				case "dense":
					size = 16 << 20
					for j := 0; j < 16; j++ {
						from := j * 17391 % (len(raw) - (1 << 20) + 1)
						edits = append(edits, tree720Write{int64(j) * (1 << 20), raw[from : from+(1<<20)]})
					}
				case "fragment-cap":
					for j := 0; j < 4104; j++ {
						off := int64(j)*(16<<10) + 37
						from := j * 37 % (len(raw) - 8 + 1)
						edits = append(edits, tree720Write{off, raw[from : from+8]})
					}
				}
				s, e := OpenStore(filepath.Join(t.TempDir(), "store"))
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				defer w.Close()
				f, e := w.OpenFile("body", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if e = f.Truncate(size); e != nil {
					t.Fatal(e)
				}
				for _, x := range edits {
					if n, e := f.WriteAt(x.body, x.off); e != nil || n != len(x.body) {
						t.Fatal(n, e)
					}
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
				if e = w.Symlink("body", "symlink"); e != nil {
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
				expect, e := rd.Digest()
				if e != nil {
					t.Fatal(e)
				}
				// Independently reconstruct expected flat SHA from known writes and zero gaps.
				h := sha256.New()
				at := int64(0)
				zeros := func(n int64) {
					for n > 0 {
						k := min(n, int64(len(tree720Zero)))
						h.Write(tree720Zero[:k])
						n -= k
					}
				}
				for _, x := range edits {
					zeros(x.off - at)
					h.Write(x.body)
					at = x.off + int64(len(x.body))
				}
				zeros(size - at)
				fr, e := rd.Open("body")
				if e != nil {
					t.Fatal(e)
				}
				got, _, e := func() ([32]byte, tree720Stats, error) {
					var st tree720Stats
					v, e := tree720FileHash(fr, make([]byte, 1<<20), false, &st)
					return v, st, e
				}()
				if e != nil || !bytes.Equal(got[:], h.Sum(nil)) {
					t.Fatal("independent exact file", e)
				}
				for rep := 0; rep < 3; rep++ {
					for a := 0; a < 2; a++ {
						sparse := (a+rep)%2 == 1
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						got, st, e := tree720Digest(rd, sparse)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&y)
						if e != nil || got != expect {
							t.Fatal("exact native tree", got, expect, e)
						}
						if sparse && (profile == "empty-hole" || profile == "very-sparse" || profile == "quarter-data") && st.used != 1 {
							t.Fatal("expected sparse path", st)
						}
						if (!sparse || profile == "dense" || profile == "fragment-cap") && st.used != 0 {
							t.Fatal("expected dense fallback", st)
						}
						if st.read+st.zeros != size {
							t.Fatal("complete flat hash input", st, size)
						}
						t.Logf("tree720 source=%s profile=%s rep=%d sparse=%v logical=%d read=%d zeros=%d ranges=%d used=%d alloc=%d ns=%d", filepath.Base(src), profile, rep, sparse, size, st.read, st.zeros, st.ranges, st.used, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds())
					}
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal(v, e)
				}
			})
		}
	}
}
