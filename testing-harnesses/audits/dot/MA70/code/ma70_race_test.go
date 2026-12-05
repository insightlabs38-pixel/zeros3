package main

import (
	"bytes"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA70NativeCacheRace(t *testing.T) {
	x := l43Open(t, "zip-stored")
	c := newWinCache(1 << 20)
	qs := l43Trace("phase", 100)
	var wg sync.WaitGroup
	errors := make(chan string, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			q := *x.call
			q.work = nil
			var out bytes.Buffer
			for j := range qs {
				r := qs[(j+i*7)%len(qs)]
				out.Reset()
				q.work = nil
				if e := winRangeReader(c, &q, r.a, r.n)(&out); e != nil || !bytes.Equal(out.Bytes(), x.raw[r.a:r.a+r.n]) {
					errors <- "native range differs or failed"
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errors)
	for e := range errors {
		t.Fatal(e)
	}
	if c.st.hits.Load() == 0 {
		t.Fatal("cache was not exercised")
	}
}

func TestMA70CorruptFlight(t *testing.T) {
	c := newWinCache(1 << 20)
	k := m70Key(0)
	_, e := c.get(k, m70Fill)
	if e != nil {
		t.Fatal(e)
	}
	// Damage injection happens before any concurrent reads.
	c.shard(k).ents[k].Value.(*winEnt).data[10] ^= 1
	var fills atomic.Int32
	var wg sync.WaitGroup
	var failure atomic.Bool
	release, started := make(chan struct{}), make(chan struct{})
	load := func() ([]byte, error) {
		if fills.Add(1) != 1 {
			failure.Store(true)
			return nil, io.ErrUnexpectedEOF
		}
		close(started)
		<-release
		return m70Fill()
	}
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, e := c.get(k, load)
			if e != nil || len(out) != int(winSize) || out[10] != 213 {
				failure.Store(true)
			}
		}()
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(release)
		wg.Wait()
		t.Fatal("did not reload")
	}
	d := time.After(5 * time.Second)
loop:
	for c.st.joins.Load() != 11 {
		select {
		case <-d:
			failure.Store(true)
			break loop
		case <-time.After(time.Millisecond):
		}
	}
	close(release)
	wg.Wait()
	if failure.Load() || c.st.corrupt.Load() != 1 || c.st.joins.Load() != 11 || fills.Load() != 1 {
		t.Fatalf("corrupt repair=%d joins=%d replacement=%d failure=%v", c.st.corrupt.Load(), c.st.joins.Load(), fills.Load(), failure.Load())
	}
}
