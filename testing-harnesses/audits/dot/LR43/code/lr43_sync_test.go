package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

type l43Gate struct {
	body    io.ReaderAt
	enter   chan struct{}
	release chan struct{}
}

func (g *l43Gate) ReadAt(p []byte, off int64) (int, error) {
	g.enter <- struct{}{}
	<-g.release
	return g.body.ReadAt(p, off)
}

func TestLR43FitTailAndConcurrent(t *testing.T) {
	x := l43Open(t, "zip-stored")
	// Choose a window size with a real short tail; never truncate archive.
	old := winSize
	t.Cleanup(func() { winSize = old })
	for winSize = old; int64(len(x.raw))%winSize == 0 || int64(len(x.raw))%winSize > winSize/2; winSize-- {
		if winSize < old-200 {
			t.Fatal("tail fixture did not qualify")
		}
	}
	w := newWinCache(winSize * winShards)
	tail := int64(len(x.raw)) / winSize * winSize
	near := l43Query{tail, min(32, int64(len(x.raw))-tail)}
	for range 3 {
		x.read(t, near, w, 1)
	}
	if got := w.st.hits.Load(); got != 1 {
		t.Fatalf("fitting tail must retain: hits %d", got)
	}
	w = newWinCache(winSize * winShards)
	q := l43Query{2*winSize + 128, 128}
	x.read(t, q, w, 1)
	before := w.st.misses.Load()
	x.meter.Reset()
	body := x.meter.ReaderAt
	g := &l43Gate{body: body, enter: make(chan struct{}, 16), release: make(chan struct{}, 8)}
	x.meter.ReaderAt = g
	defer close(g.release)
	type detail struct {
		b   []byte
		err error
	}
	done := make(chan detail, 8)
	start := func() {
		call := *x.call
		call.work = nil
		go func() {
			var out bytes.Buffer
			e := winRangeReader(w, &call, q.a, q.n)(&out)
			done <- detail{out.Bytes(), e}
		}()
	}
	start()
	select {
	case <-g.enter:
	case <-time.After(15 * time.Second):
		t.Fatal("first positioned read did not arrive")
	}
	for i := 0; i < 7; i++ {
		start()
	}
	fit := strings.HasPrefix(os.Getenv("LR43_MODE"), "fit")
	deadline := time.After(15 * time.Second)
	if fit {
		for i := 0; i < 7; i++ {
			select {
			case <-g.enter:
			case <-deadline:
				t.Fatal("fit fallback unexpectedly joined a full-window fill")
			}
		}
	} else {
		for w.st.joins.Load() != 7 {
			select {
			case <-deadline:
				t.Fatal("stock joiners did not arrive")
			case <-time.After(time.Millisecond):
			}
		}
	}
	for i := 0; i < 8; i++ {
		g.release <- struct{}{}
	}
	for i := 0; i < 8; i++ {
		select {
		case z := <-done:
			l43OK(t, z.err)
			if !bytes.Equal(z.b, x.raw[q.a:q.a+q.n]) {
				t.Fatal("not exact")
			}
		case <-deadline:
			t.Fatal("positioned read did not finish")
		}
	}
	bodyBytes, calls := x.meter.n.Load(), x.meter.c.Load()
	t.Logf("mode=%s tail=%d exact_readers=8 body_B=%d calls=%d window_misses=%d joins=%d", os.Getenv("LR43_MODE"), int64(len(x.raw))-tail, bodyBytes, calls, w.st.misses.Load()-before, w.st.joins.Load())
}
