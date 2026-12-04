package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

type ma32ShortCountingWriter struct{ calls int }

func (m *ma32ShortCountingWriter) Write(p []byte) (int, error) { m.calls++; return len(p) - 1, nil }

func TestMA32VirtualWriterContract(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	raw := ma32Tar(t)
	l.put("one", raw)
	e, _ := l.manifest("one")
	root := repMustRoot(t, l.s, e.manifestUUID)
	s := l.s.newRepSource(root.Descs, nil)
	defer s.close()
	r := &repEnv{Src: s, Limits: repProdLimits}
	c, err := r.open(root.Rep)
	if err != nil || len(c.Rep.Members) < 2 {
		t.Fatalf("native TAR recipe: %v", err)
	}
	m := &c.Rep.Members[1]
	if m.Size < 128<<10 || m.Role != repStored {
		t.Fatal("test did not reach a virtual member")
	}
	bad := &ma32ShortCountingWriter{}
	if err := concatLargeRange(c, m, 0, 16382, 16382+4<<10, bad); !errors.Is(err, io.ErrShortWrite) || bad.calls != 1 {
		t.Fatalf("writer refused part of a native virtual span: %d %v", bad.calls, err)
	}
	out := bytes.Buffer{}
	if err := concatLargeRange(c, m, 0, 16382, 16382+4<<10, &out); err != nil || !bytes.Equal(out.Bytes(), raw[512+16382:512+16382+4<<10]) {
		t.Fatalf("ordinary exact virtual range failed: %v", err)
	}
	if err := concatLargeRange(c, m, 0, 8, 8, bad); err != nil || bad.calls != 1 {
		t.Fatalf("empty range wrote output: %v", err)
	}
}

func TestMA32MemoPreservesFIFO(t *testing.T) {
	q := repQueue{done: map[string]string{}}
	key := func(i int) string { return fmt.Sprintf("%064x", i) }
	for i := range repDeferDoneMax {
		q.remember(key(i), "published")
	}
	q.remember(key(0), "replacement")
	if len(q.done) != repDeferDoneMax || q.done[key(0)] != "replacement" {
		t.Fatal("existing entry did not update in place")
	}
	q.remember(key(repDeferDoneMax), "new")
	if len(q.done) != repDeferDoneMax || q.done[key(0)] != "" || q.done[key(1)] != "published" {
		t.Fatal("refresh unexpectedly changed FIFO admission order")
	}
	for i := repDeferDoneMax + 1; i < 4*repDeferDoneMax; i++ {
		q.remember(key(i), "new")
	}
	for i := range 4 * repDeferDoneMax {
		_, ok := q.done[key(i)]
		if ok != (i >= 3*repDeferDoneMax) {
			t.Fatalf("FIFO contents differ at %d", i)
		}
	}
}

func TestMA32CanonicalRootDigestEquality(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	p := ma32Tar(t)
	l.put("tar", p)
	_, man := l.manifest("tar")
	man.ObjectSHA256 = strings.ToUpper(man.ObjectSHA256)
	r, e := l.s.repOpenReader(man, byteRange{0, 1023})
	if r != nil {
		r.close()
	}
	if !errors.Is(e, errRepMismatch) {
		t.Fatalf("noncanonical manifest identity returned %v", e)
	}
}
