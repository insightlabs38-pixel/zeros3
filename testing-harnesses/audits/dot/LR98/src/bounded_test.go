package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type trace198 struct {
	io.ReaderAt
	calls, bytes atomic.Int64
}

func (r *trace198) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(b, o)
	r.calls.Add(1)
	r.bytes.Add(int64(n))
	return n, e
}

// Only unsealed file-reader comparison. All optional arms hash the
// exact same blocks with SHA-256 independent of scratch/cap.
func hash198(r io.ReaderAt, size int64, w, width int) ([][32]byte, error) {
	block := nsHashBlock
	n := int((size + block - 1) / block)
	out := make([][32]byte, n)
	jobs := make(chan int, n)
	for j := range n {
		jobs <- j
	}
	close(jobs)
	w = min(max(1, w), runtime.GOMAXPROCS(0), max(1, n))
	var wg sync.WaitGroup
	errs := make([]error, w)
	for id := range w {
		wg.Go(func() {
			buf := make([]byte, width)
			for i := range jobs {
				pos := int64(i) * block
				end := min(block, size-pos)
				h := sha256.New()
				m, e := io.CopyBuffer(h, io.NewSectionReader(r, pos, end), buf[:min(int(end), width)])
				if e != nil || m != end {
					if e == nil {
						e = io.ErrUnexpectedEOF
					}
					errs[id] = e
					return
				}
				h.Sum(out[i][:0])
			}
		})
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
func materialize198(t *testing.T, root string, n int, seed int64) *os.File {
	path := filepath.Join(root, fmt.Sprintf("journal-span-%d.bin", seed))
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	g := rand.New(rand.NewSource(seed))
	buf := make([]byte, 1<<20)
	for i := 0; i < n; i += len(buf) {
		b := buf[:min(n-i, len(buf))]
		g.Read(b)
		if _, e = f.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}
func TestLR98HashWorkers(t *testing.T) {
	dir := t.TempDir()
	count := 96 << 20
	files := []*os.File{materialize198(t, dir, count, 198064), materialize198(t, dir, count, 198128)}
	want := make([][][32]byte, len(files))
	for i, f := range files {
		var e error
		want[i], e = journalBlockHashes(f, int64(count), nil, 0)
		if e != nil {
			t.Fatal(e)
		}
	}
	modes := []struct {
		name   string
		w, buf int
	}{
		{"base", 0, 0}, {"serial64", 1, 64 << 10}, {"serial1m", 1, 1 << 20},
		{"pair64", 2, 64 << 10}, {"pair256", 2, 256 << 10}, {"pair1m", 2, 1 << 20},
		{"many64", 8, 64 << 10}, {"many256", 8, 256 << 10}, {"many1m", 8, 1 << 20},
	}
	for _, jobs := range []int{1, 2} {
		for rep := range 5 {
			for j := range modes {
				mode := modes[(j+rep)%len(modes)]
				var a, b runtime.MemStats
				var ra, rb syscall.Rusage
				var wg sync.WaitGroup
				errc := make(chan error, jobs)
				var costs [2]trace198
				for j := range jobs {
					costs[j].ReaderAt = files[j]
				}
				ready := make(chan struct{})
				for i := range jobs {
					wg.Go(func() {
						<-ready
						var got [][32]byte
						var e error
						if mode.w == 0 {
							got, e = journalBlockHashes(&costs[i], int64(count), nil, 0)
						} else {
							got, e = hash198(&costs[i], int64(count), mode.w, mode.buf)
						}
						if e == nil && !reflect.DeepEqual(got, want[i]) {
							e = fmt.Errorf("hash order mismatch")
						}
						errc <- e
					})
				}
				runtime.GC()
				runtime.ReadMemStats(&a)
				if e := syscall.Getrusage(syscall.RUSAGE_SELF, &ra); e != nil {
					t.Fatal(e)
				}
				now := time.Now()
				close(ready)
				wg.Wait()
				ns := time.Since(now).Nanoseconds()
				if e := syscall.Getrusage(syscall.RUSAGE_SELF, &rb); e != nil {
					t.Fatal(e)
				}
				runtime.ReadMemStats(&b)
				close(errc)
				for e := range errc {
					if e != nil {
						t.Fatal(e)
					}
				}
				total, calls := int64(0), int64(0)
				for i := range jobs {
					total += costs[i].bytes.Load()
					calls += costs[i].calls.Load()
				}
				if total != int64(jobs*count) {
					t.Fatal("bytes not exhaustively hashed")
				}
				cpu := func(x syscall.Rusage) int64 { return (x.Utime.Sec+x.Stime.Sec)*1e6 + x.Utime.Usec + x.Stime.Usec }
				fmt.Printf("LR98SCAN %d %d %d %s %d %d %d %d %d\n", runtime.GOMAXPROCS(0), jobs, rep, mode.name, ns, (cpu(rb)-cpu(ra))*1000, b.TotalAlloc-a.TotalAlloc, total, calls)
			}
		}
	}
	if bytes.Equal(want[0][0][:], want[1][0][:]) {
		t.Fatal("test files accidentally equal")
	}
}
