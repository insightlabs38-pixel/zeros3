package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"testing"
)

// Counters are deliberately absent in the race fixture. The native resolver
// verifies each exact component independently of the test store.
type m71Readonly map[[32]byte][]byte

func (s m71Readonly) Size(id [32]byte) (int64, error) {
	if b, ok := s[id]; ok {
		return int64(len(b)), nil
	}
	return 0, errRepMissing
}
func (s m71Readonly) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	x, ok := s[id]
	if !ok {
		return 0, errRepMissing
	}
	if off < 0 || off > int64(len(x)) {
		return 0, io.EOF
	}
	n := copy(p, x[off:])
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}

func TestMA71NativeRace(t *testing.T) {
	x := m71Synthetic(t, 512)
	cache := newRepReadCache(24 << 20)
	env := &repEnv{Src: m71Readonly(x.store.p), Limits: repProdLimits, Cache: cache}
	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c, e := env.open(x.call.ID)
			if e != nil {
				errs <- e
				return
			}
			var w bytes.Buffer
			for j := 0; j < 160; j++ {
				a := (i*983 + j*1277) % (len(x.target) - 8192)
				n := 128 + j%113
				w.Reset()
				c.work = nil
				if e := deflateTranslateRead(c, int64(a), int64(n), &w); e != nil {
					errs <- e
					return
				}
				if !bytes.Equal(w.Bytes(), x.target[a:a+n]) {
					errs <- fmt.Errorf("wrong range %d+%d", a, n)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	if cache.getDerived(x.call.ID) == nil {
		t.Fatal("no warmed derived entry")
	}
}

func TestMA71BindingFallback(t *testing.T) {
	x := m71Fixture(t, "log", "exact", 16384)
	var out bytes.Buffer
	x.read(t, 10079, 99, &out)
	// This independent decoder accepted a SHA-addressed member set in
	// arbitrary order before the optimization. The native Expand closure
	// check remains unchanged and independently requires canonical order.
	r := *x.call.Rep
	r.Members = slices.Clone(r.Members)
	r.Members[0], r.Members[len(r.Members)-1] = r.Members[len(r.Members)-1], r.Members[0]
	buf, e := r.marshal()
	m71OK(t, e)
	call, e := x.call.env.open(x.store.add(buf))
	m71OK(t, e)
	for range 3 {
		out.Reset()
		call.work = nil
		m71OK(t, deflateTranslateRead(call, 10079, 99, &out))
		if !bytes.Equal(out.Bytes(), x.target[10079:10178]) {
			t.Fatal("member fallback differs")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	call.env.replayCtx = ctx
	call.work = nil
	out.Reset()
	if e := deflateTranslateRead(call, 10079, 99, &out); !errors.Is(e, context.Canceled) || out.Len() != 0 {
		t.Fatalf("canceled range has output or wrong error: %d %v", out.Len(), e)
	}
	call.env.replayCtx = nil
	call.work = nil
	if e := deflateTranslateRead(call, 10079, 99, m71ShortWriter{}); !errors.Is(e, io.ErrShortWrite) {
		t.Fatalf("writer: %v", e)
	}
}

type m71ShortWriter struct{}

func (m71ShortWriter) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }
