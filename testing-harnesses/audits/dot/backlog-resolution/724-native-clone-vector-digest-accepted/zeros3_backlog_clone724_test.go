package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

type tree715MemoEntry struct {
	key  []byte
	data [32]byte
}

func tree715Vector(r *FileTreeReader, i FileTreeInfo) ([]byte, error) {
	if i.Size < 128<<10 {
		return nil, nil
	}
	const capBytes = 64 << 10
	b := binary.LittleEndian.AppendUint64(nil, uint64(i.Size))
	prefix := ftKey(i.Ino, ftKindExtent)
	it := r.st.view.iter(prefix)
	for it.next() && strings.HasPrefix(it.key, prefix) {
		e, err := ftDecodeExtent(it.key, it.val)
		if err != nil {
			return nil, err
		}
		if e.end > i.Size {
			return nil, fmt.Errorf("extent outside file")
		}
		if len(it.key) != 17 {
			return nil, fmt.Errorf("extent key")
		}
		if len(b)+8+10+len(it.val) > capBytes {
			return nil, nil
		}
		b = append(b, it.key[9:]...)
		b = binary.AppendUvarint(b, uint64(len(it.val)))
		b = append(b, it.val...)
	}
	return b, it.err()
}
func tree715Digest(r *FileTreeReader, memo bool) (sum [32]byte, read, vecBytes, hits, cacheCharge int64, err error) {
	h := sha256.New()
	first := map[uint64]int{}
	cache := map[[32]byte][]tree715MemoEntry{}
	buf := make([]byte, 1<<20)
	n := 0
	err = r.Walk("", func(i FileTreeInfo) error {
		var data [32]byte
		if i.Type == 0 {
			var key []byte
			var k [32]byte
			found := false
			if memo {
				var e error
				key, e = tree715Vector(r, i)
				if e != nil {
					return e
				}
				vecBytes += int64(len(key))
				if len(key) > 0 {
					k = sha256.Sum256(key)
					for _, c := range cache[k] {
						if bytes.Equal(c.key, key) {
							data = c.data
							found = true
							hits++
							break
						}
					}
				}
			}
			if !found {
				f, e := r.openInfo(i)
				if e != nil {
					return e
				}
				d := sha256.New()
				got, e := io.CopyBuffer(d, io.NewSectionReader(f, 0, i.Size), buf)
				read += got
				if e != nil {
					return e
				}
				d.Sum(data[:0])
				charge := int64(cap(key)) + 96
				if len(key) > 0 && cacheCharge+charge <= 2<<20 && len(cache) < 4096 {
					cache[k] = append(cache[k], tree715MemoEntry{key, data})
					cacheCharge += charge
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

type tree722First struct {
	ino   uint64
	sum   [32]byte
	built bool
}

func tree722Digest(r *FileTreeReader) (sum [32]byte, read, vecBytes, hits, cacheCharge int64, err error) {
	h := sha256.New()
	first := map[uint64]int{}
	sizes := map[int64]tree722First{}
	cache := map[[32]byte][]tree715MemoEntry{}
	buf := make([]byte, 1<<20)
	n := 0
	add := func(k [32]byte, key []byte, data [32]byte) {
		charge := int64(cap(key)) + 96
		if len(key) > 0 && cacheCharge+charge <= 2<<20 && len(cache) < 4096 {
			cache[k] = append(cache[k], tree715MemoEntry{key, data})
			cacheCharge += charge
		}
	}
	vector := func(i FileTreeInfo) ([]byte, [32]byte, error) {
		key, e := tree715Vector(r, i)
		vecBytes += int64(len(key))
		return key, sha256.Sum256(key), e
	}
	err = r.Walk("", func(i FileTreeInfo) error {
		var data [32]byte
		if i.Type == 0 {
			var key []byte
			var k [32]byte
			found := false
			rep, seenSize := sizes[i.Size]
			if i.Size >= 128<<10 && seenSize {
				if !rep.built {
					if oldKey, oldHash, e := vector(FileTreeInfo{Ino: rep.ino, Size: i.Size}); e != nil {
						return e
					} else {
						add(oldHash, oldKey, rep.sum)
					}
					rep.built = true
					sizes[i.Size] = rep
				}
				var e error
				key, k, e = vector(i)
				if e != nil {
					return e
				}
				if len(key) > 0 {
					for _, c := range cache[k] {
						if bytes.Equal(c.key, key) {
							data = c.data
							found = true
							hits++
							break
						}
					}
				}
			}
			if !found {
				f, e := r.openInfo(i)
				if e != nil {
					return e
				}
				d := sha256.New()
				got, e := io.CopyBuffer(d, io.NewSectionReader(f, 0, i.Size), buf)
				read += got
				if e != nil {
					return e
				}
				d.Sum(data[:0])
				if i.Size >= 128<<10 && !seenSize && len(sizes) < 4096 && cacheCharge+64 <= 2<<20 {
					sizes[i.Size] = tree722First{i.Ino, data, false}
					cacheCharge += 64
				}
				add(k, key, data)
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
func TestBacklogNativeTreeClone724(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_724_ROOT")
	sources := []string{filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"), filepath.Join(root, "fused684-study/qkv.safetensors")}
	for fi, src := range sources {
		raw, e := os.ReadFile(src)
		if e != nil || len(raw) < 4*(480<<10) {
			t.Fatal(len(raw), e)
		}
		for _, links := range []int{-1, 0, 16, 64} {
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
				nfiles := 4
				if links <= 0 {
					nfiles = 32
				}
				body := func(j int) []byte {
					off := j * (480 << 10)
					if links <= 0 {
						off = j * 49157 % (len(raw) - (480 << 10) + 1)
					}
					size := 480 << 10
					if links == -1 {
						size = (192 << 10) + j*4096
					}
					return raw[off : off+size]
				}
				for j := 0; j < nfiles; j++ {
					name := fmt.Sprintf("first/%02d", j)
					h, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					data := body(j)
					if n, e := h.WriteAt(data, 0); n != len(data) || e != nil {
						t.Fatal(n, e)
					}
					if e = h.Close(); e != nil {
						t.Fatal(e)
					}
					for k := 1; k < links; k++ {
						if e = w.Clone(name, fmt.Sprintf("last/%02d-%03d", j, k)); e != nil {
							t.Fatal(e)
						}
					}
				}
				if links > 0 {
					// Independent equal-content inode, sparse clone divergence, symlink and empty file.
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
					sparse, e := w.OpenFile("sparse", os.O_CREATE|os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					if n, e := sparse.WriteAt(raw[:4096], (2<<20)-4096); e != nil || n != 4096 {
						t.Fatal(n, e)
					}
					if e = sparse.Close(); e != nil {
						t.Fatal(e)
					}
					if e = w.Clone("sparse", "sparse-identical"); e != nil {
						t.Fatal(e)
					}
					if e = w.Clone("sparse", "sparse-different"); e != nil {
						t.Fatal(e)
					}
					hh, e := w.OpenFile("sparse-different", os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					if n, e := hh.WriteAt([]byte("different bytes"), 100000); e != nil || n != 15 {
						t.Fatal(n, e)
					}
					if e = hh.Close(); e != nil {
						t.Fatal(e)
					}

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
					for a := 0; a < 3; a++ {
						mode := (a + rep) % 3
						runtime.GC()
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						st := time.Now()
						var got [32]byte
						var read, vec, hits, charge int64
						var e error
						if mode == 2 {
							got, e = rd.Digest()
							read = -1
						} else {
							got, read, vec, hits, charge, e = tree715Digest(rd, mode == 1)
						}
						elapsed := time.Since(st)
						runtime.ReadMemStats(&y)
						if e != nil || got != want {
							t.Fatal(got, want, e)
						}
						if mode != 2 && (mode == 0 || links <= 0) && hits != 0 {
							t.Fatal("stock cache")
						}
						if mode == 1 && links > 0 && hits == 0 {
							t.Fatal("no exact cloned vectors")
						}
						t.Logf("tree724 src=%d clones=%d rep=%d mode=%d bytes=%d vec=%d hits=%d charge=%d alloc=%d ns=%d", fi, links, rep, mode, read, vec, hits, charge, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds())
					}
				}
				for j := 0; j < nfiles; j++ {
					name := fmt.Sprintf("last/%02d-%03d", j, links-1)
					if links <= 1 {
						name = fmt.Sprintf("first/%02d", j)
					}
					f, e := rd.Open(name)
					if e != nil {
						t.Fatal(e)
					}
					b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
					if e != nil || !bytes.Equal(b, body(j)) {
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
