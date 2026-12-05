package main

import (
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

func TestLR43ExactSliceFlight(t *testing.T) {
	c := newWinCache(256 << 10)
	key := winKey{idx: 2}
	first := winSliceKey{key, 123, 124}
	sibling := winSliceKey{key, 124, 125}
	prefix := winSliceKey{key, 123, 125}
	var count atomic.Int64
	wait := make(chan struct{})
	ready := make(chan struct{})
	errs := make(chan error, 2)
	go func() {
		_, e := c.slice(first, func() ([]byte, error) { count.Add(1); close(ready); <-wait; return nil, io.ErrUnexpectedEOF })
		errs <- e
	}()
	<-ready
	go func() {
		_, e := c.slice(first, func() ([]byte, error) { count.Add(1); return []byte{1}, nil })
		errs <- e
	}()
	for _, alt := range []winSliceKey{sibling, prefix} {
		got, e := c.slice(alt, func() ([]byte, error) { return []byte{byte(alt.end - alt.off)}, nil })
		if e != nil || len(got) != 1 || got[0] != byte(alt.end-alt.off) {
			t.Fatal("different range collided or failed")
		}
	}
	d := time.After(5 * time.Second)
	for c.st.joins.Load() != 1 {
		select {
		case <-d:
			close(wait)
			t.Fatal("identical range did not share")
		case <-time.After(time.Millisecond):
		}
	}
	close(wait)
	for range 2 {
		if e := <-errs; !errors.Is(e, io.ErrUnexpectedEOF) {
			t.Fatalf("shared error differs: %v", e)
		}
	}
	if count.Load() != 1 {
		t.Fatal("duplicate decode")
	}
	got, e := c.slice(first, func() ([]byte, error) { return []byte{7}, nil })
	if e != nil || len(got) != 1 || got[0] != 7 {
		t.Fatal("prior error poisoned retry")
	}
	if c.shard(key).tot != 0 || len(c.shard(key).slices) != 0 {
		t.Fatal("retained returned slice")
	}
}
