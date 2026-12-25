package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func (r *FileTreeReader) digestDense833() (sum [32]byte, err error) {
	h := sha256.New()
	var first map[uint64]int
	var dense []int
	c := r.root.Counts
	if c.Files >= 0 && c.Dirs >= 0 && c.Links >= 0 && r.root.nextIno >= 128 && r.root.nextIno <= 65536 && uint64(c.Files)+uint64(c.Dirs)+uint64(c.Links) >= r.root.nextIno/2 {
		dense = make([]int, r.root.nextIno)
	}
	buf := make([]byte, 1<<20)
	n := 0
	err = r.Walk("", func(i FileTreeInfo) error {
		var data [32]byte
		if i.Type == 0 {
			f, err := r.openInfo(i)
			if err != nil {
				return err
			}
			d := sha256.New()
			if _, err := io.CopyBuffer(d, io.NewSectionReader(f, 0, i.Size), buf); err != nil {
				return fmt.Errorf("%s: %w", i.Path, err)
			}
			d.Sum(data[:0])
		}
		var same int
		if i.Ino < uint64(len(dense)) && n < int(^uint(0)>>1) {
			if ord := dense[i.Ino]; ord != 0 {
				same = ord - 1
			} else {
				dense[i.Ino], same = n+1, n
			}
		} else {
			if first == nil {
				first = map[uint64]int{}
			}
			var ok bool
			if same, ok = first[i.Ino]; !ok {
				first[i.Ino], same = n, n
			}
		}
		n++
		fmt.Fprintf(h, "%q %d %o %d %d %d %d.%09d %q %x %d\n", i.Path, uint32(i.Type), i.Mode, i.UID, i.GID, i.Size, i.Mtime.Unix(), i.Mtime.Nanosecond(), i.Target, data, same)
		return nil
	})
	h.Sum(sum[:0])
	return sum, err
}

func cpu833() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTreeOrdinal833(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_833_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	for _, sh := range [][3]int{{128, 128, 1}, {4096, 4096, 16}, {4096, 64, 16}, {4096, 4096, 0}} {
		t.Run(fmt.Sprint(sh), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			if e = w.Mkdir("d", 0755); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < sh[0]; i++ {
				name := fmt.Sprintf("d/%06d", i)
				f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR, 0644)
				if e != nil {
					t.Fatal(e)
				}
				if sh[2] > 0 {
					at := (i * 7919) % (len(raw) - sh[2])
					if n, e := f.WriteAt(raw[at:at+sh[2]], 0); e != nil || n != sh[2] {
						t.Fatal(e, n)
					}
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
			}
			for i := sh[1]; i < sh[0]; i++ {
				if e = w.Remove(fmt.Sprintf("d/%06d", i)); e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < 16; i++ {
				if e = w.Link(fmt.Sprintf("d/%06d", i), fmt.Sprintf("alias-%02d", i)); e != nil {
					t.Fatal(e)
				}
			}
			if e = w.Symlink("d/000000", "sym"); e != nil {
				t.Fatal(e)
			}
			root, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			want, e := rd.Digest()
			if e != nil {
				t.Fatal(e)
			}
			got, e := rd.digestDense833()
			if e != nil || want != got {
				t.Fatal("exact native digest", e)
			}
			t.Logf("tree833 shape=%v files=%d dirs=%d links=%d next_ino=%d digest=%x", sh, root.Counts.Files, root.Counts.Dirs, root.Counts.Links, root.nextIno, want)
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					m := (j + rep) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					cpu := cpu833()
					for k := 0; k < 4; k++ {
						var v [32]byte
						if m == 0 {
							v, e = rd.Digest()
						} else {
							v, e = rd.digestDense833()
						}
						if e != nil || v != want {
							t.Fatal("exact repeated native hash", e)
						}
					}
					elapsed, used := time.Since(at), cpu833()-cpu
					runtime.ReadMemStats(&b)
					t.Logf("tree833 initial=%d retained=%d size=%d rep=%d mode=%d alloc=%d allocs=%d cpu=%s wall=%s", sh[0], sh[1], sh[2], rep, m, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, used, elapsed)
				}
			}
			if q, e := s.Verify(true); e != nil || !q.OK() {
				t.Fatal(e, q.Issues)
			}
		})
	}
}
