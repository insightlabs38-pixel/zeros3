package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func pathCPU819() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type front819 struct {
	data []byte
	prev string
}

func (f *front819) add(p string) {
	n := 0
	for n < len(p) && n < len(f.prev) && p[n] == f.prev[n] {
		n++
	}
	f.data = binary.AppendUvarint(f.data, uint64(n))
	f.data = binary.AppendUvarint(f.data, uint64(len(p)-n))
	f.data = append(f.data, p[n:]...)
	f.prev = p
}

type pathCursor819 struct {
	data  []byte
	path  [4096]byte
	n     int
	valid bool
}

func (c *pathCursor819) next() bool {
	if len(c.data) == 0 {
		c.valid = false
		return false
	}
	p, n := binary.Uvarint(c.data)
	if n <= 0 || p > uint64(c.n) {
		panic("internal prefix")
	}
	c.data = c.data[n:]
	s, n := binary.Uvarint(c.data)
	if n <= 0 || s > uint64(len(c.data)-n) || p+s > uint64(len(c.path)) {
		panic("internal suffix")
	}
	c.data = c.data[n:]
	copy(c.path[int(p):], c.data[:int(s)])
	c.data = c.data[int(s):]
	c.n = int(p + s)
	c.valid = true
	return true
}
func (c *pathCursor819) has(p string) bool {
	for c.valid && inventoryPathCompare(c.path[:c.n], []byte(p)) < 0 {
		c.next()
	}
	return c.valid && string(c.path[:c.n]) == p
}
func buildWalk819(t *testing.T, inv string, want [32]byte, expectedSize int64, img string, mode int) ([]string, int, int, error) {
	var table map[string]bool
	var paths []string
	var front front819
	var chars int
	if mode == 0 {
		table = map[string]bool{restoreProgressName: true}
	}
	sum, n, e := readBackupInventory(inv, func(l backupInventoryLine) error {
		chars += len(l.path)
		switch mode {
		case 0:
			table[l.path] = true
		case 1, 2:
			paths = append(paths, l.path)
		case 3:
			front.add(l.path)
		}
		return nil
	})
	if e != nil || sum != want || n != expectedSize {
		return nil, 0, 0, fmt.Errorf("unverified native inventory %v", e)
	}
	var cursor pathCursor819
	if mode == 3 {
		cursor.data = front.data
		cursor.next()
		front.prev = ""
	}
	i := 0
	var unknown []string
	prev := ""
	e = filepath.WalkDir(img, func(p string, d fs.DirEntry, e error) error {
		if e != nil || p == img {
			return e
		}
		r, e := filepath.Rel(img, p)
		if e != nil {
			return e
		}
		r = filepath.ToSlash(r)
		if prev != "" && backupPathCompare(prev, r) >= 0 {
			return fmt.Errorf("walk not ordered")
		}
		prev = r
		if r == restoreProgressName {
			return nil
		}
		known := false
		switch mode {
		case 0:
			known = table[r]
		case 1:
			_, known = slices.BinarySearchFunc(paths, r, backupPathCompare)
		case 2:
			for i < len(paths) && backupPathCompare(paths[i], r) < 0 {
				i++
			}
			known = i < len(paths) && paths[i] == r
		case 3:
			known = cursor.has(r)
		}
		if known {
			return nil
		}
		unknown = append(unknown, r)
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	runtime.KeepAlive(table)
	runtime.KeepAlive(paths)
	runtime.KeepAlive(front)
	capacity := 0
	switch mode {
	case 0:
		capacity = len(table)
	case 1, 2:
		capacity = cap(paths) * 16
	case 3:
		capacity = cap(front.data)
	}
	return unknown, chars, capacity, e
}
func putPath819(s *Store, k string, b []byte) error {
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
	}
	return e
}
func TestBacklogRestorePaths819(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_819_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	for _, n := range []int{16, 128, 2048} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			d := t.TempDir()
			src := filepath.Join(d, "source")
			art := filepath.Join(d, "artifact")
			img := filepath.Join(art, backupImageDir)
			s, e := OpenStore(src)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for j := 0; j < 16; j++ {
				at := (j * 2017) % (len(raw) - 1024)
				if e = putPath819(s, fmt.Sprintf("data/%04d", j), raw[at:at+1024]); e != nil {
					t.Fatal(e)
				}
			}
			// Explicit native pack granularity rather than equating object count with files.
			seen := map[[32]byte]bool{}
			for off := 0; off+1024 <= len(raw) && len(seen) < n; off += 1024 {
				b := raw[off : off+1024]
				sha := sha256.Sum256(b)
				if seen[sha] {
					continue
				}
				seen[sha] = true
				pb, e := s.newPackBuilder(tierHot, nil, 1)
				if e != nil {
					t.Fatal(e)
				}
				pb.Add(sha, b)
				stage, entries, e := pb.Finish()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = s.publishPack(tierHot, stage, entries); e != nil {
					t.Fatal(e)
				}
			}
			if len(seen) != n {
				t.Fatal("real distinct pack fixture", len(seen), n)
			}

			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if r, e := s.Verify(true); e != nil || !r.OK() {
				t.Fatal(e, r.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			var inv bytes.Buffer
			inv.WriteString(backupInventoryHeader)
			st, e := captureStore(src, img, &inv, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			file := filepath.Join(art, backupInventoryName)
			if e = os.WriteFile(file, inv.Bytes(), 0600); e != nil {
				t.Fatal(e)
			}
			sum, size, e := readBackupInventory(file, nil)
			if e != nil {
				t.Fatal(e)
			}
			if e = checkBackupImage(art, hex.EncodeToString(sum[:]), size, nil); e != nil {
				t.Fatal(e)
			}
			// A genuine staging-only progress marker and ordinary unrelated scratch entries.
			if e = os.WriteFile(filepath.Join(img, restoreProgressName), []byte("test marker"), 0600); e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(img, "local-scratch.txt"), []byte("scratch"), 0600); e != nil {
				t.Fatal(e)
			}
			if e = os.MkdirAll(filepath.Join(img, "local-scratch-dir", "child"), 0700); e != nil {
				t.Fatal(e)
			}
			expected := []string{"local-scratch-dir", "local-scratch.txt"}
			if st.Files < int64(n) {
				t.Fatal("native pack inventory too narrow", st.Files, n)
			}
			t.Logf("path819 fixture=%d actual_files=%d actual_inv_bytes=%d", n, st.Files, size)
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 4; j++ {
					mode := (j + rep) % 4
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					cpu := pathCPU819()
					var got []string
					var chars, cap int
					for i := 0; i < 3; i++ {
						got, chars, cap, e = buildWalk819(t, file, sum, size, img, mode)
						if e != nil || !reflect.DeepEqual(got, expected) {
							t.Fatal("exact proposed membership", mode, got, e)
						}
					}
					elapsed, used := time.Since(at), pathCPU819()-cpu
					runtime.ReadMemStats(&b)
					t.Logf("path819 fixture=%d rep=%d mode=%d calls=3 chars=%d cap=%d alloc=%d wall=%s cpu=%s", n, rep, mode, chars, cap, b.TotalAlloc-a.TotalAlloc, elapsed, used)
				}
			}
			// All modes must still be gated on the original trusted inventory digest; no deletion is performed by any mode.
			if r, e := os.Stat(filepath.Join(img, "local-scratch.txt")); e != nil || r.Size() != 7 {
				t.Fatal("reference mutated staging", e)
			}
		})
	}
}
