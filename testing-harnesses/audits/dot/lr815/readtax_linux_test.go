package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type lr815Shadow struct {
	seq        uint64
	full, body string
	size, stop int64
	want       []agEnt
}

func TestLR815SealReadTax(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	fsdir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "seal-tax-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(fsdir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(fsdir, &fs))
	if fs.Type != 0xef53 || fs.Bsize != 4096 {
		t.Fatalf("requires ext4, found %x/%d", fs.Type, fs.Bsize)
	}
	files, e := os.ReadDir(root)
	mustOK(t, e)
	var groups []lr815Shadow
	var fullAllocated, bodyAllocated int64
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), agSuffix)
		if !ok || file.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(id, 16, 64)
		mustOK(t, e)
		g, e := agOpenGroup(filepath.Join(root, file.Name()), seq)
		mustOK(t, e)
		if !g.sealed {
			mustOK(t, g.f.Close())
			continue
		}
		var trail [agTrailerLen]byte
		_, e = g.f.ReadAt(trail[:], g.size-agTrailerLen)
		mustOK(t, e)
		stop := int64(binary.LittleEndian.Uint64(trail[:]))
		s := lr815Shadow{seq: seq, size: g.size, stop: stop, want: g.ents}
		for j, n := range []int64{g.size, stop} {
			f, e := os.CreateTemp(fsdir, "invalid-native-header.")
			mustOK(t, e)
			copied, e := io.Copy(f, io.NewSectionReader(g.f, 0, n))
			mustOK(t, e)
			if copied != n {
				t.Fatal("short copy", copied, n)
			}
			_, e = f.WriteAt([]byte("LR815LAB"), 0)
			mustOK(t, e)
			mustOK(t, f.Sync())
			st, e := f.Stat()
			mustOK(t, e)
			alloc := st.Sys().(*syscall.Stat_t).Blocks * 512
			if j == 0 {
				s.full = f.Name()
				fullAllocated += alloc
			} else {
				s.body = f.Name()
				bodyAllocated += alloc
			}
			mustOK(t, f.Close())
		}
		mustOK(t, g.f.Close())
		groups = append(groups, s)
		t.Logf("LR815 fixture seq=%d rows=%d full=%d body=%d seal_read=%d", seq, len(s.want), s.size, s.stop, s.size-s.stop)
	}
	if len(groups) < 2 || bodyAllocated >= fullAllocated {
		t.Fatal("missing sealed cohorts", len(groups), fullAllocated, bodyAllocated)
	}
	for _, lane := range []string{"warm", "evict"} {
		for pair := range 7 {
			for order := range 3 {
				arm := []string{"seal", "exact", "growing"}[(pair+order)%3]
				paths := make([]string, len(groups))
				for i, s := range groups {
					paths[i] = s.body
					if arm == "seal" {
						paths[i] = s.full
					}
				}
				for _, path := range paths {
					if lane == "evict" {
						mustOK(t, lr815Advise(path))
					} else {
						f, e := os.Open(path)
						mustOK(t, e)
						_, e = io.Copy(io.Discard, f)
						mustOK(t, e)
						mustOK(t, f.Close())
					}
				}
				runtime.GC()
				seen, pages := 0, 0
				for _, path := range paths {
					a, b, e := lr815Residency(path)
					mustOK(t, e)
					seen += a
					pages += b
				}
				if (lane == "evict" && seen != 0) || (lane == "warm" && seen != pages) {
					t.Fatal("incorrect residency", lane, seen, pages)
				}
				found := make([][]agEnt, len(groups))
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				c, w := df72CPU(), time.Now()
				var read int64
				for i, s := range groups {
					f, e := os.Open(paths[i])
					mustOK(t, e)
					if arm == "seal" {
						ents, end, ok := agReadSeal(f, s.seq, s.size)
						if !ok || end != s.size {
							t.Fatal("native seal index mismatch", s.seq)
						}
						found[i] = ents
						read += s.size - s.stop
					} else {
						section := io.NewSectionReader(f, 0, s.stop)
						var b []byte
						if arm == "growing" {
							b, e = io.ReadAll(section)
						} else {
							b = make([]byte, s.stop)
							_, e = io.ReadFull(section, b)
						}
						mustOK(t, e)
						ents, end, sealed, damaged := agScan(b, s.seq, agHeaderLen)
						if end != s.stop || sealed || len(damaged) != 0 {
							t.Fatal("frame scan mismatch", s.seq, end, sealed, damaged)
						}
						found[i] = ents
						read += s.stop
					}
					mustOK(t, f.Close())
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&after)
				for i, s := range groups {
					if !slices.Equal(s.want, found[i]) {
						t.Fatal(fmt.Sprintf("row order changed: %d, %s", s.seq, arm))
					}
				}
				t.Logf("LR815 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d reads=%d resident=%d pages=%d", lane, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, read, seen, pages)
			}
		}
	}
	t.Logf("LR815 complete groups=%d fullallocated=%d bodyallocated=%d exact-all-ordered-rows=true", len(groups), fullAllocated, bodyAllocated)
}
func lr815Advise(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	// Linux POSIX_FADV_DONTNEED, offset=0 and length=0 for this test-owned file.
	_, _, x := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
	if x != 0 {
		return x
	}
	return nil
}

func lr815Residency(path string) (int, int, error) {
	f, e := os.Open(path)
	if e != nil {
		return 0, 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return 0, 0, e
	}
	n := int(st.Size())
	if n == 0 {
		return 0, 0, nil
	}
	p, e := syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ, syscall.MAP_PRIVATE)
	if e != nil {
		return 0, 0, e
	}
	defer syscall.Munmap(p)
	ps := os.Getpagesize()
	vec := make([]byte, (n+ps-1)/ps)
	_, _, x := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&p[0])), uintptr(n), uintptr(unsafe.Pointer(&vec[0])))
	runtime.KeepAlive(p)
	if x != 0 {
		return 0, 0, x
	}
	seen := 0
	for _, v := range vec {
		seen += int(v & 1)
	}
	return seen, len(vec), nil
}
