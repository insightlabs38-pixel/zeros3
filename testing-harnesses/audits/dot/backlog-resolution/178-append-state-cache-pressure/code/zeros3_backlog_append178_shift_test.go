package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestBacklogAppend178Shift(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = appendStateEntries * 3 / 4
	const bs = 1024
	raw := make([]byte, 3*bs)
	for i := range raw {
		raw[i] = byte((i*13 + i/17) % 251)
	}
	add := func(key string, off int) {
		done := s.beginOp()
		o, e := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(off), size: bs, id: fmt.Sprint(off)}, bytes.NewReader(raw[off:off+bs]))
		done()
		if e != nil || o.size != int64(off+bs) {
			t.Fatal("append", key, e)
		}
	}
	for i := range n {
		key := fmt.Sprintf("old/%04d", i)
		add(key, 0)
		add(key, bs)
	}
	for i := range n {
		add(fmt.Sprintf("new/%04d", i), 0)
	}
	before := s.appendRereads.Load()
	at := time.Now()
	for i := range n {
		add(fmt.Sprintf("new/%04d", i), bs)
	}
	t.Logf("shift round1 streams=%d rereads=%d wall=%s", n, s.appendRereads.Load()-before, time.Since(at))
	before = s.appendRereads.Load()
	at = time.Now()
	for i := range n {
		add(fmt.Sprintf("new/%04d", i), bs*2)
	}
	t.Logf("shift round2 streams=%d rereads=%d wall=%s", n, s.appendRereads.Load()-before, time.Since(at))
	if len(s.appendStates.idx) > appendStateEntries {
		t.Fatal("cache bound")
	}
	dir := s.root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for i := range n {
		for _, g := range []struct {
			prefix string
			n      int
		}{{"old", 2 * bs}, {"new", 3 * bs}} {
			key := fmt.Sprintf("%s/%04d", g.prefix, i)
			_, m, e := s.headServed("b", key)
			if e != nil {
				t.Fatal(e)
			}
			q, e := s.readServedRange(m, 0, int64(g.n))
			if e != nil || !bytes.Equal(q, raw[:g.n]) {
				t.Fatal("body", key, e)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
