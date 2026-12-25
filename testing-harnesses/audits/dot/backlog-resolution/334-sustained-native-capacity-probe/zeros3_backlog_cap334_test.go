package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func cap334CPU() time.Duration {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

type cap334worker struct {
	enc       *lzrcEncoder
	data, buf []byte
	expected  [32]byte
	count     int
	err       error
}

func (w *cap334worker) step() {
	wire, ok := w.enc.encodeBlock(w.buf[:0], w.data, len(w.data)-1)
	if !ok {
		w.err = fmt.Errorf("native compression declined known exact fixture")
		return
	}
	if sha256.Sum256(wire) != w.expected {
		w.err = fmt.Errorf("native output changed")
		return
	}
	w.buf = wire
	w.count++
}

func cap334one(t *testing.T, data []byte, width int, span time.Duration) (int, time.Duration, time.Duration) {
	t.Helper()
	ws := make([]cap334worker, width)
	for i := range ws {
		e := newLZRCEncoder()
		wire, ok := e.encodeBlock(nil, data, len(data)-1)
		if !ok {
			t.Fatal("fixture not compressed")
		}
		out := make([]byte, len(data))
		var m lzrcModel
		m.reset()
		if e := lzrcDecode(out, 0, wire, &m); e != nil || !bytes.Equal(out, data) {
			t.Fatal("exact native fixture", e)
		}
		ws[i] = cap334worker{enc: e, data: data, buf: wire, expected: sha256.Sum256(wire)}
	}
	var ready, done sync.WaitGroup
	ready.Add(width)
	done.Add(width)
	start := make(chan struct{})
	var deadline time.Time
	for i := range ws {
		go func(i int) {
			defer done.Done()
			ready.Done()
			<-start
			w := &ws[i]
			for {
				w.step()
				if w.err != nil || span == 0 || !time.Now().Before(deadline) {
					return
				}
			}
		}(i)
	}
	ready.Wait()
	c := cap334CPU()
	at := time.Now()
	deadline = at.Add(span)
	close(start)
	done.Wait()
	elapsed := time.Since(at)
	cpu := cap334CPU() - c
	var count int
	for _, w := range ws {
		if w.err != nil {
			t.Fatal(w.err)
		}
		count += w.count
	}
	return count, elapsed, cpu
}

func TestBacklogCap334(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 2<<20 {
		t.Fatal(e)
	}
	data := raw[1<<20 : (1<<20)+(64<<10)]
	// Native fixture and exact block bytes are fixed for all timings.
	prev := runtime.GOMAXPROCS(min(8, runtime.NumCPU()))
	defer runtime.GOMAXPROCS(prev)
	t.Logf("cpu_visible=%d go_active=%d source_block_sha=%x cgroup_cpu_stat_visible=%v", runtime.NumCPU(), runtime.GOMAXPROCS(0), sha256.Sum256(data), func() bool { _, e := os.ReadFile("/sys/fs/cgroup/cpu.stat"); return e == nil }())
	widths := []int{1, 2, 4, 8}
	for rep := 0; rep < 3; rep++ {
		for j := range widths {
			w := widths[(j+rep)%len(widths)]
			if w > runtime.GOMAXPROCS(0) {
				continue
			}
			for _, span := range []time.Duration{0, 750 * time.Millisecond} {
				n, wall, cpu := cap334one(t, data, w, span)
				t.Logf("rotation=%d width=%d span=%s blocks=%d wall=%s cpu=%s blocks_per_second=%.2f core_equivalent=%.3f", rep, w, span, n, wall, cpu, float64(n)/wall.Seconds(), cpu.Seconds()/wall.Seconds())
			}
		}
	}
}
