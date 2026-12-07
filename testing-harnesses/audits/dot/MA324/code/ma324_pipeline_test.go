package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ma324Job struct {
	index int
	buf   []byte
}
type ma324Result struct {
	job ma324Job
	sha [32]byte
}

// Test-only pipeline: each worker owns its copy until it returns the buffer.
// No iterator-owned view escapes and no file range is reread for a digest.
func ma324Pipeline(path string, workers int) ([]syncLocalChunk, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	c := newCDCChunker(f)
	defer c.release()
	capacity := workers + 1
	free := make([][]byte, 0, capacity)
	jobs := make(chan ma324Job, capacity)
	ready := make(chan ma324Result, capacity)
	for i := 0; i < capacity; i++ {
		free = append(free, make([]byte, cdcMaxChunkSize))
	}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				ready <- ma324Result{j, sha256.Sum256(j.buf)}
			}
		}()
	}
	var out []syncLocalChunk
	var total int64
	inflight := 0
	reap := func() {
		v := <-ready
		out[v.job.index].SHA256 = hex.EncodeToString(v.sha[:])
		free = append(free, v.job.buf[:cdcMaxChunkSize])
		inflight--
	}
	for {
		b, e := c.nextView()
		if e != nil {
			err = e
			break
		}
		if len(free) == 0 {
			reap()
		}
		buf := free[len(free)-1][:len(b)]
		free = free[:len(free)-1]
		copy(buf, b)
		i := len(out)
		out = append(out, syncLocalChunk{Length: int64(len(b)), Offset: total})
		total += int64(len(b))
		jobs <- ma324Job{i, buf}
		inflight++
	}
	close(jobs)
	for inflight > 0 {
		reap()
	}
	wg.Wait()
	if err != io.EOF {
		return nil, 0, err
	}
	return out, total, nil
}

func ma324CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA324PipelineSmallOrError(t *testing.T) {
	d := t.TempDir()
	for i, n := range []int{0, 19, cdcMinChunkSize - 1, cdcMaxChunkSize, cdcMaxChunkSize + 1, 1234567} {
		p := filepath.Join(d, fmt.Sprint(i))
		b := make([]byte, n)
		_, _ = rand.New(rand.NewSource(int64(324 + i))).Read(b)
		if e := os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
		w, nn, e := scanLocalFileForSync(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, k := range []int{1, 2, 4} {
			g, n, e := ma324Pipeline(p, k)
			if e != nil || n != nn || !reflect.DeepEqual(g, w) {
				t.Fatal(i, k, n, nn, e)
			}
		}
	}
	for _, p := range []string{d, filepath.Join(d, "missing")} {
		_, _, e := scanLocalFileForSync(p)
		_, _, x := ma324Pipeline(p, 4)
		if e == nil || x == nil || e.Error() != x.Error() {
			t.Fatal(p, e, x)
		}
	}
}

func TestMA324PipelineNativeFile(t *testing.T) {
	const size = 32 << 20
	for f := 0; f < 5; f++ {
		path := filepath.Join(t.TempDir(), "file")
		part := make([]byte, 1<<20)
		r := rand.New(rand.NewSource(int64(324 + f)))
		_, _ = r.Read(part)
		switch f {
		case 1:
			c := []byte("native journal storage source sync testing\n")
			part = bytes.Repeat(c, (1<<20)/len(c)+1)[:1<<20]
		case 2, 3:
			name := filepath.Join(runtime.GOROOT(), "bin", "go")
			if f == 3 {
				name = filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go")
			}
			b, e := os.ReadFile(name)
			if e != nil {
				t.Fatal(e)
			}
			part = b
		case 4:
			b, e := os.ReadFile("zeros3.go")
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < len(part); i += 41933 {
				copy(part[i:], b[:13173])
			}
		}
		h, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		for left := size; left > 0; {
			n, e := h.Write(part[:min(left, len(part))])
			if e != nil {
				t.Fatal(e)
			}
			left -= n
		}
		if e = h.Close(); e != nil {
			t.Fatal(e)
		}
		want, n, e := scanLocalFileForSync(path)
		if e != nil || n != size {
			t.Fatal(f, n, e)
		}
		for round := 0; round < 7; round++ {
			for j := 0; j < 5; j++ {
				arm := (j + round) % 5
				var got []syncLocalChunk
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu := ma324CPU()
				at := time.Now()
				if arm == 0 || arm == 2 {
					got, n, e = scanLocalFileForSync(path)
				} else {
					k := 1
					if arm == 3 {
						k = 2
					} else if arm == 4 {
						k = 4
					}
					got, n, e = ma324Pipeline(path, k)
				}
				wall := time.Since(at).Nanoseconds()
				cpu = ma324CPU() - cpu
				runtime.ReadMemStats(&b)
				if e != nil || n != size || !reflect.DeepEqual(want, got) {
					t.Fatal(f, round, arm, n, e)
				}
				fmt.Printf("MA324 %d %d %d %d %d %d %d\n", f, round, arm, wall, cpu, b.TotalAlloc-a.TotalAlloc, len(got))
			}
		}
	}
}
