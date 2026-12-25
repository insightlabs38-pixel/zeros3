package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type ow378GateWriter struct {
	first           sync.Once
	opened, release chan struct{}
	b               bytes.Buffer
}

func (w *ow378GateWriter) Write(p []byte) (int, error) {
	w.first.Do(func() { close(w.opened); <-w.release })
	return w.b.Write(p)
}
func TestBacklogObjectWait378PinnedDelivery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	a, b := src[:2<<20], src[3<<20:5<<20]
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	old, e := ow378Put(s, "a", a)
	if e != nil {
		t.Fatal(e)
	}
	gate := &ow378GateWriter{opened: make(chan struct{}), release: make(chan struct{})}
	var once sync.Once
	unblock := func() { once.Do(func() { close(gate.release) }) }
	defer unblock()
	c := make(chan ow378Result, 1)
	go func() {
		r, e := s.ReadObjectRangeWait(ctx, "b", "a", 0, int64(len(a)), gate)
		c <- ow378Result{gate.b.Bytes(), r, e}
	}()
	select {
	case <-gate.opened:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	now, e := ow378Put(s, "a", b)
	if e != nil || now.manifestSHA256 == old.manifestSHA256 {
		t.Fatal("distinct current root", e)
	}
	// A streaming caller holds the ordinary active read epoch, unlike idle
	// waiting. A maintenance grace period cannot finish until it consumes it.
	if e = s.ops.wait(ctx, 20*time.Millisecond); !errors.Is(e, errMaintWait) {
		t.Fatal("active stream was not pinned", e)
	}
	unblock()
	result := ow378Get(t, c)
	if result.e != nil || !bytes.Equal(result.b, a) || result.r.ManifestSHA256 != old.manifestSHA256 || result.r.Sequence != old.seq {
		t.Fatal("snapshot receipt changed during output", result.e)
	}
	if e = s.ops.wait(ctx, time.Second); e != nil {
		t.Fatal("read epoch leaked", e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
}
